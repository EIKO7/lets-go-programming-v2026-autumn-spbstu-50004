package conveyer

import (
	"context"
	"errors"
	"sync"
)

var ErrChanNotFound = errors.New("chan not found")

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
	RegisterDecorator(decoratorFn DecoratorFunc, input string, output string)
	RegisterMultiplexer(multiplexerFn MultiplexerFunc, inputs []string, output string)
	RegisterSeparator(separatorFn SeparatorFunc, input string, outputs []string)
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
		handlers: nil,
		mu:       sync.Mutex{},
	}
}

func safeClose(channel chan string) {
	defer func() {
		_ = recover()
	}()

	close(channel)
}

func (c *conveyerImpl) getOrCreateChannel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *conveyerImpl) RegisterDecorator(decoratorFn DecoratorFunc, input string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannel := c.getOrCreateChannel(input)
	outputChannel := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, handlerEntry{
		fn: func(ctx context.Context) error {
			return decoratorFn(ctx, inputChannel, outputChannel)
		},
	})
}

func (c *conveyerImpl) RegisterMultiplexer(multiplexerFn MultiplexerFunc, inputs []string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannels := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inputChannels = append(inputChannels, c.getOrCreateChannel(name))
	}

	outputChannel := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, handlerEntry{
		fn: func(ctx context.Context) error {
			return multiplexerFn(ctx, inputChannels, outputChannel)
		},
	})
}

func (c *conveyerImpl) RegisterSeparator(separatorFn SeparatorFunc, input string, outputs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannel := c.getOrCreateChannel(input)

	outputChannels := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outputChannels = append(outputChannels, c.getOrCreateChannel(name))
	}

	c.handlers = append(c.handlers, handlerEntry{
		fn: func(ctx context.Context) error {
			return separatorFn(ctx, inputChannel, outputChannels)
		},
	})
}

func (c *conveyerImpl) Run(ctx context.Context) error {
	c.mu.Lock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(c.handlers))
	doneCh := make(chan struct{}, len(c.handlers))
	var wg sync.WaitGroup

	for _, entry := range c.handlers {
		wg.Add(1)
		go func(handlerFn func(ctx context.Context) error) {
			defer wg.Done()
			if err := handlerFn(runCtx); err != nil {
				errCh <- err
			}
			doneCh <- struct{}{}
		}(entry.fn)
	}

	c.mu.Unlock()

	var runErr error
	completedCount := 0

	for completedCount < len(c.handlers) {
		select {
		case <-runCtx.Done():
			runErr = nil
			wg.Wait()
			c.closeAllChannels()
			return runErr
		case err := <-errCh:
			runErr = err
			cancel()
			wg.Wait()
			c.closeAllChannels()
			return runErr
		case <-doneCh:
			completedCount++
		}
	}

	wg.Wait()
	c.closeAllChannels()

	return runErr
}

func (c *conveyerImpl) closeAllChannels() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channel := range c.channels {
		safeClose(channel)
	}
}

func (c *conveyerImpl) Send(input string, data string) error {
	c.mu.Lock()
	channel, ok := c.channels[input]
	c.mu.Unlock()

	if !ok {
		return ErrChanNotFound
	}

	channel <- data

	return nil
}

func (c *conveyerImpl) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, ok := c.channels[output]
	c.mu.Unlock()

	if !ok {
		return "", ErrChanNotFound
	}

	value, more := <-channel
	if !more {
		return "undefined", nil
	}

	return value, nil
}
