package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

const decoratorPrefix = "decorated: "

func safeClose(channel chan string) {
	defer func() {
		_ = recover()
	}()

	close(channel)
}

func drainDecorator(input, output chan string, transform func(string) string) {
	for {
		select {
		case data, ok := <-input:
			if !ok {
				return
			}

			select {
			case output <- transform(data):
			default:
				return
			}
		default:
			return
		}
	}
}

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case data, ok := <-input:
			if !ok {
				safeClose(output)

				return nil
			}

			if strings.Contains(data, "no decorator") {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(data, decoratorPrefix) {
				data = decoratorPrefix + data
			}

			select {
			case output <- data:
			case <-ctx.Done():
				drainDecorator(input, output, func(s string) string {
					if strings.Contains(s, "no decorator") {
						return s
					}

					if !strings.HasPrefix(s, decoratorPrefix) {
						return decoratorPrefix + s
					}

					return s
				})

				safeClose(output)

				return fmt.Errorf("context canceled: %w", ctx.Err())
			}
		case <-ctx.Done():
			drainDecorator(input, output, func(s string) string {
				if strings.Contains(s, "no decorator") {
					return s
				}

				if !strings.HasPrefix(s, decoratorPrefix) {
					return decoratorPrefix + s
				}

				return s
			})

			safeClose(output)

			return fmt.Errorf("context canceled: %w", ctx.Err())
		}
	}
}

func drainSeparator(input chan string, outputs []chan string, index *int) {
	for {
		select {
		case data, ok := <-input:
			if !ok {
				return
			}

			if len(outputs) == 0 {
				continue
			}

			ch := outputs[(*index)%len(outputs)]
			*index++

			select {
			case ch <- data:
			default:
				return
			}
		default:
			return
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	index := 0

	for {
		select {
		case data, ok := <-input:
			if !ok {
				for _, ch := range outputs {
					safeClose(ch)
				}

				return nil
			}

			if len(outputs) == 0 {
				continue
			}

			ch := outputs[index%len(outputs)]
			index++

			select {
			case ch <- data:
			case <-ctx.Done():
				drainSeparator(input, outputs, &index)

				for _, ch := range outputs {
					safeClose(ch)
				}

				return fmt.Errorf("context canceled: %w", ctx.Err())
			}
		case <-ctx.Done():
			drainSeparator(input, outputs, &index)

			for _, ch := range outputs {
				safeClose(ch)
			}

			return fmt.Errorf("context canceled: %w", ctx.Err())
		}
	}
}

func drainMultiplexer(inputs []chan string, output chan string) {
	for _, ch := range inputs {
		if ch == nil {
			continue
		}

		for {
			select {
			case data, ok := <-ch:
				if !ok {
					return
				}

				if strings.Contains(data, "no multiplexer") {
					continue
				}

				select {
				case output <- data:
				default:
					return
				}
			default:
				return
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	if len(inputs) == 0 {
		safeClose(output)

		return nil
	}

	closedCount := 0

	for closedCount < len(inputs) {
		for channelIndex, channel := range inputs {
			if channel == nil {
				continue
			}

			select {
			case data, ok := <-channel:
				if !ok {
					inputs[channelIndex] = nil
					closedCount++

					continue
				}

				if strings.Contains(data, "no multiplexer") {
					continue
				}

				select {
				case output <- data:
				case <-ctx.Done():
					drainMultiplexer(inputs, output)

					safeClose(output)

					return fmt.Errorf("context canceled: %w", ctx.Err())
				}
			case <-ctx.Done():
				drainMultiplexer(inputs, output)

				safeClose(output)

				return fmt.Errorf("context canceled: %w", ctx.Err())
			}
		}
	}

	safeClose(output)

	return nil
}
