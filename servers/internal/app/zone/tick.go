package zone

import "kirito/servers/internal/domain/world"

// step advances the simulation by one tick and broadcasts on broadcast ticks.
func (z *Zone) step() {
	z.tick++
	for _, sid := range z.order {
		e := z.entities[sid]
		if e.dir.IsZero() {
			continue
		}
		next := world.Step(z.def, e.view.Pos, e.dir, z.cfg.Speed, z.dtMs)
		if next != e.view.Pos {
			e.view.Pos = next
			e.dirty = true
			z.entities[sid] = e
		}
	}
	if z.tick%uint32(z.cfg.BroadcastEvery) == 0 {
		z.broadcastDelta()
	}
}

// broadcastDelta sends moved entities to everyone. The entity slice is shared.
func (z *Zone) broadcastDelta() {
	var moved []EntityState
	for _, sid := range z.order {
		e := z.entities[sid]
		if e.dirty {
			moved = append(moved, EntityState{ID: e.view.ID, Pos: e.view.Pos})
			e.dirty = false
			z.entities[sid] = e
		}
	}
	if len(moved) == 0 {
		return
	}
	var slow []SessionID
	for _, sid := range z.order {
		e := z.entities[sid]
		if !e.outbox.Send(Delta{Tick: z.tick, LastInputSeq: e.lastSeq, Entities: moved}) {
			slow = append(slow, sid)
		}
	}
	for _, sid := range slow {
		z.remove(sid)
	}
}

// broadcastExcept sends ev to every session but one; slow sessions are dropped.
func (z *Zone) broadcastExcept(skip SessionID, ev Event) {
	var slow []SessionID
	for _, sid := range z.order {
		if sid == skip {
			continue
		}
		if !z.entities[sid].outbox.Send(ev) {
			slow = append(slow, sid)
		}
	}
	for _, sid := range slow {
		z.remove(sid)
	}
}

func (z *Zone) views() []EntityView {
	out := make([]EntityView, 0, len(z.order)+1)
	for _, sid := range z.order {
		out = append(out, z.entities[sid].view)
	}
	return out
}
