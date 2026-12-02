// Package world holds pure spatial rules: positions, directions, map bounds and movement.
package world

import (
	"errors"
	"fmt"
	"math"
)

// DirMax is the largest magnitude of a direction component.
const DirMax = 127

// DefaultSpeed is the walking speed in pixels per second.
const DefaultSpeed int32 = 240

// Vec2 is an immutable position in pixel units.
type Vec2 struct{ X, Y int32 }

// Add returns v translated by d.
func (v Vec2) Add(d Vec2) Vec2 { return Vec2{X: v.X + d.X, Y: v.Y + d.Y} }

// Dir is a movement intent; each component is in [-DirMax, DirMax].
type Dir struct{ X, Y int8 }

// NewDir clamps raw client input into a valid Dir.
func NewDir(x, y int32) Dir {
	return Dir{X: int8(clamp(x, -DirMax, DirMax)), Y: int8(clamp(y, -DirMax, DirMax))}
}

// IsZero reports whether the direction means "stand still".
func (d Dir) IsZero() bool { return d.X == 0 && d.Y == 0 }

// MapDef describes a map's static layout.
type MapDef struct {
	ID       uint16
	Name     string
	Width    int32
	Height   int32
	Spawn    Vec2
	Zones    int
	Capacity int
}

// Map validation limits.
const (
	MaxZones    = 50
	MaxCapacity = 100
)

// Validate checks that the definition is internally consistent.
func (m MapDef) Validate() error {
	var errs []error
	if m.ID == 0 {
		errs = append(errs, errors.New("id must be > 0"))
	}
	if m.Name == "" {
		errs = append(errs, errors.New("name is required"))
	}
	if m.Width <= 0 || m.Height <= 0 {
		errs = append(errs, errors.New("width and height must be > 0"))
	} else if !m.Contains(m.Spawn) {
		errs = append(errs, errors.New("spawn must be inside the map"))
	}
	if m.Zones < 1 || m.Zones > MaxZones {
		errs = append(errs, fmt.Errorf("zones must be in 1..%d", MaxZones))
	}
	if m.Capacity < 1 || m.Capacity > MaxCapacity {
		errs = append(errs, fmt.Errorf("capacity must be in 1..%d", MaxCapacity))
	}
	if len(errs) > 0 {
		return fmt.Errorf("map %d: %w", m.ID, errors.Join(errs...))
	}
	return nil
}

// Contains reports whether p lies inside the map (edges inclusive).
func (m MapDef) Contains(p Vec2) bool {
	return p.X >= 0 && p.Y >= 0 && p.X <= m.Width && p.Y <= m.Height
}

// Clamp returns the closest point to p inside the map.
func (m MapDef) Clamp(p Vec2) Vec2 {
	return Vec2{X: clamp(p.X, 0, m.Width), Y: clamp(p.Y, 0, m.Height)}
}

// Displacement is the movement for one step of dtMs milliseconds at speed px/s.
// Diagonals are normalised so moving at an angle is never faster. Results are
// rounded half away from zero; the GDScript client implements the same formula
// and both are checked against data/test_vectors/movement.json.
func Displacement(dir Dir, speed int32, dtMs int32) Vec2 {
	if dir.IsZero() || speed <= 0 || dtMs <= 0 {
		return Vec2{}
	}
	x, y := float64(dir.X), float64(dir.Y)
	length := math.Max(math.Sqrt(x*x+y*y), DirMax)
	scale := float64(speed) * float64(dtMs) / 1000.0 / length
	return Vec2{X: int32(math.Round(x * scale)), Y: int32(math.Round(y * scale))}
}

// Step moves pos by one step and keeps it inside m.
func Step(m MapDef, pos Vec2, dir Dir, speed int32, dtMs int32) Vec2 {
	return m.Clamp(pos.Add(Displacement(dir, speed, dtMs)))
}

func clamp(v, lo, hi int32) int32 {
	return max(lo, min(hi, v))
}
