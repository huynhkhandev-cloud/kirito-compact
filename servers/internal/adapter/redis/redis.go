// Package redis implements session storage and rate limiting on Redis.
package redis

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

// ErrSessionNotFound is returned for unknown or expired tokens.
var ErrSessionNotFound = errors.New("session not found")

// NewClient creates a small-pool client and verifies connectivity.
func NewClient(ctx context.Context, addr, password string) (*goredis.Client, error) {
	c := goredis.NewClient(&goredis.Options{Addr: addr, Password: password, PoolSize: 8, MinIdleConns: 1})
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return c, nil
}

// SessionStore keeps sessions under session:<sha256(token)>; raw tokens are never stored.
type SessionStore struct {
	rdb goredis.Cmdable
	ttl time.Duration
}

// NewSessionStore creates a store whose sessions expire after ttl.
func NewSessionStore(rdb goredis.Cmdable, ttl time.Duration) *SessionStore {
	return &SessionStore{rdb: rdb, ttl: ttl}
}

// Issue creates a new random token for the account.
func (s *SessionStore) Issue(ctx context.Context, accountID uuid.UUID) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(buf)
	if err := s.rdb.Set(ctx, sessionKey(token), accountID.String(), s.ttl).Err(); err != nil {
		return "", fmt.Errorf("store session: %w", err)
	}
	return token, nil
}

// Resolve returns the account behind a token.
func (s *SessionStore) Resolve(ctx context.Context, token string) (uuid.UUID, error) {
	v, err := s.rdb.Get(ctx, sessionKey(token)).Result()
	if errors.Is(err, goredis.Nil) {
		return uuid.Nil, ErrSessionNotFound
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("get session: %w", err)
	}
	return uuid.Parse(v)
}

func sessionKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return "session:" + hex.EncodeToString(sum[:])
}

// RateLimiter is a fixed-window counter: at most limit hits per window per key.
type RateLimiter struct {
	rdb    goredis.Cmdable
	prefix string
	limit  int64
	window time.Duration
}

// NewRateLimiter creates a limiter; prefix namespaces its keys.
func NewRateLimiter(rdb goredis.Cmdable, prefix string, limit int64, window time.Duration) *RateLimiter {
	return &RateLimiter{rdb: rdb, prefix: prefix, limit: limit, window: window}
}

// Allow counts one hit and reports whether it is within the limit.
func (r *RateLimiter) Allow(ctx context.Context, key string) (bool, error) {
	k := "rl:" + r.prefix + ":" + key
	pipe := r.rdb.TxPipeline()
	incr := pipe.Incr(ctx, k)
	pipe.ExpireNX(ctx, k, r.window)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, fmt.Errorf("rate limit: %w", err)
	}
	return incr.Val() <= r.limit, nil
}
