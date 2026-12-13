package engine

import (
	"os"
	"testing"
)

func TestImportLegacy_MapsLitCellsBackToPlainOnes(t *testing.T) {
	// 5, 6, 7 are the legacy "lit" path, goal and finish.
	mazes, err := ImportLegacy([]byte(`[{"name":"lit","matrix":[[3,5,6,7]]}]`))
	if err != nil {
		t.Fatalf("ImportLegacy: %v", err)
	}
	m := mazes[0]
	for col, want := range []Cell{Start, Path, Goal, Finish} {
		if got := m.At(Pos{0, col}); got != want {
			t.Errorf("At(0,%d) = %v, want %v", col, got, want)
		}
	}
}

func TestImportLegacy_ReadsTheFirestoreStringMatrix(t *testing.T) {
	mazes, err := ImportLegacy([]byte(`[{"name":"fs","matrix":"[[3,0,4]]"}]`))
	if err != nil {
		t.Fatalf("ImportLegacy: %v", err)
	}
	if got := mazes[0].Cols(); got != 3 {
		t.Errorf("Cols() = %d, want 3", got)
	}
}

func TestImportLegacy_RejectsBadInput(t *testing.T) {
	tests := []struct{ name, in string }{
		{"not json", `nope`},
		{"invalid maze", `[{"name":"x","matrix":[[0,0]]}]`},
		{"bad matrix string", `[{"name":"x","matrix":"[[3,"}]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ImportLegacy([]byte(tt.in)); err == nil {
				t.Errorf("ImportLegacy(%s) = nil error, want one", tt.in)
			}
		})
	}
}

// The mazes Marco designed in the original app, solved for the record.
func TestLegacyMazes_SolveAsDesigned(t *testing.T) {
	data, err := os.ReadFile("testdata/legacy-mazelist.json")
	if err != nil {
		t.Fatal(err)
	}
	mazes, err := ImportLegacy(data)
	if err != nil {
		t.Fatalf("ImportLegacy: %v", err)
	}
	tests := []struct {
		name      string
		solutions int
		cells     int // cells on the path, start and finish included
	}{
		{"Maze 1", 1, 36},
		{"Maze 2", 1, 39},
		{"Maze 3", 0, 0}, // shipped broken: the editor never checked it
	}
	if len(mazes) != len(tests) {
		t.Fatalf("imported %d mazes, want %d", len(mazes), len(tests))
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := mazes[i]
			if m.Name() != tt.name {
				t.Fatalf("maze %d is %q, want %q", i, m.Name(), tt.name)
			}
			got := Solve(m, 4)
			if len(got) != tt.solutions {
				t.Fatalf("%d solutions, want %d", len(got), tt.solutions)
			}
			if tt.solutions > 0 && len(got[0]) != tt.cells {
				t.Errorf("solution covers %d cells, want %d", len(got[0]), tt.cells)
			}
		})
	}
}
