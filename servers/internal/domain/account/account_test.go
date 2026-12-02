package account

import (
	"errors"
	"strings"
	"testing"
)

func TestNewUsername(t *testing.T) {
	cases := []struct {
		in, want string
		err      error
	}{
		{"  Kirito_01 ", "kirito_01", nil},
		{"abc", "abc", nil},
		{"ab", "", ErrInvalidUsername},
		{strings.Repeat("a", 17), "", ErrInvalidUsername},
		{"bad-name", "", ErrInvalidUsername},
		{"tên", "", ErrInvalidUsername},
	}
	for _, c := range cases {
		got, err := NewUsername(c.in)
		if !errors.Is(err, c.err) || string(got) != c.want {
			t.Errorf("NewUsername(%q) = %q, %v; want %q, %v", c.in, got, err, c.want, c.err)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("12345678"); err != nil {
		t.Errorf("valid password rejected: %v", err)
	}
	if err := ValidatePassword("ơơơơơơơơ"); err != nil {
		t.Errorf("unicode password counted by bytes: %v", err)
	}
	for _, pw := range []string{"", "1234567", strings.Repeat("x", MaxPasswordLen+1)} {
		if !errors.Is(ValidatePassword(pw), ErrInvalidPassword) {
			t.Errorf("password of len %d accepted", len(pw))
		}
	}
}
