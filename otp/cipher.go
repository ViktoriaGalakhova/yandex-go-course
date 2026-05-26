//go:build !solution

package otp

import (
	"io"
)

type flowReader struct {
	r     io.Reader
	prng  io.Reader
	bufer []byte
}

type flowWriter struct {
	w     io.Writer
	prng  io.Reader
	bufer []byte
}

func NewReader(r io.Reader, prng io.Reader) io.Reader {
	return &flowReader{
		r:    r,
		prng: prng,
	}
}

func NewWriter(w io.Writer, prng io.Reader) io.Writer {
	return &flowWriter{
		w:    w,
		prng: prng,
	}
}

func (f *flowReader) Read(p []byte) (int, error) {
	n, err := f.r.Read(p)

	if len(f.bufer) < n {
		f.bufer = make([]byte, n)
	}
	_, errPrng := io.ReadFull(f.prng, f.bufer[:n])
	if errPrng != nil {
		return 0, errPrng
	}
	for i := 0; i < n; i++ {
		p[i] = p[i] ^ f.bufer[i]
	}
	return n, err
}

func (f *flowWriter) Write(p []byte) (int, error) {
	if len(f.bufer) < len(p) {
		f.bufer = make([]byte, len(p))
	}
	_, errPrng := io.ReadFull(f.prng, f.bufer[:len(p)])
	if errPrng != nil {
		return 0, errPrng
	}
	for i := 0; i < len(p); i++ {
		f.bufer[i] = p[i] ^ f.bufer[i]
	}

	totalWritten := 0
	for totalWritten < len(p) {
		n, err := f.w.Write(f.bufer[totalWritten:])
		totalWritten += n
		if err != nil {
			return totalWritten, err
		}
	}
	return totalWritten, nil
}
