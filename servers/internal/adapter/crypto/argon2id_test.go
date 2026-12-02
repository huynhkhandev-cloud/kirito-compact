package crypto

import (
	"context"
	"errors"
	"strings"
	"testing"
)

var fast = Params{MemoryKiB: 64, Iterations: 1, Parallelism: 1, SaltLen: 16, KeyLen: 32}

func TestHashVerify(t *testing.T) {
	h := NewArgon2id(fast, 2)
	ctx := context.Background()
	enc, err := h.Hash(ctx, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(enc, "$argon2id$v=19$m=64,t=1,p=1$") {
		t.Errorf("unexpected encoding %q", enc)
	}
	if ok, err := h.Verify(ctx, "correct horse", enc); !ok || err != nil {
		t.Errorf("verify correct = %v, %v", ok, err)
	}
	if ok, _ := h.Verify(ctx, "wrong", enc); ok {
		t.Error("wrong password verified")
	}
	enc2, _ := h.Hash(ctx, "correct horse")
	if enc == enc2 {
		t.Error("salt not random")
	}
}

func TestMalformed(t *testing.T) {
	h := NewArgon2id(fast, 1)
	for _, s := range []string{"", "$bcrypt$x", "$argon2id$v=1$m=1,t=1,p=1$c2FsdA$a2V5", "$argon2id$v=19$m=x$c2FsdA$a2V5",
		"$argon2id$v=19$m=64,t=1,p=1$!!$a2V5", "$argon2id$v=19$m=64,t=0,p=1$c2FsdA$a2V5"} {
		if _, err := h.Verify(context.Background(), "pw", s); !errors.Is(err, ErrMalformedHash) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
}

func TestContextCancelledWhileWaiting(t *testing.T) {
	h := NewArgon2id(fast, 1)
	h.sem <- struct{}{} // occupy the only slot
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := h.Hash(ctx, "pw"); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
	enc := "$argon2id$v=19$m=64,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2U"
	if _, err := h.Verify(ctx, "pw", enc); !errors.Is(err, context.Canceled) {
		t.Errorf("verify err = %v", err)
	}
}
