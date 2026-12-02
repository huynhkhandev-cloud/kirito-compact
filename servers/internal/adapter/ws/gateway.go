// Package ws is the WebSocket transport: it accepts connections, decodes
// protobuf messages and drives the auth and play use cases.
package ws

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"

	"kirito/servers/internal/app/auth"
	"kirito/servers/internal/app/play"
	"kirito/servers/internal/app/zone"
	"kirito/servers/internal/domain/world"
)

// Authenticator is the subset of auth.Service the gateway uses.
type Authenticator interface {
	Register(ctx context.Context, in auth.RegisterInput) (auth.Result, error)
	Login(ctx context.Context, in auth.LoginInput) (auth.Result, error)
}

// World is the subset of play.Service the gateway uses.
type World interface {
	EnterWorld(ctx context.Context, sid zone.SessionID, accountID uuid.UUID, mapID uint16, out zone.Outbox) (play.Presence, error)
	Move(p play.Presence, inputSeq uint32, dir world.Dir) error
	LeaveWorld(ctx context.Context, p play.Presence) error
}

// Gateway accepts WebSocket connections on /ws.
type Gateway struct {
	auth         Authenticator
	play         World
	log          *slog.Logger
	origins      []string
	outboxSize   int
	authDeadline time.Duration
	nextID       atomic.Uint64
	ctx          context.Context
	wg           sync.WaitGroup
}

// NewGateway builds a gateway. ctx cancellation closes every session.
func NewGateway(ctx context.Context, a Authenticator, w World, log *slog.Logger, origins []string, outboxSize int) *Gateway {
	return &Gateway{
		auth: a, play: w, log: log, origins: origins, outboxSize: outboxSize,
		authDeadline: defaultAuthDeadline, ctx: ctx,
	}
}

// ServeHTTP upgrades the request and runs the session until it ends.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: g.origins})
	if err != nil {
		g.log.Debug("websocket accept failed", "err", err)
		return
	}
	conn.SetReadLimit(maxMessageSize)
	id := zone.SessionID(g.nextID.Add(1))
	s := &session{
		id: id, conn: conn, gw: g, ip: clientIP(r.RemoteAddr),
		out: make(chan outbound, g.outboxSize),
		log: g.log.With("session", id),
	}
	g.wg.Add(1)
	defer g.wg.Done()
	s.run(g.ctx)
}

// Wait blocks until every session has finished (after ctx is cancelled).
func (g *Gateway) Wait() { g.wg.Wait() }
