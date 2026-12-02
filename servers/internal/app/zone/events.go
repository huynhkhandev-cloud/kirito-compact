package zone

import (
	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
)

// EntityID identifies an entity inside one zone. It is not a database id.
type EntityID uint32

// SessionID identifies one client connection.
type SessionID uint64

// Event is something a zone tells a session. Events are immutable values:
// slices inside them are shared between recipients and must not be modified.
type Event interface{ isEvent() }

// EntityView is the public description of an entity.
type EntityView struct {
	ID   EntityID
	Name string
	Race character.Race
	Pos  world.Vec2
}

// EntityState is a position update.
type EntityState struct {
	ID  EntityID
	Pos world.Vec2
}

// Snapshot is sent to a session when it joins a zone.
type Snapshot struct {
	MapID    uint16
	Zone     int
	SelfID   EntityID
	Width    int32
	Height   int32
	Entities []EntityView
	Tick     uint32
}

// Spawned announces a new entity.
type Spawned struct{ Entity EntityView }

// Despawned announces an entity leaving.
type Despawned struct{ ID EntityID }

// Delta carries the entities that moved since the last broadcast.
type Delta struct {
	Tick         uint32
	LastInputSeq uint32
	Entities     []EntityState
}

func (Snapshot) isEvent()  {}
func (Spawned) isEvent()   {}
func (Despawned) isEvent() {}
func (Delta) isEvent()     {}

// Outbox delivers events to a session. Send must never block: it returns
// false when the session cannot keep up, and the zone then drops the session.
type Outbox interface {
	Send(ev Event) bool
}
