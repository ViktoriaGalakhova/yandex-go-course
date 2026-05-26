//go:build !solution

package blowfish

// #cgo pkg-config: libcrypto
// #cgo CFLAGS: -Wno-deprecated-declarations
// #include <openssl/blowfish.h>
import "C"

import "unsafe"

type Blowfish struct {
	k C.BF_KEY
}

func New(key []byte) *Blowfish {
	b := &Blowfish{}
	var p *C.uchar
	if len(key) > 0 {
		p = (*C.uchar)(unsafe.Pointer(&key[0]))
	}
	C.BF_set_key(&b.k, C.int(len(key)), p)
	return b
}

func (b *Blowfish) BlockSize() int { return 8 }

func (b *Blowfish) Encrypt(dst, src []byte) { b.ecb(dst, src, C.int(C.BF_ENCRYPT)) }

func (b *Blowfish) Decrypt(dst, src []byte) { b.ecb(dst, src, C.int(C.BF_DECRYPT)) }

func (b *Blowfish) ecb(dst, src []byte, enc C.int) {
	if len(src) < 8 || len(dst) < 8 {
		panic("blowfish")
	}

	d0 := uintptr(unsafe.Pointer(&dst[0]))
	s0 := uintptr(unsafe.Pointer(&src[0]))
	if d0 < s0+8 && s0 < d0+8 {
		var tmp [8]byte
		copy(tmp[:], src[:8])
		C.BF_ecb_encrypt(
			(*C.uchar)(unsafe.Pointer(&tmp[0])),
			(*C.uchar)(unsafe.Pointer(&dst[0])),
			&b.k,
			enc,
		)
		return
	}

	C.BF_ecb_encrypt(
		(*C.uchar)(unsafe.Pointer(&src[0])),
		(*C.uchar)(unsafe.Pointer(&dst[0])),
		&b.k,
		enc,
	)
}
