package world

import (
	"encoding/json"
	"os"
	"testing"
)

var testMap = MapDef{ID: 1, Name: "T", Width: 1000, Height: 500, Spawn: Vec2{10, 10}, Zones: 1, Capacity: 10}

func TestNewDirClamps(t *testing.T) {
	cases := []struct {
		x, y int32
		want Dir
	}{
		{0, 0, Dir{0, 0}},
		{127, -127, Dir{127, -127}},
		{500, -500, Dir{127, -127}},
		{-1, 3, Dir{-1, 3}},
	}
	for _, c := range cases {
		if got := NewDir(c.x, c.y); got != c.want {
			t.Errorf("NewDir(%d,%d) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

func TestMapValidate(t *testing.T) {
	if err := testMap.Validate(); err != nil {
		t.Fatalf("valid map rejected: %v", err)
	}
	bad := []MapDef{
		{},
		{ID: 1, Name: "x", Width: 10, Height: 10, Spawn: Vec2{20, 0}, Zones: 1, Capacity: 1},
		{ID: 1, Name: "x", Width: 10, Height: 10, Zones: 0, Capacity: 1},
		{ID: 1, Name: "x", Width: 10, Height: 10, Zones: 1, Capacity: MaxCapacity + 1},
		{ID: 1, Name: "x", Width: -1, Height: 10, Zones: 1, Capacity: 1},
	}
	for i, m := range bad {
		if err := m.Validate(); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func TestClampAndContains(t *testing.T) {
	if got := testMap.Clamp(Vec2{-5, 900}); got != (Vec2{0, 500}) {
		t.Errorf("Clamp = %v", got)
	}
	if !testMap.Contains(Vec2{1000, 500}) || testMap.Contains(Vec2{1001, 0}) {
		t.Error("Contains edge handling wrong")
	}
}

func TestDisplacementZeroCases(t *testing.T) {
	for _, d := range []Vec2{
		Displacement(Dir{}, 240, 50),
		Displacement(Dir{127, 0}, 0, 50),
		Displacement(Dir{127, 0}, 240, 0),
	} {
		if d != (Vec2{}) {
			t.Errorf("expected zero displacement, got %v", d)
		}
	}
}

func TestDiagonalIsNotFaster(t *testing.T) {
	straight := Displacement(Dir{127, 0}, 240, 1000)
	diag := Displacement(Dir{127, 127}, 240, 1000)
	// Allow one pixel of rounding error.
	limit := (straight.X + 1) * (straight.X + 1)
	if diag.X*diag.X+diag.Y*diag.Y > limit {
		t.Errorf("diagonal %v faster than straight %v", diag, straight)
	}
}

func TestStepClampsToMap(t *testing.T) {
	got := Step(testMap, Vec2{995, 250}, Dir{127, 0}, 240, 50)
	if got != (Vec2{1000, 250}) {
		t.Errorf("Step = %v", got)
	}
}

// Shared vectors: the GDScript client asserts the same file.
func TestMovementVectors(t *testing.T) {
	raw, err := os.ReadFile("../../../../data/test_vectors/movement.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct {
		Dir   [2]int32 `json:"dir"`
		Speed int32    `json:"speed"`
		DtMs  int32    `json:"dt_ms"`
		Want  [2]int32 `json:"want"`
	}
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) == 0 {
		t.Fatal("no vectors")
	}
	for _, v := range vectors {
		got := Displacement(NewDir(v.Dir[0], v.Dir[1]), v.Speed, v.DtMs)
		if got != (Vec2{v.Want[0], v.Want[1]}) {
			t.Errorf("dir=%v speed=%d dt=%d: got %v want %v", v.Dir, v.Speed, v.DtMs, got, v.Want)
		}
	}
}
