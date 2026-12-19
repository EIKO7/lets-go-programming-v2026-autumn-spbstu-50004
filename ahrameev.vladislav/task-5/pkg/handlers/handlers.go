package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

const decoratorPrefix = "decorated: "

const drainTimeout = 100 * time.Millisecond

func safeClose(channel chan string) {
	defer func() {
		_ = recover()
	}()

	close(channel)
}

func transformData(data string) string {
	if strings.Contains(data, "no decorator") {
		return data
	}

	if !strings.HasPrefix(data, decoratorPrefix) {
		return decoratorPrefix + data
	}

	return data
}

func drainDecorator(input, output chan string) {
	timeout := time.After(drainTimeout)

	for {
		select {
		case data, ok := <-input:
			if !ok {
				return
			}

			select {
			case output <- transformData(data):
			case <-timeout:
				return
			}
		case <-timeout:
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
				drainDecorator(input, output)
				safeClose(output)

				return fmt.Errorf("context canceled: %w", ctx.Err())
			}
		case <-ctx.Done():
			drainDecorator(input, output)
			safeClose(output)

			return fmt.Errorf("context canceled: %w", ctx.Err())
		}
	}
}

func drainSeparator(input chan string, outputs []chan string, index *int) {
	timeout := time.After(drainTimeout)

	for {
		select {
		case data, ok := <-input:
			if !ok {
				return
			}

			if len(outputs) == 0 {
				continue
			}

			channel := outputs[(*index)%len(outputs)]
			*index++

			select {
			case channel <- data:
			case <-timeout:
				return
			}
		case <-timeout:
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
				for _, channel := range outputs {
					safeClose(channel)
				}

				return nil
			}

			if len(outputs) == 0 {
				continue
			}

			channel := outputs[index%len(outputs)]
			index++

			select {
			case channel <- data:
			case <-ctx.Done():
				drainSeparator(input, outputs, &index)

				for _, channel := range outputs {
					safeClose(channel)
				}

				return fmt.Errorf("context canceled: %w", ctx.Err())
			}
		case <-ctx.Done():
			drainSeparator(input, outputs, &index)

			for _, channel := range outputs {
				safeClose(channel)
			}

			return fmt.Errorf("context canceled: %w", ctx.Err())
		}
	}
}

func drainMultiplexer(inputs []chan string, output chan string) {
	timeout := time.After(drainTimeout)

	for _, channel := range inputs {
		if channel == nil {
			continue
		}

		for {
			select {
			case data, ok := <-channel:
				if !ok {
					goto nextChannel
				}

				if strings.Contains(data, "no multiplexer") {
					continue
				}

				select {
				case output <- data:
				case <-timeout:
					return
				}
			case <-timeout:
				return
			}
		}

	nextChannel:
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
