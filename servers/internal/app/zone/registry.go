package zone

import (
	"context"
	"errors"
	"sync"

	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
)

// ErrUnknownMap is returned for a map id that has no zones.
var ErrUnknownMap = errors.New("unknown map")

// Registry owns every zone of every map.
type Registry struct {
	maps  map[uint16]world.MapDef
	zones map[uint16][]*Zone
	wg    sync.WaitGroup
}

// NewRegistry creates def.Zones zones for each map.
func NewRegistry(defs []world.MapDef, cfg Config) *Registry {
	r := &Registry{maps: make(map[uint16]world.MapDef, len(defs)), zones: make(map[uint16][]*Zone, len(defs))}
	for _, d := range defs {
		r.maps[d.ID] = d
		for i := 1; i <= d.Zones; i++ {
			r.zones[d.ID] = append(r.zones[d.ID], New(d, i, cfg))
		}
	}
	return r
}

// Start runs every zone in its own goroutine until ctx is cancelled.
func (r *Registry) Start(ctx context.Context) {
	for _, zs := range r.zones {
		for _, z := range zs {
			r.wg.Go(func() { z.Run(ctx) })
		}
	}
}

// Wait blocks until all zones have stopped.
func (r *Registry) Wait() { r.wg.Wait() }

// Map returns a map definition.
func (r *Registry) Map(id uint16) (world.MapDef, bool) {
	d, ok := r.maps[id]
	return d, ok
}

// Join places the session in the first available zone. The actor has the
// final say on capacity because concurrent arrivals can observe the same slot.
func (r *Registry) Join(ctx context.Context, mapID uint16, sid SessionID, ch character.Character, out Outbox) (*Zone, EntityID, error) {
	zs, ok := r.zones[mapID]
	if !ok {
		return nil, 0, ErrUnknownMap
	}
	for _, z := range zs {
		if !z.HasRoom() {
			continue
		}
		id, err := z.Join(ctx, sid, ch, out)
		if errors.Is(err, ErrZoneFull) {
			continue
		}
		if err != nil {
			return nil, 0, err
		}
		return z, id, nil
	}
	return nil, 0, ErrZoneFull
}
