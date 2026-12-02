package config

import (
	"log/slog"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"DATABASE_URL": "postgres://x", "REDIS_ADDR": "redis:6379"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":7777" || c.TickHz != 20 || c.BroadcastEvery != 2 || c.HashConcurrency != 4 || c.AuthIPLimit != 10 || c.AuthUserLimit != 5 ||
		c.MigrateOnStart || c.LogLevel != slog.LevelInfo || len(c.AllowedOrigins) != 1 || c.DataDir != "/data" {
		t.Errorf("unexpected defaults: %+v", c)
	}
}

func TestOverrides(t *testing.T) {
	c, err := Load(env(map[string]string{
		"DATABASE_URL": "postgres://x", "REDIS_ADDR": "r:1", "TICK_HZ": "30",
		"WS_ALLOWED_ORIGINS": " a.com , ,b.com ", "MIGRATE_ON_START": "true", "LOG_LEVEL": "debug",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.TickHz != 30 || !c.MigrateOnStart || c.LogLevel != slog.LevelDebug || strings.Join(c.AllowedOrigins, "|") != "a.com|b.com" {
		t.Errorf("overrides not applied: %+v", c)
	}
}

func TestAllErrorsReported(t *testing.T) {
	_, err := Load(env(map[string]string{"TICK_HZ": "0", "MIGRATE_ON_START": "maybe", "LOG_LEVEL": "loud", "ZONE_INBOX": "x"}))
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{"DATABASE_URL", "REDIS_ADDR", "TICK_HZ", "MIGRATE_ON_START", "LOG_LEVEL", "ZONE_INBOX"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %s: %v", want, err)
		}
	}
}
