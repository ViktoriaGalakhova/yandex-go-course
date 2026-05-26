//go:build !solution

package keylock

import (
	"sort"
	"sync"
)

type KeyLock struct {
	mu      sync.Mutex
	held    map[string]struct{}
	queue   []*node
	waitCnt map[string]int
}

type node struct {
	set    []string
	ch     chan struct{}
	cancel <-chan struct{}
	taken  bool
}

func New() *KeyLock {
	return &KeyLock{
		held:    make(map[string]struct{}),
		waitCnt: make(map[string]int),
	}
}

func (l *KeyLock) LockKeys(keys []string, cancel <-chan struct{}) (bool, func()) {
	ks := canon(keys)
	n := &node{set: ks, ch: make(chan struct{}), cancel: cancel}
	l.mu.Lock()
	if l.free(ks) {
		l.take(ks)
		l.mu.Unlock()
		return false, l.makeUnlock(ks)
	}
	l.queue = append(l.queue, n)
	for _, k := range ks {
		l.waitCnt[k]++
	}
	l.mu.Unlock()

	select {
	case <-n.ch:
		if cancel != nil {
			select {
			case <-cancel:
				l.mu.Lock()
				if n.taken {
					l.release(ks)
					l.wakeupMaybe(ks)
				}
				l.mu.Unlock()
				return true, nil
			default:
			}
		}
		return false, l.makeUnlock(ks)
	case <-cancel:
		l.mu.Lock()
		if !n.taken {
			for i, q := range l.queue {
				if q == n {
					l.queue = append(l.queue[:i], l.queue[i+1:]...)
					break
				}
			}
			for _, k := range ks {
				if l.waitCnt[k] > 1 {
					l.waitCnt[k]--
				} else {
					delete(l.waitCnt, k)
				}
			}
			l.mu.Unlock()
			return true, nil
		}
		l.release(ks)
		l.wakeupMaybe(ks)
		l.mu.Unlock()
		return true, nil
	}
}

func canon(keys []string) []string {
	tmp := append([]string(nil), keys...)
	out := tmp[:0]
	sort.Strings(tmp)
	for i, k := range tmp {
		if i == 0 || k != tmp[i-1] {
			out = append(out, k)
		}
	}
	return append([]string(nil), out...)
}

func (l *KeyLock) makeUnlock(ks []string) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			l.release(ks)
			l.wakeupMaybe(ks)
			l.mu.Unlock()
		})
	}
}

func (l *KeyLock) free(ks []string) bool {
	for _, k := range ks {
		if _, ok := l.held[k]; ok {
			return false
		}
	}
	return true
}

func (l *KeyLock) take(ks []string) {
	for _, k := range ks {
		l.held[k] = struct{}{}
	}
}

func (l *KeyLock) release(ks []string) {
	for _, k := range ks {
		delete(l.held, k)
	}
}

func (l *KeyLock) wakeupMaybe(freed []string) {
	ok := false
	for _, k := range freed {
		if l.waitCnt[k] > 0 {
			ok = true
			break
		}
	}
	if !ok {
		return
	}
	l.wakeup()
}

func (l *KeyLock) wakeup() {
	i := 0
	for i < len(l.queue) {
		n := l.queue[i]
		select {
		case <-n.cancel:
			for _, k := range n.set {
				if l.waitCnt[k] > 1 {
					l.waitCnt[k]--
				} else {
					delete(l.waitCnt, k)
				}
			}
			l.queue = append(l.queue[:i], l.queue[i+1:]...)
			continue
		default:
		}
		if l.free(n.set) {
			l.take(n.set)
			n.taken = true
			close(n.ch)
			for _, k := range n.set {
				if l.waitCnt[k] > 1 {
					l.waitCnt[k]--
				} else {
					delete(l.waitCnt, k)
				}
			}
			l.queue = append(l.queue[:i], l.queue[i+1:]...)
			continue
		}
		i++
	}
}
