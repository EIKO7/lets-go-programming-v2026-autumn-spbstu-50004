package conveyer

import (
	"context"
	"fmt"
	"sync"
)

type DecoratorFunc func(
	ctx context.Context,
	input chan string,
	output chan string,
) error

type MultiplexerFunc func(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error

type SeparatorFunc func(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error

type conveyer interface {
	RegisterDecorator(fn DecoratorFunc, input string, output string)
	RegisterMultiplexer(fn MultiplexerFunc, inputs []string, output string)
	RegisterSeparator(fn SeparatorFunc, input string, outputs []string)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type handlerEntry struct {
	fn func(ctx context.Context) error
}

type conveyerImpl struct {
	size     int
	channels map[string]chan string
	handlers []handlerEntry
	mu       sync.Mutex
}

var _ conveyer = (*conveyerImpl)(nil)

func New(size int) *conveyerImpl {
	return &conveyerImpl{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *conveyerImpl) getOrCreateChannel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *conveyerImpl) RegisterDecorator(fn DecoratorFunc, input string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannel := c.getOrCreateChannel(input)
	outputChannel := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, handlerEntry{
		fn: func(ctx context.Context) error {
			return fn(ctx, inputChannel, outputChannel)
		},
	})
}

func (c *conveyerImpl) RegisterMultiplexer(fn MultiplexerFunc, inputs []string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannels := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inputChannels = append(inputChannels, c.getOrCreateChannel(name))
	}

	outputChannel := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, handlerEntry{
		fn: func(ctx context.Context) error {
			return fn(ctx, inputChannels, outputChannel)
		},
	})
}

func (c *conveyerImpl) RegisterSeparator(fn SeparatorFunc, input string, outputs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannel := c.getOrCreateChannel(input)

	outputChannels := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outputChannels = append(outputChannels, c.getOrCreateChannel(name))
	}

	c.handlers = append(c.handlers, handlerEntry{
		fn: func(ctx context.Context) error {
			return fn(ctx, inputChannel, outputChannels)
		},
	})
}

func (c *conveyerImpl) Run(ctx context.Context) error {
	c.mu.Lock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(c.handlers))

	for _, entry := range c.handlers {
		go func(fn func(ctx context.Context) error) {
			if err := fn(runCtx); err != nil {
				errCh <- err
			}
		}(entry.fn)
	}

	c.mu.Unlock()

	var runErr error

	select {
	case <-runCtx.Done():
		runErr = runCtx.Err()
	case err := <-errCh:
		runErr = err
	}

	c.closeAllChannels()

	return runErr
}

func (c *conveyerImpl) closeAllChannels() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for name, channel := range c.channels {
		close(channel)
		delete(c.channels, name)
	}
}

func (c *conveyerImpl) Send(input string, data string) error {
	c.mu.Lock()
	channel, ok := c.channels[input]
	c.mu.Unlock()

	if !ok {
		return fmt.Errorf("chan not found")
	}

	channel <- data

	return nil
}

func (c *conveyerImpl) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, ok := c.channels[output]
	c.mu.Unlock()

	if !ok {
		return "", fmt.Errorf("chan not found")
	}

	value, more := <-channel
	if !more {
		return "undefined", nil
	}

	return value, nil
}
