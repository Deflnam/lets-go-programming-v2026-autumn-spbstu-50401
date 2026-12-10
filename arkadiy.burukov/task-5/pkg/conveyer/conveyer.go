package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefinedValue = "undefined"

var (
	errChanNotFound    = errors.New("chan not found")
	errConveyerStopped = errors.New("conveyer stopped")
)

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	handlers []func(context.Context) error
	stopCh   chan struct{}
	closed   bool
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: nil,
		stopCh:   make(chan struct{}),
		closed:   false,
	}
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.RLock()
	tasks := make([]func(context.Context) error, len(c.handlers))
	copy(tasks, c.handlers)
	c.mu.RUnlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		group    sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)

	for _, task := range tasks {
		group.Add(1)

		go func(processor func(context.Context) error) {
			defer group.Done()

			if err := processor(runCtx); err != nil {
				errOnce.Do(func() {
					firstErr = err

					cancel()
				})
			}
		}(task)
	}

	<-runCtx.Done()

	close(c.stopCh)
	group.Wait()
	c.closeChannels()

	return firstErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return errConveyerStopped
	}

	stream, exists := c.channels[input]
	if !exists {
		return fmt.Errorf("%w: %s", errChanNotFound, input)
	}

	select {
	case <-c.stopCh:
		return errConveyerStopped
	case stream <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	stream, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", errChanNotFound, output)
	}

	val, ok := <-stream
	if !ok {
		return undefinedValue, nil
	}

	return val, nil
}

func (c *Conveyer) closeChannels() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return
	}

	c.closed = true

	for _, stream := range c.channels {
		close(stream)
	}
}
