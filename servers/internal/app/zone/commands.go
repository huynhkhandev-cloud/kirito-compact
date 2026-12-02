package zone

import (
	"slices"

	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
)

// command is applied inside the zone goroutine only.
type command interface{ apply(z *Zone) }

type joinResult struct {
	id  EntityID
	err error
}

type joinCmd struct {
	sid   SessionID
	char  character.Character
	out   Outbox
	reply chan<- joinResult
}

func (c joinCmd) apply(z *Zone) {
	if _, ok := z.entities[c.sid]; ok {
		c.reply <- joinResult{err: ErrBusy}
		return
	}
	if len(z.entities) >= z.def.Capacity {
		c.reply <- joinResult{err: ErrZoneFull}
		return
	}
	z.nextID++
	pos := c.char.Pos
	if c.char.MapID != z.def.ID || !z.def.Contains(pos) {
		pos = z.def.Spawn
	}
	e := entity{
		view:    EntityView{ID: z.nextID, Name: string(c.char.Name), Race: c.char.Race, Pos: pos},
		session: c.sid,
		outbox:  c.out,
	}
	others := z.views()
	z.entities[c.sid] = e
	z.order = append(z.order, c.sid)
	z.pop.Store(int32(len(z.entities)))
	c.reply <- joinResult{id: e.view.ID}

	if !c.out.Send(Snapshot{
		MapID: z.def.ID, Zone: z.index, SelfID: e.view.ID,
		Width: z.def.Width, Height: z.def.Height,
		Entities: append(others, e.view), Tick: z.tick,
	}) {
		z.remove(c.sid)
		return
	}
	z.broadcastExcept(c.sid, Spawned{Entity: e.view})
}

type leaveResult struct {
	pos world.Vec2
	err error
}

type leaveCmd struct {
	sid   SessionID
	reply chan<- leaveResult
}

func (c leaveCmd) apply(z *Zone) {
	e, ok := z.entities[c.sid]
	if !ok {
		c.reply <- leaveResult{err: ErrNotInZone}
		return
	}
	z.remove(c.sid)
	c.reply <- leaveResult{pos: e.view.Pos}
}

type moveCmd struct {
	sid SessionID
	seq uint32
	dir world.Dir
}

func (c moveCmd) apply(z *Zone) {
	e, ok := z.entities[c.sid]
	if !ok || c.seq <= e.lastSeq {
		return // unknown session or stale/duplicate input
	}
	e.dir = c.dir
	e.lastSeq = c.seq
	e.dirty = true // the next delta must acknowledge this input, even if it stops movement
	z.entities[c.sid] = e
}

// remove deletes a session and tells everyone else it left.
func (z *Zone) remove(sid SessionID) {
	e, ok := z.entities[sid]
	if !ok {
		return
	}
	delete(z.entities, sid)
	z.order = slices.DeleteFunc(z.order, func(s SessionID) bool { return s == sid })
	z.pop.Store(int32(len(z.entities)))
	z.broadcastExcept(sid, Despawned{ID: e.view.ID})
}
