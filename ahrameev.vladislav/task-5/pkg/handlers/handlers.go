package handlers

import (
	"context"
	"errors"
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
				return ctx.Err()
			}
		case <-ctx.Done():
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
					default:
						safeClose(output)

						return nil
					}
				default:
					safeClose(output)

					return nil
				}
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
		for _, ch := range outputs {
			safeClose(ch)
		}
	}()

	index := 0

	for {
		select {
		case data, ok := <-input:
			if !ok {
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
				return ctx.Err()
			}
		case <-ctx.Done():
			for {
				select {
				case data, ok := <-input:
					if !ok {
						return nil
					}

					if len(outputs) == 0 {
						continue
					}

					ch := outputs[index%len(outputs)]
					index++

					select {
					case ch <- data:
					default:
						return nil
					}
				default:
					return nil
				}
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
					return ctx.Err()
				}
			case <-ctx.Done():
				for _, ch := range inputs {
					if ch != nil {
						for {
							select {
							case data, ok := <-ch:
								if !ok {
									goto drainDone
								}

								if strings.Contains(data, "no multiplexer") {
									continue
								}

								select {
								case output <- data:
								default:
									return nil
								}
							default:
								goto drainDone
							}
						}
					}
				}

			drainDone:
				return nil
			}
		}
	}

	return nil
}
