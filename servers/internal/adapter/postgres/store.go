// Package postgres implements persistence ports on PostgreSQL via sqlc-generated queries.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"kirito/servers/internal/adapter/postgres/sqlcgen"
	"kirito/servers/internal/app/apperr"
	"kirito/servers/internal/domain/account"
	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
)

const uniqueViolation = "23505"

// NewPool creates a small connection pool and verifies connectivity.
func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	return pool, nil
}

// Store implements auth.Registrar, auth.AccountFinder, auth.CharacterFinder and play.CharacterRepo.
type Store struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

// NewStore wraps a pool.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool, q: sqlcgen.New(pool)} }

// RegisterWithCharacter inserts both rows in one transaction.
func (s *Store) RegisterWithCharacter(ctx context.Context, a account.Account, c character.Character) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.CreateAccount(ctx, sqlcgen.CreateAccountParams{
			ID: a.ID, Username: string(a.Username), PasswordHash: a.PasswordHash,
		}); err != nil {
			return mapErr(err)
		}
		return mapErr(q.CreateCharacter(ctx, sqlcgen.CreateCharacterParams{
			ID: c.ID, AccountID: c.AccountID, Name: string(c.Name), Race: int16(c.Race),
			MapID: int32(c.MapID), PosX: c.Pos.X, PosY: c.Pos.Y,
		}))
	})
}

// FindByUsername loads an account (case-insensitive).
func (s *Store) FindByUsername(ctx context.Context, u account.Username) (account.Account, error) {
	row, err := s.q.GetAccountByUsername(ctx, string(u))
	if err != nil {
		return account.Account{}, mapErr(err)
	}
	return account.Account{ID: row.ID, Username: account.Username(row.Username), PasswordHash: row.PasswordHash}, nil
}

// FindByAccount loads the account's character.
func (s *Store) FindByAccount(ctx context.Context, accountID uuid.UUID) (character.Character, error) {
	row, err := s.q.GetCharacterByAccount(ctx, accountID)
	if err != nil {
		return character.Character{}, mapErr(err)
	}
	return character.Character{
		ID: row.ID, AccountID: row.AccountID, Name: character.Name(row.Name), Race: character.Race(row.Race),
		MapID: uint16(row.MapID), Pos: world.Vec2{X: row.PosX, Y: row.PosY},
	}, nil
}

// SaveLocation persists where a character is.
func (s *Store) SaveLocation(ctx context.Context, characterID uuid.UUID, mapID uint16, pos world.Vec2) error {
	return mapErr(s.q.UpdateCharacterLocation(ctx, sqlcgen.UpdateCharacterLocationParams{
		ID: characterID, MapID: int32(mapID), PosX: pos.X, PosY: pos.Y,
	}))
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperr.ErrNotFound
	}
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
		return apperr.ErrAlreadyExists
	}
	return err
}
