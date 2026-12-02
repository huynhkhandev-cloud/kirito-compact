// Package play implements entering and leaving the game world.
package play

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"kirito/servers/internal/app/zone"
	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
)

// CharacterRepo loads and persists characters.
type CharacterRepo interface {
	FindByAccount(ctx context.Context, accountID uuid.UUID) (character.Character, error)
	SaveLocation(ctx context.Context, characterID uuid.UUID, mapID uint16, pos world.Vec2) error
}

// Presence is a character currently inside a zone.
type Presence struct {
	Session   zone.SessionID
	Entity    zone.EntityID
	Character character.Character
	Zone      *zone.Zone
}

// Service implements the play use cases.
type Service struct {
	repo     CharacterRepo
	zones    *zone.Registry
	startMap uint16
}

// NewService builds the service.
func NewService(repo CharacterRepo, zones *zone.Registry, startMap uint16) *Service {
	return &Service{repo: repo, zones: zones, startMap: startMap}
}

// EnterWorld places the account's character into a zone. mapID 0 means "last saved map".
func (s *Service) EnterWorld(ctx context.Context, sid zone.SessionID, accountID uuid.UUID, mapID uint16, out zone.Outbox) (Presence, error) {
	ch, err := s.repo.FindByAccount(ctx, accountID)
	if err != nil {
		return Presence{}, fmt.Errorf("load character: %w", err)
	}
	target := ch.MapID
	if mapID != 0 {
		target = mapID
	}
	if _, ok := s.zones.Map(target); !ok {
		target = s.startMap
	}
	z, err := s.zones.Pick(target)
	if err != nil {
		return Presence{}, err
	}
	id, err := z.Join(ctx, sid, ch, out)
	if err != nil {
		return Presence{}, err
	}
	return Presence{Session: sid, Entity: id, Character: ch, Zone: z}, nil
}

// Move forwards a movement intent to the zone.
func (s *Service) Move(p Presence, inputSeq uint32, dir world.Dir) error {
	return p.Zone.Move(p.Session, inputSeq, dir)
}

// LeaveWorld removes the character from its zone and saves its location.
// If the zone already dropped the session (slow consumer), nothing is saved.
func (s *Service) LeaveWorld(ctx context.Context, p Presence) error {
	pos, err := p.Zone.Leave(ctx, p.Session)
	if errors.Is(err, zone.ErrNotInZone) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("leave zone: %w", err)
	}
	if err := s.repo.SaveLocation(ctx, p.Character.ID, p.Zone.MapID(), pos); err != nil {
		return fmt.Errorf("save location: %w", err)
	}
	return nil
}
