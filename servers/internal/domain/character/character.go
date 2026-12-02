// Package character models playable characters.
package character

import (
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"kirito/servers/internal/domain/world"
)

// Race is a playable race (original setting).
type Race uint8

// Races.
const (
	RaceHuman   Race = 1
	RaceSage    Race = 2
	RaceWarrior Race = 3
)

// Validation errors.
var (
	ErrInvalidRace = errors.New("unknown race")
	ErrInvalidName = errors.New("character name must be 3-12 letters or digits")
)

var namePattern = regexp.MustCompile(`^[A-Za-z0-9]{3,12}$`)

// ParseRace validates a raw race value.
func ParseRace(v int) (Race, error) {
	if v < int(RaceHuman) || v > int(RaceWarrior) {
		return 0, ErrInvalidRace
	}
	return Race(v), nil
}

// Name is a validated character display name.
type Name string

// NewName trims and validates a character name.
func NewName(raw string) (Name, error) {
	s := strings.TrimSpace(raw)
	if !namePattern.MatchString(s) {
		return "", ErrInvalidName
	}
	return Name(s), nil
}

// Character is an immutable snapshot of a player's character.
type Character struct {
	ID        uuid.UUID
	AccountID uuid.UUID
	Name      Name
	Race      Race
	MapID     uint16
	Pos       world.Vec2
}

// WithLocation returns a copy placed at the given map and position.
func (c Character) WithLocation(mapID uint16, pos world.Vec2) Character {
	c.MapID = mapID
	c.Pos = pos
	return c
}
