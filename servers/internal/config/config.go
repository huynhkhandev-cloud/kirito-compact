// Package config loads and validates process configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
)

// Config is the validated server configuration.
type Config struct {
	HTTPAddr        string
	DatabaseURL     string
	RedisAddr       string
	RedisPassword   string
	AllowedOrigins  []string
	DataDir         string
	TickHz          int
	BroadcastEvery  int
	ZoneInbox       int
	SessionOutbox   int
	HashConcurrency int
	AuthIPLimit     int
	AuthUserLimit   int
	MigrateOnStart  bool
	LogLevel        slog.Level
}

// Load reads configuration through getenv (os.Getenv in production) and
// returns every problem at once.
func Load(getenv func(string) string) (Config, error) {
	p := parser{getenv: getenv}
	c := Config{
		HTTPAddr:        p.str("HTTP_ADDR", ":7777"),
		DatabaseURL:     p.required("DATABASE_URL"),
		RedisAddr:       p.required("REDIS_ADDR"),
		RedisPassword:   p.str("REDIS_PASSWORD", ""),
		AllowedOrigins:  p.list("WS_ALLOWED_ORIGINS", "localhost:*"),
		DataDir:         p.str("DATA_DIR", "/data"),
		TickHz:          p.intRange("TICK_HZ", 20, 1, 60),
		BroadcastEvery:  p.intRange("BROADCAST_EVERY", 2, 1, 60),
		ZoneInbox:       p.intRange("ZONE_INBOX", 256, 1, 65536),
		SessionOutbox:   p.intRange("SESSION_OUTBOX", 64, 1, 65536),
		HashConcurrency: p.intRange("HASH_CONCURRENCY", 4, 1, 64),
		AuthIPLimit:     p.intRange("AUTH_IP_LIMIT_PER_MIN", 10, 1, 10000),
		AuthUserLimit:   p.intRange("AUTH_USER_LIMIT_PER_MIN", 5, 1, 10000),
		MigrateOnStart:  p.boolean("MIGRATE_ON_START", false),
		LogLevel:        p.level("LOG_LEVEL", slog.LevelInfo),
	}
	if len(p.errs) > 0 {
		return Config{}, fmt.Errorf("invalid configuration: %w", errors.Join(p.errs...))
	}
	return c, nil
}

type parser struct {
	getenv func(string) string
	errs   []error
}

func (p *parser) str(key, def string) string {
	if v := strings.TrimSpace(p.getenv(key)); v != "" {
		return v
	}
	return def
}

func (p *parser) required(key string) string {
	v := strings.TrimSpace(p.getenv(key))
	if v == "" {
		p.errs = append(p.errs, fmt.Errorf("%s is required", key))
	}
	return v
}

func (p *parser) list(key, def string) []string {
	var out []string
	for _, s := range strings.Split(p.str(key, def), ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (p *parser) intRange(key string, def, lo, hi int) int {
	raw := p.str(key, "")
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < lo || v > hi {
		p.errs = append(p.errs, fmt.Errorf("%s must be an integer in %d..%d, got %q", key, lo, hi, raw))
		return def
	}
	return v
}

func (p *parser) boolean(key string, def bool) bool {
	raw := p.str(key, "")
	if raw == "" {
		return def
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		p.errs = append(p.errs, fmt.Errorf("%s must be true or false, got %q", key, raw))
		return def
	}
	return v
}

func (p *parser) level(key string, def slog.Level) slog.Level {
	raw := p.str(key, "")
	if raw == "" {
		return def
	}
	var l slog.Level
	if err := l.UnmarshalText([]byte(raw)); err != nil {
		p.errs = append(p.errs, fmt.Errorf("%s must be debug, info, warn or error, got %q", key, raw))
		return def
	}
	return l
}
