package engine

import (
	"errors"
	"testing"
)

func TestNewMaze_FindsStartFinishAndGoals(t *testing.T) {
	m, err := NewMaze("tiny", [][]Cell{
		{Wall, Start, Wall},
		{Wall, Goal, Wall},
		{Wall, Finish, Wall},
	})
	if err != nil {
		t.Fatalf("NewMaze: unexpected error %v", err)
	}
	if got, want := m.Start(), (Pos{0, 1}); got != want {
		t.Errorf("Start() = %v, want %v", got, want)
	}
	if got, want := m.Finish(), (Pos{2, 1}); got != want {
		t.Errorf("Finish() = %v, want %v", got, want)
	}
	if got, want := m.Goals(), 1; got != want {
		t.Errorf("Goals() = %d, want %d", got, want)
	}
}

func TestNewMaze_RejectsInvalidGrids(t *testing.T) {
	tests := []struct {
		name string
		grid [][]Cell
		want error
	}{
		{"empty", [][]Cell{}, ErrEmpty},
		{"ragged rows", [][]Cell{{Start, Finish}, {Path}}, ErrNotRectangular},
		{"no start", [][]Cell{{Path, Finish}}, ErrStartCount},
		{"two starts", [][]Cell{{Start, Start, Finish}}, ErrStartCount},
		{"no finish", [][]Cell{{Start, Path}}, ErrFinishCount},
		{"two finishes", [][]Cell{{Start, Finish, Finish}}, ErrFinishCount},
		{"unknown cell", [][]Cell{{Start, Finish, Cell(9)}}, ErrUnknownCell},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewMaze("bad", tt.grid)
			if !errors.Is(err, tt.want) {
				t.Errorf("NewMaze(%v) error = %v, want %v", tt.grid, err, tt.want)
			}
		})
	}
}

func TestNewMaze_CopiesTheGrid(t *testing.T) {
	grid := [][]Cell{{Start, Path, Finish}}
	m, err := NewMaze("copy", grid)
	if err != nil {
		t.Fatal(err)
	}
	grid[0][1] = Wall
	if got := m.At(Pos{0, 1}); got != Path {
		t.Errorf("At(0,1) = %v after mutating the input, want Path", got)
	}
}
