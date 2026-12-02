package auth

import (
	"context"

	"github.com/google/uuid"

	"kirito/servers/internal/domain/account"
	"kirito/servers/internal/domain/character"
)

// Registrar atomically stores a new account together with its character.
// It returns apperr.ErrAlreadyExists when the username or character name is taken.
type Registrar interface {
	RegisterWithCharacter(ctx context.Context, a account.Account, c character.Character) error
}

// AccountFinder looks up accounts. Returns apperr.ErrNotFound when missing.
type AccountFinder interface {
	FindByUsername(ctx context.Context, u account.Username) (account.Account, error)
}

// CharacterFinder looks up an account's character. Returns apperr.ErrNotFound when missing.
type CharacterFinder interface {
	FindByAccount(ctx context.Context, accountID uuid.UUID) (character.Character, error)
}

// PasswordHasher hashes and verifies passwords.
type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	Verify(ctx context.Context, password, encoded string) (bool, error)
}

// SessionStore issues opaque session tokens.
type SessionStore interface {
	Issue(ctx context.Context, accountID uuid.UUID) (string, error)
}

// RateLimiter answers whether another attempt for key is allowed now.
type RateLimiter interface {
	Allow(ctx context.Context, key string) (bool, error)
}
