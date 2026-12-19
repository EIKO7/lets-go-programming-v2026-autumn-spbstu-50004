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

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("context canceled: %w", ctx.Err())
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
			case <-ctx.Done():
				return fmt.Errorf("context canceled: %w", ctx.Err())
			case output <- data:
			}
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	defer func() {
		for _, channel := range outputs {
			safeClose(channel)
		}
	}()

	index := 0

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("context canceled: %w", ctx.Err())
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if len(outputs) == 0 {
				continue
			}

			channel := outputs[index%len(outputs)]
			index++

			select {
			case <-ctx.Done():
				return fmt.Errorf("context canceled: %w", ctx.Err())
			case channel <- data:
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	defer safeClose(output)

	if len(inputs) == 0 {
		return nil
	}

	closedCount := 0

	for closedCount < len(inputs) {
		for channelIndex, channel := range inputs {
			if channel == nil {
				continue
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("context canceled: %w", ctx.Err())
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
				case <-ctx.Done():
					return fmt.Errorf("context canceled: %w", ctx.Err())
				case output <- data:
				}
			}
		}
	}

	return nil
}
