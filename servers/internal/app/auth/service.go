// Package auth implements registration and login.
package auth

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"kirito/servers/internal/app/apperr"
	"kirito/servers/internal/domain/account"
	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
)

// Errors returned to the transport layer.
var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrRateLimited        = errors.New("too many attempts, try again later")
	ErrAlreadyExists      = errors.New("username or character name already taken")
)

// InvalidInputError wraps a validation failure that is safe to show to players.
type InvalidInputError struct{ Err error }

func (e InvalidInputError) Error() string { return e.Err.Error() }
func (e InvalidInputError) Unwrap() error { return e.Err }

// Deps are the ports the service needs.
type Deps struct {
	Registrar   Registrar
	Accounts    AccountFinder
	Characters  CharacterFinder
	Hasher      PasswordHasher
	Sessions    SessionStore
	IPLimiter   RateLimiter
	UserLimiter RateLimiter
	StartMap    world.MapDef
}

// Service implements the auth use cases.
type Service struct {
	d         Deps
	dummyOnce sync.Once
	dummyHash string
}

// NewService builds the service.
func NewService(d Deps) *Service { return &Service{d: d} }

// RegisterInput is a registration request.
type RegisterInput struct {
	Username, Password, CharacterName string
	Race                              int
	ClientIP                          string
}

// LoginInput is a login request.
type LoginInput struct {
	Username, Password string
	ClientIP           string
}

// Result is returned on successful authentication.
type Result struct {
	Token         string
	AccountID     uuid.UUID
	CharacterName string
}

// Register creates an account plus character and signs the player in.
func (s *Service) Register(ctx context.Context, in RegisterInput) (Result, error) {
	if err := s.allow(ctx, s.d.IPLimiter, "ip:"+in.ClientIP); err != nil {
		return Result{}, err
	}
	acc, ch, err := s.newAccount(in)
	if err != nil {
		return Result{}, err
	}
	if acc.PasswordHash, err = s.d.Hasher.Hash(ctx, in.Password); err != nil {
		return Result{}, fmt.Errorf("hash password: %w", err)
	}
	if err := s.d.Registrar.RegisterWithCharacter(ctx, acc, ch); err != nil {
		if errors.Is(err, apperr.ErrAlreadyExists) {
			return Result{}, ErrAlreadyExists
		}
		return Result{}, fmt.Errorf("register: %w", err)
	}
	return s.issue(ctx, acc.ID, ch.Name)
}

func (s *Service) newAccount(in RegisterInput) (account.Account, character.Character, error) {
	username, err := account.NewUsername(in.Username)
	if err != nil {
		return account.Account{}, character.Character{}, InvalidInputError{err}
	}
	if err := account.ValidatePassword(in.Password); err != nil {
		return account.Account{}, character.Character{}, InvalidInputError{err}
	}
	name, err := character.NewName(in.CharacterName)
	if err != nil {
		return account.Account{}, character.Character{}, InvalidInputError{err}
	}
	race, err := character.ParseRace(in.Race)
	if err != nil {
		return account.Account{}, character.Character{}, InvalidInputError{err}
	}
	acc := account.Account{ID: newID(), Username: username}
	ch := character.Character{
		ID: newID(), AccountID: acc.ID, Name: name, Race: race,
		MapID: s.d.StartMap.ID, Pos: s.d.StartMap.Spawn,
	}
	return acc, ch, nil
}

// Login verifies credentials. Unknown users and wrong passwords are
// indistinguishable, including in timing (a dummy hash is verified).
func (s *Service) Login(ctx context.Context, in LoginInput) (Result, error) {
	if err := s.allow(ctx, s.d.IPLimiter, "ip:"+in.ClientIP); err != nil {
		return Result{}, err
	}
	username, err := account.NewUsername(in.Username)
	if err != nil {
		s.burnHash(ctx, in.Password)
		return Result{}, ErrInvalidCredentials
	}
	if err := s.allow(ctx, s.d.UserLimiter, "user:"+string(username)); err != nil {
		return Result{}, err
	}
	acc, err := s.d.Accounts.FindByUsername(ctx, username)
	if errors.Is(err, apperr.ErrNotFound) {
		s.burnHash(ctx, in.Password)
		return Result{}, ErrInvalidCredentials
	}
	if err != nil {
		return Result{}, fmt.Errorf("find account: %w", err)
	}
	ok, err := s.d.Hasher.Verify(ctx, in.Password, acc.PasswordHash)
	if err != nil {
		return Result{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		return Result{}, ErrInvalidCredentials
	}
	ch, err := s.d.Characters.FindByAccount(ctx, acc.ID)
	if err != nil {
		return Result{}, fmt.Errorf("find character: %w", err)
	}
	return s.issue(ctx, acc.ID, ch.Name)
}

func (s *Service) issue(ctx context.Context, id uuid.UUID, name character.Name) (Result, error) {
	token, err := s.d.Sessions.Issue(ctx, id)
	if err != nil {
		return Result{}, fmt.Errorf("issue session: %w", err)
	}
	return Result{Token: token, AccountID: id, CharacterName: string(name)}, nil
}

func (s *Service) allow(ctx context.Context, l RateLimiter, key string) error {
	ok, err := l.Allow(ctx, key)
	if err != nil {
		return fmt.Errorf("rate limiter: %w", err)
	}
	if !ok {
		return ErrRateLimited
	}
	return nil
}

// burnHash spends the same time as a real verification.
func (s *Service) burnHash(ctx context.Context, password string) {
	s.dummyOnce.Do(func() {
		s.dummyHash, _ = s.d.Hasher.Hash(ctx, "dummy-password-for-timing")
	})
	_, _ = s.d.Hasher.Verify(ctx, password, s.dummyHash)
}

func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }
