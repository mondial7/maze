package engine

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestAnalyze_ReportsTheShapeOfAMaze(t *testing.T) {
	m := mustMaze(t,
		"S.o.F",
		".###.",
		"..#..",
	)
	// One solution along the top row; the side passages are decoys.
	got := Analyze(m)
	want := Report{
		OpenCells:  11,
		Solutions:  1,
		Complete:   true,
		PathCells:  5,
		DecoyCells: 6,
		Decisions:  1, // only the start offers a choice
	}
	if got.OpenCells != want.OpenCells || got.Solutions != want.Solutions || got.Complete != want.Complete ||
		got.PathCells != want.PathCells || got.DecoyCells != want.DecoyCells || got.Decisions != want.Decisions {
		t.Errorf("Analyze = %+v, want %+v", got, want)
	}
	if got.Coverage < 0.45 || got.Coverage > 0.46 {
		t.Errorf("Coverage = %.3f, want 5/11", got.Coverage)
	}
}

func TestAnalyze_UnsolvableMazeHasNoPath(t *testing.T) {
	got := Analyze(mustMaze(t, "S#F"))
	if got.Solutions != 0 || got.PathCells != 0 || got.Coverage != 0 || got.Difficulty != Unsolvable {
		t.Errorf("Analyze = %+v, want no solution and Unsolvable", got)
	}
}

func TestAnalyze_TooManySolutionsIsCappedAtFour(t *testing.T) {
	got := Analyze(mustMaze(t,
		"S...",
		"....",
		"....",
		"...F",
	))
	if got.Solutions != 4 || !got.TooMany() {
		t.Errorf("Solutions = %d, TooMany = %v, want 4 and true", got.Solutions, got.TooMany())
	}
}

func TestAnalyze_RatesDifficulty(t *testing.T) {
	data, err := os.ReadFile("testdata/legacy-mazelist.json")
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := ImportLegacy(data)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		m    *Maze
		want Difficulty
	}{
		{"straight corridor", mustMaze(t, "S..o..F"), Easy},
		{"Maze 1", legacy[0], Hard},
		{"Maze 2", legacy[1], Hard},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Analyze(tt.m).Difficulty; got != tt.want {
				t.Errorf("Difficulty = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDifficulty_MarshalsAsAWord(t *testing.T) {
	data, err := json.Marshal(Report{Difficulty: Hard})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"difficulty":"hard"`) {
		t.Errorf("Marshal = %s, want difficulty as \"hard\"", data)
	}
}

func TestReport_RoundTripsThroughJSON(t *testing.T) {
	in := Report{Solutions: 2, Difficulty: Hard}
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out Report
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if out.Difficulty != Hard || out.Solutions != 2 {
		t.Errorf("round trip = %+v, want %+v", out, in)
	}
	if err := json.Unmarshal([]byte(`{"difficulty":"impossible"}`), &out); err == nil {
		t.Errorf("unknown difficulty gave no error")
	}
}
