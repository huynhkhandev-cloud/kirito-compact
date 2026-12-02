package zone

import (
	"context"
	"errors"
	"sync"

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

// Pick returns the first zone of a map that still has room. Filling zones in
// order keeps players together, which matters more than spreading load.
func (r *Registry) Pick(mapID uint16) (*Zone, error) {
	zs, ok := r.zones[mapID]
	if !ok {
		return nil, ErrUnknownMap
	}
	for _, z := range zs {
		if z.HasRoom() {
			return z, nil
		}
	}
	return nil, ErrZoneFull
}
