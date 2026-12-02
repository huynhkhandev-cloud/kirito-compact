// Package account models player accounts and their credential rules.
package account

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Password length limits (in characters).
const (
	MinPasswordLen = 8
	MaxPasswordLen = 128
)

// Validation errors.
var (
	ErrInvalidUsername = errors.New("username must be 3-16 characters: a-z, 0-9 or _")
	ErrInvalidPassword = errors.New("password must be 8-128 characters")
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,16}$`)

// Username is a validated, lower-cased login name.
type Username string

// NewUsername normalises (trim + lower-case) and validates a username.
func NewUsername(raw string) (Username, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if !usernamePattern.MatchString(s) {
		return "", ErrInvalidUsername
	}
	return Username(s), nil
}

// ValidatePassword enforces the password policy.
func ValidatePassword(pw string) error {
	if n := utf8.RuneCountInString(pw); n < MinPasswordLen || n > MaxPasswordLen {
		return ErrInvalidPassword
	}
	return nil
}

// Account is a registered player identity.
type Account struct {
	ID           uuid.UUID
	Username     Username
	PasswordHash string
}
