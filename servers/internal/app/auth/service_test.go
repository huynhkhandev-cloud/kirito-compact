package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"kirito/servers/internal/app/apperr"
	"kirito/servers/internal/domain/account"
	"kirito/servers/internal/domain/character"
	"kirito/servers/internal/domain/world"
)

// ---- fakes ----

type memStore struct {
	accounts map[account.Username]account.Account
	chars    map[uuid.UUID]character.Character
	names    map[string]bool
	err      error
}

func newMemStore() *memStore {
	return &memStore{accounts: map[account.Username]account.Account{}, chars: map[uuid.UUID]character.Character{}, names: map[string]bool{}}
}

func (m *memStore) RegisterWithCharacter(_ context.Context, a account.Account, c character.Character) error {
	if m.err != nil {
		return m.err
	}
	if _, ok := m.accounts[a.Username]; ok || m.names[strings.ToLower(string(c.Name))] {
		return apperr.ErrAlreadyExists
	}
	m.accounts[a.Username] = a
	m.chars[a.ID] = c
	m.names[strings.ToLower(string(c.Name))] = true
	return nil
}

func (m *memStore) FindByUsername(_ context.Context, u account.Username) (account.Account, error) {
	if m.err != nil {
		return account.Account{}, m.err
	}
	a, ok := m.accounts[u]
	if !ok {
		return account.Account{}, apperr.ErrNotFound
	}
	return a, nil
}

func (m *memStore) FindByAccount(_ context.Context, id uuid.UUID) (character.Character, error) {
	c, ok := m.chars[id]
	if !ok {
		return character.Character{}, apperr.ErrNotFound
	}
	return c, nil
}

type plainHasher struct {
	err      error
	verifies int
}

func (h *plainHasher) Hash(_ context.Context, pw string) (string, error) { return "h:" + pw, h.err }
func (h *plainHasher) Verify(_ context.Context, pw, enc string) (bool, error) {
	h.verifies++
	return enc == "h:"+pw, h.err
}

type fakeSessions struct{ err error }

func (f fakeSessions) Issue(_ context.Context, id uuid.UUID) (string, error) {
	return "tok-" + id.String(), f.err
}

type fakeLimiter struct {
	deny map[string]bool
	err  error
}

func (f fakeLimiter) Allow(_ context.Context, key string) (bool, error) { return !f.deny[key], f.err }

var startMap = world.MapDef{ID: 1, Name: "Start", Width: 100, Height: 100, Spawn: world.Vec2{X: 5, Y: 6}, Zones: 1, Capacity: 5}

type fixture struct {
	svc    *Service
	store  *memStore
	hasher *plainHasher
	deps   Deps
}

func newFixture() *fixture {
	store, hasher := newMemStore(), &plainHasher{}
	d := Deps{
		Registrar: store, Accounts: store, Characters: store, Hasher: hasher,
		Sessions: fakeSessions{}, IPLimiter: fakeLimiter{}, UserLimiter: fakeLimiter{}, StartMap: startMap,
	}
	return &fixture{svc: NewService(d), store: store, hasher: hasher, deps: d}
}

func validRegister() RegisterInput {
	return RegisterInput{Username: "Kirito", Password: "password1", CharacterName: "Kirito", Race: 1, ClientIP: "1.2.3.4"}
}

// ---- tests ----

func TestRegisterSuccess(t *testing.T) {
	f := newFixture()
	res, err := f.svc.Register(context.Background(), validRegister())
	if err != nil {
		t.Fatal(err)
	}
	if res.CharacterName != "Kirito" || !strings.HasPrefix(res.Token, "tok-") {
		t.Errorf("result = %+v", res)
	}
	acc := f.store.accounts["kirito"]
	if acc.PasswordHash != "h:password1" {
		t.Errorf("password not hashed: %q", acc.PasswordHash)
	}
	ch := f.store.chars[acc.ID]
	if ch.MapID != startMap.ID || ch.Pos != startMap.Spawn || ch.AccountID != acc.ID {
		t.Errorf("character = %+v", ch)
	}
}

func TestRegisterInvalidInput(t *testing.T) {
	mut := []func(*RegisterInput){
		func(i *RegisterInput) { i.Username = "x" },
		func(i *RegisterInput) { i.Password = "short" },
		func(i *RegisterInput) { i.CharacterName = "no spaces" },
		func(i *RegisterInput) { i.Race = 9 },
	}
	for n, m := range mut {
		in := validRegister()
		m(&in)
		_, err := newFixture().svc.Register(context.Background(), in)
		var inv InvalidInputError
		if !errors.As(err, &inv) {
			t.Errorf("case %d: err = %v, want InvalidInputError", n, err)
		}
	}
}

func TestRegisterDuplicate(t *testing.T) {
	f := newFixture()
	_, _ = f.svc.Register(context.Background(), validRegister())
	if _, err := f.svc.Register(context.Background(), validRegister()); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("err = %v", err)
	}
}

func TestRegisterFailures(t *testing.T) {
	f := newFixture()
	f.svc.d.IPLimiter = fakeLimiter{deny: map[string]bool{"ip:1.2.3.4": true}}
	if _, err := f.svc.Register(context.Background(), validRegister()); !errors.Is(err, ErrRateLimited) {
		t.Errorf("rate limit err = %v", err)
	}

	f = newFixture()
	f.svc.d.IPLimiter = fakeLimiter{err: errors.New("redis down")}
	if _, err := f.svc.Register(context.Background(), validRegister()); err == nil || errors.Is(err, ErrRateLimited) {
		t.Errorf("limiter failure err = %v", err)
	}

	f = newFixture()
	f.hasher.err = errors.New("boom")
	if _, err := f.svc.Register(context.Background(), validRegister()); err == nil {
		t.Error("hasher failure not reported")
	}

	f = newFixture()
	f.store.err = errors.New("db down")
	if _, err := f.svc.Register(context.Background(), validRegister()); err == nil || errors.Is(err, ErrAlreadyExists) {
		t.Errorf("store failure err = %v", err)
	}

	f = newFixture()
	f.svc.d.Sessions = fakeSessions{err: errors.New("redis down")}
	if _, err := f.svc.Register(context.Background(), validRegister()); err == nil {
		t.Error("session failure not reported")
	}
}

func TestLogin(t *testing.T) {
	f := newFixture()
	_, _ = f.svc.Register(context.Background(), validRegister())

	res, err := f.svc.Login(context.Background(), LoginInput{Username: "KIRITO", Password: "password1", ClientIP: "1.1.1.1"})
	if err != nil || res.CharacterName != "Kirito" {
		t.Fatalf("login = %+v, %v", res, err)
	}

	cases := []LoginInput{
		{Username: "kirito", Password: "wrong-password"},
		{Username: "nobody", Password: "password1"},
		{Username: "!!", Password: "password1"},
	}
	for _, in := range cases {
		before := f.hasher.verifies
		if _, err := f.svc.Login(context.Background(), in); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("%+v: err = %v", in, err)
		}
		if f.hasher.verifies == before {
			t.Errorf("%+v: no hash verification (timing leak)", in)
		}
	}
}

func TestLoginFailures(t *testing.T) {
	f := newFixture()
	_, _ = f.svc.Register(context.Background(), validRegister())
	in := LoginInput{Username: "kirito", Password: "password1", ClientIP: "9.9.9.9"}

	f.svc.d.UserLimiter = fakeLimiter{deny: map[string]bool{"user:kirito": true}}
	if _, err := f.svc.Login(context.Background(), in); !errors.Is(err, ErrRateLimited) {
		t.Errorf("user limit err = %v", err)
	}
	f.svc.d.UserLimiter = fakeLimiter{}

	f.svc.d.IPLimiter = fakeLimiter{deny: map[string]bool{"ip:9.9.9.9": true}}
	if _, err := f.svc.Login(context.Background(), in); !errors.Is(err, ErrRateLimited) {
		t.Errorf("ip limit err = %v", err)
	}
	f.svc.d.IPLimiter = fakeLimiter{}

	f.hasher.err = errors.New("boom")
	if _, err := f.svc.Login(context.Background(), in); err == nil || errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("hasher err = %v", err)
	}
	f.hasher.err = nil

	delete(f.store.chars, f.store.accounts["kirito"].ID)
	if _, err := f.svc.Login(context.Background(), in); err == nil {
		t.Error("missing character not reported")
	}

	f.store.err = errors.New("db down")
	if _, err := f.svc.Login(context.Background(), in); err == nil || errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("store err = %v", err)
	}
}

func TestInvalidInputErrorUnwrap(t *testing.T) {
	err := InvalidInputError{account.ErrInvalidUsername}
	if !errors.Is(err, account.ErrInvalidUsername) || err.Error() == "" {
		t.Error("unwrap/error broken")
	}
}
