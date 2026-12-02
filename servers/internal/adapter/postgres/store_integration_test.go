//go:build integration

package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"

	"kirito/servers/internal/app/apperr"
	"kirito/servers/internal/domain/account"
	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
)

func store(t *testing.T) *Store {
	t.Helper()
	ctx := context.Background()
	pool, err := NewPool(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := Migrate(ctx, pool, "up"); err != nil {
		t.Fatal(err)
	}
	return NewStore(pool)
}

func fixture(name string) (account.Account, character.Character) {
	a := account.Account{ID: uuid.Must(uuid.NewV7()), Username: account.Username(name), PasswordHash: "h"}
	c := character.Character{ID: uuid.Must(uuid.NewV7()), AccountID: a.ID, Name: character.Name(name), Race: 1, MapID: 1, Pos: world.Vec2{X: 3, Y: 4}}
	return a, c
}

func unique() string { return "u" + uuid.NewString()[:8] }

func TestRegisterFindSave(t *testing.T) {
	s := store(t)
	ctx := context.Background()
	name := unique()
	a, c := fixture(name)
	if err := s.RegisterWithCharacter(ctx, a, c); err != nil {
		t.Fatal(err)
	}
	got, err := s.FindByUsername(ctx, account.Username(name))
	if err != nil || got.ID != a.ID {
		t.Fatalf("find account = %+v, %v", got, err)
	}
	if err := s.SaveLocation(ctx, c.ID, 1, world.Vec2{X: 9, Y: 8}); err != nil {
		t.Fatal(err)
	}
	ch, err := s.FindByAccount(ctx, a.ID)
	if err != nil || ch.Pos != (world.Vec2{X: 9, Y: 8}) || ch.Name != c.Name {
		t.Errorf("find character = %+v, %v", ch, err)
	}
}

func TestNotFound(t *testing.T) {
	s := store(t)
	if _, err := s.FindByUsername(context.Background(), "missing_user"); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("err = %v", err)
	}
	if _, err := s.FindByAccount(context.Background(), uuid.New()); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}

func TestUniqueAndRollback(t *testing.T) {
	s := store(t)
	ctx := context.Background()
	name := unique()
	a, c := fixture(name)
	if err := s.RegisterWithCharacter(ctx, a, c); err != nil {
		t.Fatal(err)
	}

	// Same character name, new username: the account insert must roll back.
	a2, c2 := fixture(unique())
	c2.Name = character.Name(name)
	if err := s.RegisterWithCharacter(ctx, a2, c2); !errors.Is(err, apperr.ErrAlreadyExists) {
		t.Fatalf("err = %v", err)
	}
	if _, err := s.FindByUsername(ctx, a2.Username); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("account not rolled back: %v", err)
	}
}
