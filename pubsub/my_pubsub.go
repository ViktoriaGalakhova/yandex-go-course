//go:build !solution

package pubsub

import (
	"context"
	"errors"
	"sync"
)

var _ Subscription = (*MySubscription)(nil)
var _ PubSub = (*MyPubSub)(nil)

type MySubscription struct {
	ps      *MyPubSub
	subj    string
	q       []any
	stopped bool
	doneCh  chan struct{}
	cb      MsgHandler
	mu      sync.Mutex
	cond    *sync.Cond
}

func (s *MySubscription) loop() {
	for {
		s.mu.Lock()
		for len(s.q) == 0 && !s.stopped {
			s.cond.Wait()
		}
		if s.stopped && len(s.q) == 0 {
			s.mu.Unlock()
			close(s.doneCh)
			return
		}
		msg := s.q[0]
		if len(s.q) == 1 {
			s.q = s.q[:0]
		} else {
			s.q = append(s.q[:0], s.q[1:]...)
		}
		s.mu.Unlock()
		s.cb(msg)
	}
}

func (s *MySubscription) enqueue(msg interface{}) {
	s.mu.Lock()
	if !s.stopped {
		s.q = append(s.q, msg)
		s.cond.Signal()
	}
	s.mu.Unlock()
}

func (s *MySubscription) shutdown() {
	s.mu.Lock()
	if !s.stopped {
		s.stopped = true
		s.cond.Broadcast()
	}
	s.mu.Unlock()
}

func (s *MySubscription) Unsubscribe() {
	s.ps.mu.Lock()
	if m, ok := s.ps.topics[s.subj]; ok {
		delete(m, s)
		if len(m) == 0 {
			delete(s.ps.topics, s.subj)
		}
	}
	s.ps.mu.Unlock()
	s.shutdown()
	<-s.doneCh
}

type MyPubSub struct {
	mu     sync.Mutex
	closed bool
	topics map[string]map[*MySubscription]struct{}
}

func NewPubSub() PubSub {
	return &MyPubSub{
		topics: make(map[string]map[*MySubscription]struct{}),
	}
}

func (p *MyPubSub) Subscribe(subj string, cb MsgHandler) (Subscription, error) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, errors.New("closed")
	}
	if _, ok := p.topics[subj]; !ok {
		p.topics[subj] = make(map[*MySubscription]struct{})
	}
	s := &MySubscription{
		ps:     p,
		subj:   subj,
		cb:     cb,
		doneCh: make(chan struct{}),
	}
	s.cond = sync.NewCond(&s.mu)
	p.topics[subj][s] = struct{}{}
	p.mu.Unlock()
	go s.loop()
	return s, nil
}

func (p *MyPubSub) Publish(subj string, msg interface{}) error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return errors.New("closed")
	}
	m, ok := p.topics[subj]
	if !ok || len(m) == 0 {
		p.mu.Unlock()
		return nil
	}
	subs := make([]*MySubscription, 0, len(m))
	for s := range m {
		subs = append(subs, s)
	}
	p.mu.Unlock()
	for _, s := range subs {
		s.enqueue(msg)
	}
	return nil
}

func (p *MyPubSub) Close(ctx context.Context) error {
	p.mu.Lock()
	var subs []*MySubscription
	var wg sync.WaitGroup
	done := make(chan struct{})
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	for _, m := range p.topics {
		for s := range m {
			subs = append(subs, s)
		}
	}
	p.topics = make(map[string]map[*MySubscription]struct{})
	p.mu.Unlock()
	for _, s := range subs {
		s.shutdown()
	}
	wg.Add(len(subs))
	for _, s := range subs {
		go func(ss *MySubscription) {
			defer wg.Done()
			<-ss.doneCh
		}(s)
	}
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
