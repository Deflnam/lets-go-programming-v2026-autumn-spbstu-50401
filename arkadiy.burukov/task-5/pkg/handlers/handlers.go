package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratorPrefix     = "decorated: "
	noDecoratorSubstr   = "no decorator"
	noMultiplexerSubstr = "no multiplexer"
)

var (
	errCannotBeDecorated = errors.New("can't be decorated")
	errNoOutputChannels  = errors.New("no output channels")
)

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, noDecoratorSubstr) {
				return errCannotBeDecorated
			}

			if !strings.HasPrefix(data, decoratorPrefix) {
				data = decoratorPrefix + data
			}

			select {
			case <-ctx.Done():
				return nil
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
	if len(outputs) == 0 {
		return errNoOutputChannels
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			target := outputs[index%len(outputs)]
			index++

			select {
			case <-ctx.Done():
				return nil
			case target <- data:
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var group sync.WaitGroup

	for _, inCh := range inputs {
		group.Add(1)

		go func(stream <-chan string) {
			defer group.Done()

			consumeChannel(ctx, stream, output)
		}(inCh)
	}

	group.Wait()

	return nil
}

func consumeChannel(
	ctx context.Context,
	input <-chan string,
	output chan<- string,
) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-input:
			if !ok {
				return
			}

			if strings.Contains(data, noMultiplexerSubstr) {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case output <- data:
			}
		}
	}
}
