package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	processor func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChannel(input)
	outCh := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return processor(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	processor func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChans := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		inChans = append(inChans, c.getOrCreateChannel(name))
	}

	outCh := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return processor(ctx, inChans, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	processor func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChannel(input)

	outChans := make([]chan string, 0, len(outputs))

	for _, name := range outputs {
		outChans = append(outChans, c.getOrCreateChannel(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return processor(ctx, inCh, outChans)
	})
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	if stream, exists := c.channels[name]; exists {
		return stream
	}

	stream := make(chan string, c.size)
	c.channels[name] = stream

	return stream
}
