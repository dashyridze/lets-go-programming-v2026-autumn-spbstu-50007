package conveyor

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type Conveyor interface {
	RegisterDecorator(fn func(context.Context, chan string, chan string) error, input, output string)
	RegisterMultiplexer(fn func(context.Context, []chan string, chan string) error, inputs []string, output string)
	RegisterSeparator(fn func(context.Context, chan string, []chan string) error, input string, outputs []string)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type conveyor struct {
	size     int
	channels map[string]chan string
	workers  []func(context.Context) error
	mu       sync.RWMutex
}

func New(size int) Conveyor {
	return &conveyor{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *conveyor) getChan(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ch, ok := c.channels[name]; ok {
		return ch
	}
	ch := make(chan string, c.size)
	c.channels[name] = ch
	return ch
}

func (c *conveyor) RegisterDecorator(fn func(context.Context, chan string, chan string) error, input, output string) {
	inCh := c.getChan(input)
	outCh := c.getChan(output)
	c.workers = append(c.workers, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *conveyor) RegisterSeparator(fn func(context.Context, chan string, []chan string) error, input string, outputs []string) {
	inCh := c.getChan(input)
	outChs := make([]chan string, len(outputs))
	for i, name := range outputs {
		outChs[i] = c.getChan(name)
	}
	c.workers = append(c.workers, func(ctx context.Context) error {
		return fn(ctx, inCh, outChs)
	})
}

func (c *conveyor) RegisterMultiplexer(fn func(context.Context, []chan string, chan string) error, inputs []string, output string) {
	inChs := make([]chan string, len(inputs))
	for i, name := range inputs {
		inChs[i] = c.getChan(name)
	}
	outCh := c.getChan(output)
	c.workers = append(c.workers, func(ctx context.Context) error {
		return fn(ctx, inChs, outCh)
	})
}

func (c *conveyor) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	errCh := make(chan error, len(c.workers))
	wg.Add(len(c.workers))

	for _, worker := range c.workers {
		go func(w func(context.Context) error) {
			defer wg.Done()
			if err := w(ctx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(worker)
	}

	var retErr error
	select {
	case <-ctx.Done():
		retErr = ctx.Err()
	case err := <-errCh:
		retErr = err
		cancel()
	}

	wg.Wait()

	c.mu.Lock()
	for _, ch := range c.channels {
		close(ch)
	}
	c.mu.Unlock()

	return retErr
}

func (c *conveyor) Send(input string, data string) error {
	c.mu.RLock()
	ch, ok := c.channels[input]
	c.mu.RUnlock()
	if !ok {
		return ErrChanNotFound
	}
	ch <- data
	return nil
}

func (c *conveyor) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, ok := c.channels[output]
	c.mu.RUnlock()
	if !ok {
		return "", ErrChanNotFound
	}
	val, ok := <-ch
	if !ok {
		return Undefined, nil
	}
	return val, nil
}
