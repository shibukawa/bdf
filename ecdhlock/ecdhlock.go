// Package ecdhlock seals documents for one reader's P-256 key pair: the ecdh
// key slots of docs/spec.md §3.5. The content key is wrapped with a key
// agreed with ECDH between the reader's public key and a key made for the
// lock and forgotten once it is made.
//
// It is a package of its own so that a program that only converts, views or
// opens documents with a password does not link an elliptic curve (crypto/ecdh
// brings P-256 and its tables, about 120 KB, by being imported). The segment
// server (package segment) seals with it; @bdfkit/core opens ecdh slots with
// WebCrypto.
package ecdhlock

import (
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/shibukawa/bdf"
)

// info is the HKDF info of ecdh slots.
const info = "bdf ecdh v1"

// New makes a lock with a fresh content key that only the private key of
// reader unlocks (a P-256 key). The key the content key is wrapped with is
// agreed with ECDH between reader and a key made here, which is forgotten
// once the lock is made: when the reader forgets its private key too, as a
// key pair made for one request does, nobody can open what the lock sealed
// any more.
func New(reader *ecdh.PublicKey) (*bdf.Lock, error) {
	if reader.Curve() != ecdh.P256() {
		return nil, errors.New("ecdhlock: the reader's key is not a P-256 key")
	}
	eph, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	z, err := eph.ECDH(reader)
	if err != nil {
		return nil, err
	}
	epk := eph.PublicKey().Bytes()
	kek, err := deriveKEK(z, epk, reader.Bytes())
	if err != nil {
		return nil, err
	}
	return bdf.NewKEKLock(bdf.KeySlot{Type: bdf.KeyECDH, KDF: bdf.KDFHKDFSHA256, Crv: bdf.CurveP256, EPK: epk}, kek)
}

// Unlock opens an encrypted document with the private key it was sealed for
// (an ecdh key slot), as Reader.Unlock does with a password. It returns
// bdf.ErrWrongKey when no key slot opens with the key, and tries at most
// bdf.MaxECDHSlots slots.
func Unlock(r *bdf.Reader, priv *ecdh.PrivateKey) error {
	if priv.Curve() != ecdh.P256() {
		return errors.New("ecdhlock: the key is not a P-256 key")
	}
	rpk := priv.PublicKey().Bytes()
	tried := 0
	return r.UnlockKEK(func(s *bdf.KeySlot) ([]byte, error) {
		if s.Type != bdf.KeyECDH {
			return nil, nil
		}
		if tried++; tried > bdf.MaxECDHSlots {
			return nil, &bdf.FormatError{Msg: fmt.Sprintf("more than %d ecdh key slots", bdf.MaxECDHSlots)}
		}
		if s.Crv != bdf.CurveP256 {
			return nil, &bdf.FormatError{Msg: fmt.Sprintf("unknown curve %q", s.Crv)}
		}
		if s.KDF != bdf.KDFHKDFSHA256 {
			return nil, &bdf.FormatError{Msg: fmt.Sprintf("unknown key derivation %q", s.KDF)}
		}
		epk, err := ecdh.P256().NewPublicKey(s.EPK)
		if err != nil {
			return nil, &bdf.FormatError{Msg: "bad public key in an ecdh key slot"}
		}
		z, err := priv.ECDH(epk)
		if err != nil {
			return nil, err
		}
		return deriveKEK(z, s.EPK, rpk)
	})
}

// deriveKEK derives the key-encryption key of an ecdh slot from the shared
// secret, binding both public keys into it.
func deriveKEK(z, epk, rpk []byte) ([]byte, error) {
	salt := sha256.Sum256(append(append([]byte{}, epk...), rpk...))
	return hkdf.Key(sha256.New, z, salt[:], info, 32)
}
