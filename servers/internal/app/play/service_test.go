package play

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"kirito/servers/internal/app/apperr"
	"kirito/servers/internal/app/zone"
	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
)

type fakeRepo struct {
	chars   map[uuid.UUID]character.Character
	saved   map[uuid.UUID]world.Vec2
	saveErr error
}

func (f *fakeRepo) FindByAccount(_ context.Context, id uuid.UUID) (character.Character, error) {
	c, ok := f.chars[id]
	if !ok {
		return character.Character{}, apperr.ErrNotFound
	}
	return c, nil
}

func (f *fakeRepo) SaveLocation(_ context.Context, id uuid.UUID, _ uint16, pos world.Vec2) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved[id] = pos
	return nil
}

type sink struct{ full bool }

func (s *sink) Send(zone.Event) bool { return !s.full }

var m1 = world.MapDef{ID: 1, Name: "A", Width: 500, Height: 500, Spawn: world.Vec2{X: 50, Y: 50}, Zones: 1, Capacity: 1}

func setup(t *testing.T) (*Service, *fakeRepo, uuid.UUID) {
	t.Helper()
	reg := zone.NewRegistry([]world.MapDef{m1}, zone.Config{TickHz: 20, BroadcastEvery: 2, InboxSize: 8, Speed: 240})
	ctx, cancel := context.WithCancel(context.Background())
	reg.Start(ctx)
	t.Cleanup(func() { cancel(); reg.Wait() })
	acc := uuid.New()
	repo := &fakeRepo{
		chars: map[uuid.UUID]character.Character{acc: {ID: uuid.New(), AccountID: acc, Name: "Alpha", Race: 1, MapID: 7, Pos: world.Vec2{X: 1, Y: 1}}},
		saved: map[uuid.UUID]world.Vec2{},
	}
	return NewService(repo, reg, 1), repo, acc
}

func TestEnterMoveLeave(t *testing.T) {
	svc, repo, acc := setup(t)
	ctx := context.Background()
	p, err := svc.EnterWorld(ctx, 1, acc, 0, &sink{}) // unknown saved map 7 -> start map
	if err != nil {
		t.Fatal(err)
	}
	if p.Zone.MapID() != 1 || p.Entity == 0 {
		t.Fatalf("presence = %+v", p)
	}
	if err := svc.Move(p, 1, world.Dir{X: 127}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(120 * time.Millisecond)
	if err := svc.LeaveWorld(ctx, p); err != nil {
		t.Fatal(err)
	}
	if pos := repo.saved[p.Character.ID]; pos.X <= m1.Spawn.X {
		t.Errorf("saved pos = %v, expected movement from spawn", pos)
	}
	// Leaving twice is a no-op (already removed).
	if err := svc.LeaveWorld(ctx, p); err != nil {
		t.Errorf("second leave err = %v", err)
	}
}

func TestEnterErrors(t *testing.T) {
	svc, repo, acc := setup(t)
	ctx := context.Background()
	if _, err := svc.EnterWorld(ctx, 1, uuid.New(), 0, &sink{}); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("unknown account err = %v", err)
	}
	if _, err := svc.EnterWorld(ctx, 1, acc, 1, &sink{}); err != nil {
		t.Fatal(err)
	}
	other := addChar(repo, "Beta")
	if _, err := svc.EnterWorld(ctx, 2, other, 1, &sink{}); !errors.Is(err, zone.ErrZoneFull) {
		t.Errorf("full err = %v", err)
	}
	// A failed join must not leave the account marked online.
	if _, err := svc.EnterWorld(ctx, 3, other, 1, &sink{}); !errors.Is(err, zone.ErrZoneFull) {
		t.Errorf("retry after full err = %v, want ErrZoneFull (not ErrAlreadyOnline)", err)
	}
}

// Regression: ISSUE-001 — the same account could enter the world from two sessions at once.
// Found by /qa on 2026-12-02
// Report: .gstack/qa-reports/qa-report-gameserver-2026-12-02.md
func TestEnterSameAccountTwiceRejected(t *testing.T) {
	svc, _, acc := setup(t)
	ctx := context.Background()
	p, err := svc.EnterWorld(ctx, 1, acc, 0, &sink{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.EnterWorld(ctx, 2, acc, 0, &sink{}); !errors.Is(err, ErrAlreadyOnline) {
		t.Fatalf("second enter err = %v, want ErrAlreadyOnline", err)
	}
	if err := svc.LeaveWorld(ctx, p); err != nil {
		t.Fatal(err)
	}
	// After leaving, the account can enter again.
	if _, err := svc.EnterWorld(ctx, 3, acc, 0, &sink{}); err != nil {
		t.Errorf("re-enter after leave err = %v", err)
	}
	if err := svc.LeaveWorld(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.EnterWorld(ctx, 4, acc, 0, &sink{}); !errors.Is(err, ErrAlreadyOnline) {
		t.Fatalf("stale leave released the current session: %v", err)
	}
}

type dropOnDelta struct{ position chan world.Vec2 }

func (out dropOnDelta) Send(ev zone.Event) bool {
	if delta, ok := ev.(zone.Delta); ok {
		out.position <- delta.Entities[0].Pos
		return false
	}
	return true
}

func TestLeaveSavesEvictedCharacter(t *testing.T) {
	svc, repo, acc := setup(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	out := dropOnDelta{position: make(chan world.Vec2, 1)}
	p, err := svc.EnterWorld(ctx, 1, acc, 0, out)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Move(p, 1, world.Dir{X: 127}); err != nil {
		t.Fatal(err)
	}
	select {
	case last := <-out.position:
		if err := svc.LeaveWorld(ctx, p); err != nil {
			t.Fatal(err)
		}
		if saved := repo.saved[p.Character.ID]; saved != last || saved.X <= m1.Spawn.X {
			t.Fatalf("saved %v, final position %v", saved, last)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestLeaveReleasesAccountEvenWhenSaveFails(t *testing.T) {
	svc, repo, acc := setup(t)
	ctx := context.Background()
	p, err := svc.EnterWorld(ctx, 1, acc, 0, &sink{})
	if err != nil {
		t.Fatal(err)
	}
	repo.saveErr = errors.New("db down")
	_ = svc.LeaveWorld(ctx, p)
	repo.saveErr = nil
	if _, err := svc.EnterWorld(ctx, 2, acc, 0, &sink{}); err != nil {
		t.Errorf("account stuck online after failed save: %v", err)
	}
}

func addChar(repo *fakeRepo, name string) uuid.UUID {
	id := uuid.New()
	repo.chars[id] = character.Character{ID: uuid.New(), AccountID: id, Name: character.Name(name), Race: 1, MapID: 1}
	return id
}

func TestLeaveSaveFailure(t *testing.T) {
	svc, repo, acc := setup(t)
	ctx := context.Background()
	p, err := svc.EnterWorld(ctx, 1, acc, 1, &sink{})
	if err != nil {
		t.Fatal(err)
	}
	repo.saveErr = errors.New("db down")
	if err := svc.LeaveWorld(ctx, p); err == nil {
		t.Error("save failure not reported")
	}
}
