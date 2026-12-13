package bridge

import (
	"encoding/json"
	"strings"
	"testing"
)

const corridor = `{"v":1,"name":"Corridor","rows":["S.oF"]}`

func decode(t *testing.T, s string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(s), v); err != nil {
		t.Fatalf("response %s is not JSON: %v", s, err)
	}
}

func TestPlay_ReportsTheStateAfterTheMoves(t *testing.T) {
	var got PlayState
	decode(t, Play(corridor, `[[0,1],[0,2]]`), &got)
	want := PlayState{Pos: [2]int{0, 2}, Moves: [][2]int{{0, 3}}, GoalsLeft: 0, Status: "playing", Visited: [][2]int{{0, 0}, {0, 1}}}
	if got.Pos != want.Pos || got.GoalsLeft != want.GoalsLeft || got.Status != want.Status ||
		len(got.Moves) != 1 || got.Moves[0] != want.Moves[0] || len(got.Visited) != 2 {
		t.Errorf("Play = %+v, want %+v", got, want)
	}
}

func TestPlay_WinAndErrors(t *testing.T) {
	tests := []struct {
		name, maze, moves, status, err string
	}{
		{"win", corridor, `[[0,1],[0,2],[0,3]]`, "won", ""},
		{"illegal move keeps the state before it", corridor, `[[0,1],[0,3]]`, "playing", "illegal move"},
		{"bad maze", `{"v":1,"rows":["..."]}`, `[]`, "", "start"},
		{"bad moves", corridor, `nope`, "", "moves"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got PlayState
			decode(t, Play(tt.maze, tt.moves), &got)
			if got.Status != tt.status {
				t.Errorf("Status = %q, want %q", got.Status, tt.status)
			}
			if !strings.Contains(got.Error, tt.err) || (tt.err == "" && got.Error != "") {
				t.Errorf("Error = %q, want it to mention %q", got.Error, tt.err)
			}
		})
	}
}

func TestAnalyze_ReturnsTheReport(t *testing.T) {
	var got struct {
		Solutions  int    `json:"solutions"`
		Difficulty string `json:"difficulty"`
		Error      string `json:"error"`
	}
	decode(t, Analyze(corridor), &got)
	if got.Solutions != 1 || got.Difficulty != "easy" || got.Error != "" {
		t.Errorf("Analyze = %+v, want 1 solution, easy", got)
	}
}

func TestSolve_ReturnsPathsAsPairs(t *testing.T) {
	var got struct {
		Paths [][][2]int `json:"paths"`
	}
	decode(t, Solve(corridor, 4), &got)
	if len(got.Paths) != 1 || len(got.Paths[0]) != 4 || got.Paths[0][3] != [2]int{0, 3} {
		t.Errorf("Solve = %+v, want one 4-cell path ending at the finish", got)
	}
}

func TestGenerate_KeepsLockedCellsAndReports(t *testing.T) {
	params := `{"rows":9,"cols":9,"goals":2,"minSolutions":1,"maxSolutions":1,"length":0.8,"decoys":0.5,"seed":3}`
	var got struct {
		Maze struct {
			Rows []string `json:"rows"`
		} `json:"maze"`
		Report struct {
			Solutions int `json:"solutions"`
		} `json:"report"`
		Error string `json:"error"`
	}
	decode(t, Generate(params, `[{"row":3,"col":3,"cell":"#"}]`), &got)
	if got.Error != "" {
		t.Fatalf("Generate error: %s", got.Error)
	}
	if got.Report.Solutions != 1 || got.Maze.Rows[3][3] != '#' {
		t.Errorf("Generate = %d solutions, cell 3,3 = %q", got.Report.Solutions, got.Maze.Rows[3][3])
	}
}

func TestGenerate_ReportsBadInput(t *testing.T) {
	var got struct{ Error string }
	decode(t, Generate(`{"rows":2}`, `[]`), &got)
	if got.Error == "" {
		t.Errorf("Generate with a 2-row request gave no error")
	}
	decode(t, Generate(`{"rows":9,"cols":9,"minSolutions":1,"maxSolutions":1}`, `[{"row":1,"col":1,"cell":"?"}]`), &got)
	if got.Error == "" {
		t.Errorf("Generate with an unknown locked cell gave no error")
	}
}

func TestImportLegacy_ReturnsMazesInTheNewFormat(t *testing.T) {
	var got struct {
		Mazes []struct {
			V    int      `json:"v"`
			Rows []string `json:"rows"`
		} `json:"mazes"`
	}
	decode(t, ImportLegacy(`[{"name":"old","matrix":[[3,5,4]]}]`), &got)
	if len(got.Mazes) != 1 || got.Mazes[0].V != 1 || got.Mazes[0].Rows[0] != "S.F" {
		t.Errorf("ImportLegacy = %+v", got)
	}
}
