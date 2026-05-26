//go:build !solution

package genericsum

import (
	"math/cmplx"
	"sort"
	"sync"
)

type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~string
}

type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~complex64 | ~complex128
}

func Min[T Ordered](a, b T) T {
	if b < a {
		return b
	}
	return a
}

func SortSlice[S ~[]E, E Ordered](s S) {
	data := []E(s)
	sort.Slice(data, func(i, j int) bool {
		return data[i] < data[j]
	})
}

func MapsEqual[M ~map[K]V, K comparable, V comparable](a, b M) bool {
	if len(a) != len(b) {
		return false
	}

	for k := range a {
		va := a[k]
		vb, ok := b[k]
		if !ok {
			return false
		}
		if va != vb {
			return false
		}
	}

	return true
}

func SliceContains[S ~[]E, E comparable](s S, v E) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func MergeChans[T any](chs ...<-chan T) <-chan T {
	out := make(chan T)

	var wg sync.WaitGroup
	wg.Add(len(chs))

	for _, in := range chs {
		in := in
		go func(c <-chan T) {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}(in)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func IsHermitianMatrix[T Numeric](m [][]T) bool {
	n := len(m)
	if n == 0 {
		return true
	}

	for i := 0; i < n; i++ {
		if len(m[i]) != n {
			return false
		}
	}

	if cm, ok := any(m).([][]complex64); ok {
		return isHermitianC64(cm)
	}
	if cm, ok := any(m).([][]complex128); ok {
		return isHermitianC128(cm)
	}

	for i := 0; i < n; i++ {
		for j := i; j < n; j++ {
			if m[i][j] != m[j][i] {
				return false
			}
		}
	}
	return true
}

func isHermitianC64(m [][]complex64) bool {
	n := len(m)

	for i := 0; i < n; i++ {
		if imag(m[i][i]) != 0 {
			return false
		}
		for j := i + 1; j < n; j++ {
			a := m[i][j]
			b := m[j][i]
			if a != complex64(cmplx.Conj(complex128(b))) {
				return false
			}
		}
	}
	return true
}

func isHermitianC128(m [][]complex128) bool {
	n := len(m)

	for i := 0; i < n; i++ {
		if imag(m[i][i]) != 0 {
			return false
		}
		for j := i + 1; j < n; j++ {
			a := m[i][j]
			b := m[j][i]
			if a != cmplx.Conj(b) {
				return false
			}
		}
	}
	return true
}
