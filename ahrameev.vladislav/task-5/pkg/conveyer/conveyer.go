package conveyer

import (
	"context"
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
