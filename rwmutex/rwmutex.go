//go:build !solution

package rwmutex

type op int

const (
	opRLock op = iota
	opRUnlock
	opLock
	opUnlock
)

type req struct {
	op op
	d  chan struct{}
}

type RWMutex struct {
	reqs chan req
}

func New() *RWMutex {
	rw := &RWMutex{reqs: make(chan req)}
	go rw.loop()
	return rw
}

func (rw *RWMutex) loop() {
	readers := 0
	writerActive := false
	var rq []chan struct{}
	var wq []chan struct{}

	tryWake := func() {
		if !writerActive && readers == 0 && len(wq) > 0 {
			ch := wq[0]
			wq = wq[1:]
			writerActive = true
			close(ch)
			return
		} else if !writerActive && len(rq) > 0 {
			for _, ch := range rq {
				readers++
				close(ch)
			}
			rq = rq[:0]
		}
	}

	for r := range rw.reqs {
		switch r.op {
		case opRLock:
			if !writerActive && len(wq) == 0 {
				readers++
				close(r.d)
			} else {
				rq = append(rq, r.d)
			}

		case opRUnlock:
			if readers > 0 {
				readers--
			}
			tryWake()

		case opLock:
			wq = append(wq, r.d)
			tryWake()

		case opUnlock:
			if writerActive {
				writerActive = false
			}
			tryWake()
		}
	}
}

func (rw *RWMutex) RLock() {
	done := make(chan struct{})
	rw.reqs <- req{op: opRLock, d: done}
	<-done
}
func (rw *RWMutex) RUnlock() {
	rw.reqs <- req{op: opRUnlock}
}
func (rw *RWMutex) Lock() {
	done := make(chan struct{})
	rw.reqs <- req{op: opLock, d: done}
	<-done
}
func (rw *RWMutex) Unlock() {
	rw.reqs <- req{op: opUnlock}
}
