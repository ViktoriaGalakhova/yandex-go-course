//go:build !solution

package gzep

import (
	"compress/gzip"
	"io"
)

const poolN = 128

var q = make(chan *gzip.Writer, poolN)

func init() {
	for i := 0; i < poolN; i++ {
		zw, _ := gzip.NewWriterLevel(io.Discard, gzip.HuffmanOnly)
		q <- zw
	}
}

func Encode(data []byte, w io.Writer) error {
	zw := <-q

	zw.Reset(w)
	_, e1 := zw.Write(data)
	e2 := zw.Close()

	zw.Reset(io.Discard)
	q <- zw

	if e1 != nil {
		return e1
	}
	return e2
}
