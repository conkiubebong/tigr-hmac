// Generates tests/vectors/mac_kdf.txt with Go's standard library
// (crypto/hmac, crypto/hkdf, crypto/pbkdf2; Go 1.24 or newer).
// Run from tests/generators/go: go run ./gen > ../../vectors/mac_kdf.txt
// Lines (tab separated, all byte strings in hex):
//   hmac    alg key msg tag
//   hkdf    alg salt ikm info length okm
//   pbkdf2  alg password salt iterations length dk
package main

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
)

type rng uint64

func (r *rng) next() byte {
	*r ^= *r << 13
	*r ^= *r >> 7
	*r ^= *r << 17
	return byte(*r >> 24)
}

func (r *rng) bytes(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = r.next()
	}
	return b
}

func main() {
	r := rng(0x1234567887654321)
	algs := []struct {
		name string
		h    func() hash.Hash
	}{
		{"sha224", sha256.New224},
		{"sha256", sha256.New},
		{"sha384", sha512.New384},
		{"sha512", sha512.New},
	}
	keyLens := []int{0, 1, 16, 32, 63, 64, 65, 100, 127, 128, 129, 200}
	msgLens := []int{0, 1, 55, 56, 64, 111, 112, 128, 300}
	for _, a := range algs {
		for _, kl := range keyLens {
			for _, ml := range msgLens {
				key := r.bytes(kl)
				msg := r.bytes(ml)
				m := hmac.New(a.h, key)
				m.Write(msg)
				fmt.Printf("hmac\t%s\t%s\t%s\t%x\n", a.name, hex.EncodeToString(key), hex.EncodeToString(msg), m.Sum(nil))
			}
		}
		hl := a.h().Size()
		for _, sl := range []int{0, 13, 32, 77} {
			for _, il := range []int{1, 22, 64} {
				for _, infoLen := range []int{0, 10, 50} {
					for _, ol := range []int{1, 16, hl, hl + 1, 82, 255 * hl} {
						salt := r.bytes(sl)
						ikm := r.bytes(il)
						info := r.bytes(infoLen)
						okm, err := hkdf.Key(a.h, ikm, salt, string(info), ol)
						if err != nil {
							panic(err)
						}
						fmt.Printf("hkdf\t%s\t%s\t%s\t%s\t%d\t%x\n", a.name, hex.EncodeToString(salt), hex.EncodeToString(ikm), hex.EncodeToString(info), ol, okm)
					}
				}
			}
		}
		for _, iters := range []int{1, 2, 3, 10, 100, 1000} {
			for _, dl := range []int{1, 20, 32, 64, 100} {
				pw := r.bytes(int(r.next()) % 100)
				salt := r.bytes(int(r.next()) % 40)
				dk, err := pbkdf2.Key(a.h, string(pw), salt, iters, dl)
				if err != nil {
					panic(err)
				}
				fmt.Printf("pbkdf2\t%s\t%s\t%s\t%d\t%d\t%x\n", a.name, hex.EncodeToString(pw), hex.EncodeToString(salt), iters, dl, dk)
			}
		}
	}
}
