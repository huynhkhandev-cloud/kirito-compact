// Package zone runs the real-time simulation of one map channel as an actor:
// a single goroutine owns all state and receives commands over a bounded channel.
package zone

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
)

// Errors returned by zone operations.
var (
	ErrZoneFull  = errors.New("zone is full")
	ErrBusy      = errors.New("zone is busy")
	ErrNotInZone = errors.New("session is not in this zone")
	ErrStopped   = errors.New("zone stopped")
)

// Config tunes a zone.
type Config struct {
	TickHz         int
	BroadcastEvery int
	InboxSize      int
	Speed          int32
}

type entity struct {
	view    EntityView
	session SessionID
	outbox  Outbox
	dir     world.Dir
	lastSeq uint32
	dirty   bool
}

// Zone is one channel of a map.
type Zone struct {
	def      world.MapDef
	index    int
	cfg      Config
	dtMs     int32
	inbox    chan command
	done     chan struct{}
	entities map[SessionID]entity
	evicted  map[SessionID]world.Vec2
	order    []SessionID // join order, for deterministic broadcasts
	nextID   EntityID
	tick     uint32
	pop      atomic.Int32
}

// New creates a zone; call Run to start it.
func New(def world.MapDef, index int, cfg Config) *Zone {
	return &Zone{
		def:      def,
		index:    index,
		cfg:      cfg,
		dtMs:     int32(1000 / cfg.TickHz),
		inbox:    make(chan command, cfg.InboxSize),
		done:     make(chan struct{}),
		entities: make(map[SessionID]entity, def.Capacity),
		evicted:  make(map[SessionID]world.Vec2),
	}
}

// MapID returns the map this zone belongs to.
func (z *Zone) MapID() uint16 { return z.def.ID }

// Index returns the channel number (1-based).
func (z *Zone) Index() int { return z.index }

// Population is safe to call from any goroutine.
func (z *Zone) Population() int { return int(z.pop.Load()) }

// HasRoom reports whether another player may join (advisory, racy by design).
func (z *Zone) HasRoom() bool { return z.Population() < z.def.Capacity }

// Run processes commands and ticks until ctx is cancelled.
func (z *Zone) Run(ctx context.Context) {
	defer close(z.done)
	ticker := time.NewTicker(time.Second / time.Duration(z.cfg.TickHz))
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case cmd := <-z.inbox:
			cmd.apply(z)
		case <-ticker.C:
			z.step()
		}
	}
}

// Join adds a character and returns its entity id. The joiner receives a Snapshot.
func (z *Zone) Join(ctx context.Context, sid SessionID, c character.Character, out Outbox) (EntityID, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	reply := make(chan joinResult)
	if err := z.submit(joinCmd{sid: sid, char: c, out: out, reply: reply, cancelled: ctx.Done()}); err != nil {
		return 0, err
	}
	select {
	case r := <-reply:
		return r.id, r.err
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-z.done:
		return 0, ErrStopped
	}
}

// Leave removes a session and returns its last position.
func (z *Zone) Leave(ctx context.Context, sid SessionID) (world.Vec2, error) {
	if err := ctx.Err(); err != nil {
		return world.Vec2{}, err
	}
	reply := make(chan leaveResult, 1)
	// A full movement queue must not discard a disconnect. Once admitted,
	// collect the result even if the caller's deadline expires in the meantime.
	select {
	case z.inbox <- leaveCmd{sid: sid, reply: reply}:
	case <-ctx.Done():
		return world.Vec2{}, ctx.Err()
	case <-z.done:
		return world.Vec2{}, ErrStopped
	}
	select {
	case r := <-reply:
		return r.pos, r.err
	case <-z.done:
		return world.Vec2{}, ErrStopped
	}
}

// Move records a movement intent. It never blocks.
func (z *Zone) Move(sid SessionID, inputSeq uint32, dir world.Dir) error {
	return z.submit(moveCmd{sid: sid, seq: inputSeq, dir: dir})
}

func (z *Zone) submit(cmd command) error {
	select {
	case <-z.done:
		return ErrStopped
	default:
	}
	select {
	case z.inbox <- cmd:
		return nil
	default:
		return ErrBusy
	}
}
