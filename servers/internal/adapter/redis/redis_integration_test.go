//go:build integration

package redis

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

func client(t *testing.T) *SessionStore {
	t.Helper()
	c, err := NewClient(context.Background(), os.Getenv("TEST_REDIS_ADDR"), os.Getenv("TEST_REDIS_PASSWORD"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return NewSessionStore(c, time.Minute)
}

func TestSessionRoundTrip(t *testing.T) {
	s := client(t)
	ctx := context.Background()
	id := uuid.New()
	tok, err := s.Issue(ctx, id)
	if err != nil || len(tok) < 40 {
		t.Fatalf("issue = %q, %v", tok, err)
	}
	got, err := s.Resolve(ctx, tok)
	if err != nil || got != id {
		t.Errorf("resolve = %v, %v", got, err)
	}
	if exists, _ := s.rdb.Exists(ctx, "session:"+tok).Result(); exists != 0 {
		t.Error("raw token stored as key")
	}
	if _, err := s.Resolve(ctx, "nope"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("unknown token err = %v", err)
	}
}

func TestRateLimiter(t *testing.T) {
	s := client(t)
	l := NewRateLimiter(s.rdb, "test", 3, time.Minute)
	key := uuid.NewString()
	for i := 1; i <= 4; i++ {
		ok, err := l.Allow(context.Background(), key)
		if err != nil {
			t.Fatal(err)
		}
		if want := i <= 3; ok != want {
			t.Errorf("hit %d: allowed=%v want %v", i, ok, want)
		}
	}
	ttl, _ := s.rdb.TTL(context.Background(), "rl:test:"+key).Result()
	if ttl <= 0 || ttl > time.Minute {
		t.Errorf("ttl = %v", ttl)
	}
}
