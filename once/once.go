//go:build !solution

package once

type Once struct {
	d chan struct{}
	s chan struct{}
}

func New() *Once {
	return &Once{
		d: make(chan struct{}),
		s: make(chan struct{}, 1),
	}
}
func (o *Once) Do(f func()) {
	select {
	case o.s <- struct{}{}:
		defer func() {
			close(o.d)
			if r := recover(); r != nil {
				panic(r)
			}
		}()
		f()
	case <-o.d:
		return
	}
}
