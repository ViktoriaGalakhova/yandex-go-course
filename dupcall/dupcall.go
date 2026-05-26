//go:build !solution

package dupcall

import (
	"context"
	"sync"
)

type Call struct {
	mu  sync.Mutex
	cur *worker
}

type worker struct {
	ctx    context.Context
	cancel context.CancelFunc
	result interface{}
	done   chan struct{}
	refcnt int
	err    error
}

func (c *Call) getOrStart(cb func(context.Context) (interface{}, error)) *worker {
	c.mu.Lock()
	w := c.cur
	if w == nil {
		w = &worker{done: make(chan struct{}), refcnt: 1}
		w.ctx, w.cancel = context.WithCancel(context.Background())
		c.cur = w
		go c.run(w, cb)
	} else {
		w.refcnt++
	}
	c.mu.Unlock()
	return w
}

func (c *Call) run(w *worker, cb func(context.Context) (interface{}, error)) {
	res, err := cb(w.ctx)
	c.mu.Lock()
	w.result, w.err = res, err
	close(w.done)
	if c.cur == w {
		c.cur = nil
	}
	c.mu.Unlock()
}

func (c *Call) drop(w *worker) {
	c.mu.Lock()
	w.refcnt--
	if w.refcnt == 0 {
		w.cancel()
	}
	c.mu.Unlock()
}

func (c *Call) Do(ctx context.Context, cb func(context.Context) (interface{}, error)) (interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	w := c.getOrStart(cb)
	select {
	case <-ctx.Done():
		c.drop(w)
		return nil, ctx.Err()
	case <-w.done:
		return w.result, w.err
	}
}
