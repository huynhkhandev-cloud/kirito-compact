// Package play implements entering and leaving the game world.
package play

import (
	"context"
	"errors"
	"fmt"
	"sync"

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

// ErrAlreadyOnline means the account's character is already inside the world on another session.
var ErrAlreadyOnline = errors.New("character is already in the world")

// Service implements the play use cases.
type Service struct {
	repo     CharacterRepo
	zones    *zone.Registry
	startMap uint16

	mu     sync.Mutex
	online map[uuid.UUID]zone.SessionID
}

// NewService builds the service.
func NewService(repo CharacterRepo, zones *zone.Registry, startMap uint16) *Service {
	return &Service{repo: repo, zones: zones, startMap: startMap, online: make(map[uuid.UUID]zone.SessionID)}
}

// claim marks the account online; it fails if another session already holds it.
func (s *Service) claim(accountID uuid.UUID, sid zone.SessionID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, taken := s.online[accountID]; taken {
		return ErrAlreadyOnline
	}
	s.online[accountID] = sid
	return nil
}

func (s *Service) release(accountID uuid.UUID, sid zone.SessionID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.online[accountID] == sid {
		delete(s.online, accountID)
	}
}

// EnterWorld places the account's character into a zone. mapID 0 means "last saved map".
func (s *Service) EnterWorld(ctx context.Context, sid zone.SessionID, accountID uuid.UUID, mapID uint16, out zone.Outbox) (Presence, error) {
	if err := s.claim(accountID, sid); err != nil {
		return Presence{}, err
	}
	p, err := s.enter(ctx, sid, accountID, mapID, out)
	if err != nil {
		s.release(accountID, sid)
	}
	return p, err
}

func (s *Service) enter(ctx context.Context, sid zone.SessionID, accountID uuid.UUID, mapID uint16, out zone.Outbox) (Presence, error) {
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
	z, id, err := s.zones.Join(ctx, target, sid, ch, out)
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
func (s *Service) LeaveWorld(ctx context.Context, p Presence) error {
	// Zone removal must finish even if the transport has already closed.
	// The caller's deadline still bounds the database write.
	pos, err := p.Zone.Leave(context.WithoutCancel(ctx), p.Session)
	if errors.Is(err, zone.ErrNotInZone) {
		// Another leave collected the position and owns the final save.
		return nil
	}
	defer s.release(p.Character.AccountID, p.Session)
	if err != nil {
		return fmt.Errorf("leave zone: %w", err)
	}
	if err := s.repo.SaveLocation(ctx, p.Character.ID, p.Zone.MapID(), pos); err != nil {
		return fmt.Errorf("save location: %w", err)
	}
	return nil
}
