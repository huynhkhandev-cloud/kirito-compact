// Command gameserver is the composition root: it wires adapters to use cases
// and runs one of the subcommands serve | migrate up|down | healthcheck.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"kirito/servers/internal/adapter/content"
	"kirito/servers/internal/adapter/crypto"
	"kirito/servers/internal/adapter/postgres"
	"kirito/servers/internal/adapter/redis"
	"kirito/servers/internal/adapter/ws"
	"kirito/servers/internal/app/auth"
	"kirito/servers/internal/app/play"
	"kirito/servers/internal/app/zone"
	"kirito/servers/internal/config"
	"kirito/servers/internal/domain/world"
)

const (
	shutdownTimeout = 10 * time.Second
	sessionTTL      = 24 * time.Hour
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	if cmd == "healthcheck" {
		return healthcheck(os.Getenv("HTTP_ADDR"))
	}
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	switch cmd {
	case "serve":
		return serve(ctx, cfg, log)
	case "migrate":
		direction := "up"
		if len(args) > 1 {
			direction = args[1]
		}
		return migrate(ctx, cfg, direction)
	default:
		return fmt.Errorf("unknown command %q (want serve | migrate up|down | healthcheck)", cmd)
	}
}

func migrate(ctx context.Context, cfg config.Config, direction string) error {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	return postgres.Migrate(ctx, pool, direction)
}

func serve(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	maps, err := content.LoadMaps(cfg.DataDir)
	if err != nil {
		return err
	}
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if cfg.MigrateOnStart {
		if err := postgres.Migrate(ctx, pool, "up"); err != nil {
			return err
		}
	}
	rdb, err := redis.NewClient(ctx, cfg.RedisAddr, cfg.RedisPassword)
	if err != nil {
		return err
	}
	defer func() { _ = rdb.Close() }()

	store := postgres.NewStore(pool)
	startMap := maps[0]
	authSvc := auth.NewService(auth.Deps{
		Registrar: store, Accounts: store, Characters: store,
		Hasher:      crypto.NewArgon2id(crypto.DefaultParams, cfg.HashConcurrency),
		Sessions:    redis.NewSessionStore(rdb, sessionTTL),
		IPLimiter:   redis.NewRateLimiter(rdb, "auth-ip", int64(cfg.AuthIPLimit), time.Minute),
		UserLimiter: redis.NewRateLimiter(rdb, "auth-user", int64(cfg.AuthUserLimit), time.Minute),
		StartMap:    startMap,
	})

	zoneCtx, stopZones := context.WithCancel(context.Background())
	registry := zone.NewRegistry(maps, zone.Config{
		TickHz: cfg.TickHz, BroadcastEvery: cfg.BroadcastEvery, InboxSize: cfg.ZoneInbox, Speed: world.DefaultSpeed,
	})
	registry.Start(zoneCtx)

	sessCtx, closeSessions := context.WithCancel(context.Background())
	gw := ws.NewGateway(sessCtx, authSvc, play.NewService(store, registry, startMap.ID), log, cfg.AllowedOrigins, cfg.SessionOutbox)
	srv := ws.NewServer(cfg.HTTPAddr, ws.NewMux(gw, log, map[string]ws.Checker{
		"postgres": pool.Ping,
		"redis":    func(ctx context.Context) error { return rdb.Ping(ctx).Err() },
	}))

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	log.Info("gameserver started", "addr", cfg.HTTPAddr, "maps", len(maps))

	select {
	case err := <-errCh:
		closeSessions()
		stopZones()
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	// Order: stop accepting, close sessions (they save positions), then stop zones.
	_ = srv.Shutdown(shutdownCtx)
	closeSessions()
	gw.Wait()
	stopZones()
	registry.Wait()
	log.Info("stopped")
	return nil
}

// healthcheck lets the distroless image (no curl) report liveness to Docker.
func healthcheck(addr string) error {
	port := 7777
	if _, raw, err := net.SplitHostPort(addr); err == nil {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n < 65536 {
			port = n
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/healthz", port), http.NoBody) //nolint:gosec // loopback, numeric port
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // loopback, numeric port
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return errors.New("unhealthy: " + resp.Status)
	}
	return nil
}
