package style

import (
	"testing"

	"github.com/mondial7/maze/engine"
)

func mustMaze(t *testing.T, rows ...string) *engine.Maze {
	t.Helper()
	m, err := engine.ParseRows("t", rows)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestProfileEmpty(t *testing.T) {
	p := Compute(nil)
	if p.Mazes != 0 {
		t.Errorf("Mazes = %d, want 0", p.Mazes)
	}
}

func TestProfile(t *testing.T) {
	a := mustMaze(t, // 1x5, 1 goal, every cell on the path
		"So..F",
	)
	b := mustMaze(t, // 3x3, no goals, one decoy cell
		"S.F",
		"#.#",
		"###",
	)
	p := Compute([]*engine.Maze{a, b})

	if p.Mazes != 2 {
		t.Errorf("Mazes = %d, want 2", p.Mazes)
	}
	checks := []struct {
		name string
		got  Range
		want Range
	}{
		{"rows", p.Rows, Range{1, 3, 2}},
		{"cols", p.Cols, Range{3, 5, 4}},
		{"goals", p.Goals, Range{0, 1, 0.5}},
		{"coverage", p.Coverage, Range{0.75, 1, 0.875}},
		{"decoys", p.DecoyShare, Range{0, 0.25, 0.125}},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %+v, want %+v", c.name, c.got, c.want)
		}
	}
	if p.Difficulty["easy"] != 2 {
		t.Errorf("Difficulty = %v, want 2 easy", p.Difficulty)
	}
}
