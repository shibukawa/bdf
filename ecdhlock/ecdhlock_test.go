package ecdhlock

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/shibukawa/bdf"
)

func sealed(t *testing.T, lock *bdf.Lock) *bdf.Reader {
	t.Helper()
	d := bdf.NewDocument()
	d.Meta.DC.Title = bdf.DCValues{"secret title"}
	o := bdf.NewObject()
	o.FillRect(0, 0, 10, 10)
	h, _ := d.AddObject(o)
	d.NewView("pages", bdf.ViewFixed, "").AddPage(100, 100, bdf.Layer{Role: bdf.RoleBody, Obj: h})
	d.Lock = lock
	var b bytes.Buffer
	if err := d.WriteSingle(&b); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b.Bytes(), []byte("secret title")) {
		t.Fatal("the title is in the clear")
	}
	r, err := bdf.OpenSingle(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSealAndUnlock(t *testing.T) {
	priv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	lock, err := New(priv.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	r := sealed(t, lock)
	if !r.Locked() {
		t.Fatal("not locked")
	}
	other, _ := ecdh.P256().GenerateKey(rand.Reader)
	if err := Unlock(r, other); !errors.Is(err, bdf.ErrWrongKey) {
		t.Fatalf("another key: %v", err)
	}
	if err := r.Unlock("password"); !errors.Is(err, bdf.ErrWrongPassword) {
		t.Fatalf("a password: %v", err)
	}
	if err := Unlock(r, priv); err != nil {
		t.Fatal(err)
	}
	if got := r.Manifest.Meta.DC.Title; len(got) != 1 || got[0] != "secret title" {
		t.Fatalf("title = %v", got)
	}
}

func TestOtherCurves(t *testing.T) {
	x, _ := ecdh.X25519().GenerateKey(rand.Reader)
	if _, err := New(x.PublicKey()); err == nil {
		t.Error("New took an X25519 key")
	}
	priv, _ := ecdh.P256().GenerateKey(rand.Reader)
	lock, _ := New(priv.PublicKey())
	if err := Unlock(sealed(t, lock), x); err == nil || errors.Is(err, bdf.ErrWrongKey) {
		t.Errorf("Unlock with an X25519 key: %v", err)
	}
}

func TestPasswordSlotsPassedOver(t *testing.T) {
	lock, _ := bdf.NewPasswordLock("pw", 1000)
	priv, _ := ecdh.P256().GenerateKey(rand.Reader)
	if err := Unlock(sealed(t, lock), priv); !errors.Is(err, bdf.ErrWrongKey) {
		t.Fatalf("a password lock: %v", err)
	}
}

// TestDeriveKEK pins the derivation of docs/spec.md §3.5, which
// @bdfkit/core does again with WebCrypto.
func TestDeriveKEK(t *testing.T) {
	z := bytes.Repeat([]byte{1}, 32)
	epk := append([]byte{4}, bytes.Repeat([]byte{2}, 64)...)
	rpk := append([]byte{4}, bytes.Repeat([]byte{3}, 64)...)
	k, err := deriveKEK(z, epk, rpk)
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(k); got != wantKEK {
		t.Fatalf("kek = %s", got)
	}
}

const wantKEK = "0cc1a597d43455161b5edd731e28bb0a0a1dc61211f5c61cf17b1bcce3e13bd1"
