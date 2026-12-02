package character

import (
	"errors"
	"testing"

	"kirito/servers/internal/domain/world"
)

func TestParseRace(t *testing.T) {
	for v := 1; v <= 3; v++ {
		if r, err := ParseRace(v); err != nil || int(r) != v {
			t.Errorf("ParseRace(%d) = %v, %v", v, r, err)
		}
	}
	for _, v := range []int{0, 4, -1} {
		if _, err := ParseRace(v); !errors.Is(err, ErrInvalidRace) {
			t.Errorf("ParseRace(%d) accepted", v)
		}
	}
}

func TestNewName(t *testing.T) {
	if n, err := NewName(" Asuna "); err != nil || n != "Asuna" {
		t.Errorf("NewName = %q, %v", n, err)
	}
	for _, s := range []string{"ab", "toolongname123", "with space", "dấu"} {
		if _, err := NewName(s); !errors.Is(err, ErrInvalidName) {
			t.Errorf("NewName(%q) accepted", s)
		}
	}
}

func TestWithLocationDoesNotMutate(t *testing.T) {
	orig := Character{Name: "Abc", MapID: 1, Pos: world.Vec2{X: 1, Y: 2}}
	moved := orig.WithLocation(2, world.Vec2{X: 9, Y: 9})
	if orig.MapID != 1 || orig.Pos != (world.Vec2{X: 1, Y: 2}) {
		t.Error("original mutated")
	}
	if moved.MapID != 2 || moved.Pos != (world.Vec2{X: 9, Y: 9}) || moved.Name != "Abc" {
		t.Errorf("moved = %+v", moved)
	}
}
