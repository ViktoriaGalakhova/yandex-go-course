//go:build !solution

package tparallel

import (
	"sync"
)

type T struct {
	up           *T
	lock         sync.Mutex
	done         sync.WaitGroup
	waiting      []*T
	wentParallel bool
	goSig        chan struct{}
	gate         chan struct{}
	gateOnce     sync.Once
}

func mkT(up *T) *T {
	return &T{
		up:    up,
		goSig: make(chan struct{}),
		gate:  make(chan struct{}),
	}
}

func (t *T) Parallel() {
	t.lock.Lock()
	if t.wentParallel {
		t.lock.Unlock()
		<-t.goSig
		return
	}
	t.wentParallel = true
	if t.up != nil {
		t.up.waiting = append(t.up.waiting, t)
	}
	t.lock.Unlock()

	t.gateOnce.Do(func() { close(t.gate) })
	<-t.goSig
}

func (t *T) Run(subtest func(t *T)) {
	child := mkT(t)
	t.done.Add(1)
	go func() {
		defer t.done.Done()
		child.execute(subtest)
	}()
	<-child.gate
}

func Run(topTests []func(t *T)) {
	root := mkT(nil)
	for _, f := range topTests {
		tc := mkT(root)
		root.done.Add(1)
		go func(fn func(*T), cur *T) {
			defer root.done.Done()
			cur.execute(fn)
		}(f, tc)
		<-tc.gate
	}

	root.lock.Lock()
	wq := root.waiting
	root.waiting = nil
	root.lock.Unlock()

	for _, ch := range wq {
		close(ch.goSig)
	}
	root.done.Wait()
}

func (t *T) execute(fn func(*T)) {
	fn(t)
	t.lock.Lock()
	wq := t.waiting
	t.waiting = nil
	t.lock.Unlock()

	for _, ch := range wq {
		close(ch.goSig)
	}
	t.done.Wait()
	if !t.wentParallel {
		t.gateOnce.Do(func() { close(t.gate) })
	}
}
