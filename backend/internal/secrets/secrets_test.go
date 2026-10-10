package secrets

import "testing"

func TestRoundTrip(t *testing.T) {
	b, err := NewBox("pass")
	if err != nil {
		t.Fatal(err)
	}
	enc, err := b.Encrypt("sk-ant-secret")
	if err != nil {
		t.Fatal(err)
	}
	if enc == "sk-ant-secret" {
		t.Fatal("not encrypted")
	}
	enc2, _ := b.Encrypt("sk-ant-secret")
	if enc == enc2 {
		t.Fatal("nonce reuse: identical ciphertexts")
	}
	dec, err := b.Decrypt(enc)
	if err != nil || dec != "sk-ant-secret" {
		t.Fatalf("got %q, %v", dec, err)
	}
}

func TestWrongKeyFails(t *testing.T) {
	a, _ := NewBox("a")
	b, _ := NewBox("b")
	enc, _ := a.Encrypt("x")
	if _, err := b.Decrypt(enc); err != ErrCorrupt {
		t.Fatalf("expected ErrCorrupt, got %v", err)
	}
	if _, err := a.Decrypt("not-base64!"); err != ErrCorrupt {
		t.Fatalf("expected ErrCorrupt, got %v", err)
	}
}

func TestHintAndEmptyKey(t *testing.T) {
	if Hint("sk-ant-1234abcd") != "…abcd" {
		t.Fatal("hint")
	}
	if _, err := NewBox(""); err != ErrNoKey {
		t.Fatal("empty key must fail")
	}
}
