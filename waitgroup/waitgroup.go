//go:build !solution

package waitgroup

type (
	addR struct {
		del  int
		resp chan bool
	}
	waitR struct {
		resp chan chan struct{}
	}
)

type WaitGroup struct {
	req chan any
}

func New() *WaitGroup {
	wg := &WaitGroup{req: make(chan any)}
	go wg.loop()
	return wg
}

func (wg *WaitGroup) loop() {
	cnt := 0
	d := make(chan struct{})
	close(d)
	for r := range wg.req {
		switch v := r.(type) {
		case waitR:
			v.resp <- d
			close(v.resp)

		case addR:
			newCnt := cnt + v.del
			if newCnt < 0 {
				v.resp <- true
				close(v.resp)
				continue
			} else if cnt == 0 {
				d = make(chan struct{})
			}
			cnt = newCnt
			if cnt == 0 {
				close(d)
			}
			v.resp <- false
			close(v.resp)
		}
	}
}

func (wg *WaitGroup) Add(delta int) {
	resp := make(chan bool, 1)
	wg.req <- addR{del: delta, resp: resp}
	if <-resp {
		panic("negative WaitGroup counter")
	}
}

func (wg *WaitGroup) Done() {
	wg.Add(-1)
}

func (wg *WaitGroup) Wait() {
	resp := make(chan chan struct{}, 1)
	wg.req <- waitR{resp: resp}
	done := <-resp
	<-done
}
