// Package content loads static game content from JSON files.
package content

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"kirito/servers/internal/domain/world"
)

type mapsFile struct {
	Maps []struct {
		ID       uint16               `json:"id"`
		Name     string               `json:"name"`
		Width    int32                `json:"width"`
		Height   int32                `json:"height"`
		Spawn    struct{ X, Y int32 } `json:"spawn"`
		Zones    int                  `json:"zones"`
		Capacity int                  `json:"capacity"`
	} `json:"maps"`
}

// LoadMaps reads and validates <dir>/maps.json.
func LoadMaps(dir string) ([]world.MapDef, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "maps.json")) //nolint:gosec // dir is operator config, not user input
	if err != nil {
		return nil, fmt.Errorf("read maps: %w", err)
	}
	var f mapsFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("parse maps.json: %w", err)
	}
	if len(f.Maps) == 0 {
		return nil, fmt.Errorf("maps.json: no maps defined")
	}
	seen := make(map[uint16]bool, len(f.Maps))
	defs := make([]world.MapDef, 0, len(f.Maps))
	for _, m := range f.Maps {
		d := world.MapDef{
			ID: m.ID, Name: m.Name, Width: m.Width, Height: m.Height,
			Spawn: world.Vec2{X: m.Spawn.X, Y: m.Spawn.Y}, Zones: m.Zones, Capacity: m.Capacity,
		}
		if err := d.Validate(); err != nil {
			return nil, err
		}
		if seen[d.ID] {
			return nil, fmt.Errorf("maps.json: duplicate map id %d", d.ID)
		}
		seen[d.ID] = true
		defs = append(defs, d)
	}
	return defs, nil
}
