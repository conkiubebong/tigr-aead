// Generates tests/vectors/aead.txt with Go's crypto/aes, crypto/cipher and
// golang.org/x/crypto (chacha20, chacha20poly1305, poly1305).
// Run from tests/generators/go: go run ./gen > ../../vectors/aead.txt
// Lines (tab separated, byte strings in hex):
//   aes       key plaintext ciphertext            (one block)
//   gcm       key nonce plaintext aad sealed
//   ccp       key nonce12 plaintext aad sealed    (ChaCha20-Poly1305)
//   xccp      key nonce24 plaintext aad sealed    (XChaCha20-Poly1305)
//   poly1305  key message tag
//   chacha20  key nonce12 counter input output
//   hchacha20 key nonce16 subkey
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/chacha20"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/poly1305"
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

func h(b []byte) string { return hex.EncodeToString(b) }

func main() {
	r := rng(0xdeadbeefcafef00d)
	// AES blocks
	for _, kl := range []int{16, 24, 32} {
		for i := 0; i < 20; i++ {
			key := r.bytes(kl)
			pt := r.bytes(16)
			c, _ := aes.NewCipher(key)
			ct := make([]byte, 16)
			c.Encrypt(ct, pt)
			fmt.Printf("aes\t%s\t%s\t%s\n", h(key), h(pt), h(ct))
		}
	}
	lens := []int{0, 1, 15, 16, 17, 31, 32, 33, 63, 64, 65, 100, 127, 128, 129, 255, 1000}
	aadLens := []int{0, 1, 12, 16, 20, 33}
	// AES-GCM
	for _, kl := range []int{16, 24, 32} {
		for _, pl := range lens {
			for _, al := range aadLens {
				key := r.bytes(kl)
				pt := r.bytes(pl)
				aad := r.bytes(al)
				nonce := r.bytes(12)
				c, _ := aes.NewCipher(key)
				g, _ := cipher.NewGCM(c)
				fmt.Printf("gcm\t%s\t%s\t%s\t%s\t%s\n", h(key), h(nonce), h(pt), h(aad), h(g.Seal(nil, nonce, pt, aad)))
			}
		}
		// odd nonce sizes (Go only)
		for _, ns := range []int{1, 8, 13, 16, 60} {
			key := r.bytes(kl)
			pt := r.bytes(40)
			aad := r.bytes(7)
			nonce := r.bytes(ns)
			c, _ := aes.NewCipher(key)
			g, _ := cipher.NewGCMWithNonceSize(c, ns)
			fmt.Printf("gcm\t%s\t%s\t%s\t%s\t%s\n", h(key), h(nonce), h(pt), h(aad), h(g.Seal(nil, nonce, pt, aad)))
		}
	}
	// ChaCha20-Poly1305 and XChaCha20-Poly1305
	for _, pl := range lens {
		for _, al := range aadLens {
			key := r.bytes(32)
			pt := r.bytes(pl)
			aad := r.bytes(al)
			nonce := r.bytes(12)
			a, _ := chacha20poly1305.New(key)
			fmt.Printf("ccp\t%s\t%s\t%s\t%s\t%s\n", h(key), h(nonce), h(pt), h(aad), h(a.Seal(nil, nonce, pt, aad)))
			nonce24 := r.bytes(24)
			x, _ := chacha20poly1305.NewX(key)
			fmt.Printf("xccp\t%s\t%s\t%s\t%s\t%s\n", h(key), h(nonce24), h(pt), h(aad), h(x.Seal(nil, nonce24, pt, aad)))
		}
	}
	// Poly1305
	for _, ml := range []int{0, 1, 15, 16, 17, 31, 32, 33, 48, 64, 100, 255, 1024} {
		for i := 0; i < 4; i++ {
			key := r.bytes(32)
			msg := r.bytes(ml)
			var k [32]byte
			copy(k[:], key)
			var tag [16]byte
			poly1305.Sum(&tag, msg, &k)
			fmt.Printf("poly1305\t%s\t%s\t%s\n", h(key), h(msg), h(tag[:]))
		}
	}
	// Poly1305 edge keys: all-ones r and s
	for _, fill := range []byte{0x00, 0xff} {
		key := make([]byte, 32)
		for i := range key {
			key[i] = fill
		}
		msg := make([]byte, 64)
		for i := range msg {
			msg[i] = 0xff
		}
		var k [32]byte
		copy(k[:], key)
		var tag [16]byte
		poly1305.Sum(&tag, msg, &k)
		fmt.Printf("poly1305\t%s\t%s\t%s\n", h(key), h(msg), h(tag[:]))
	}
	// ChaCha20 stream, various counters including wraparound-free large ones
	for _, ml := range []int{0, 1, 63, 64, 65, 200, 1000} {
		for _, ctr := range []uint32{0, 1, 7, 0xffffff00} {
			key := r.bytes(32)
			nonce := r.bytes(12)
			in := r.bytes(ml)
			out := make([]byte, ml)
			c, _ := chacha20.NewUnauthenticatedCipher(key, nonce)
			c.SetCounter(ctr)
			c.XORKeyStream(out, in)
			fmt.Printf("chacha20\t%s\t%s\t%d\t%s\t%s\n", h(key), h(nonce), ctr, h(in), h(out))
		}
	}
	for i := 0; i < 10; i++ {
		key := r.bytes(32)
		nonce := r.bytes(16)
		sub, _ := chacha20.HChaCha20(key, nonce)
		fmt.Printf("hchacha20\t%s\t%s\t%s\n", h(key), h(nonce), h(sub))
	}
}
