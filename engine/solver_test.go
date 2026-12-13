package engine

import "testing"

// replay checks that a solution wins under the real game rules.
func replay(t *testing.T, m *Maze, path []Pos) {
	t.Helper()
	if len(path) == 0 || path[0] != m.Start() {
		t.Fatalf("solution %v does not begin at the start %v", path, m.Start())
	}
	g := NewGame(m)
	for _, p := range path[1:] {
		mustMove(t, g, p)
	}
	if g.Status() != Won {
		t.Fatalf("solution %v ends with %v, want Won", path, g.Status())
	}
}

func TestSolve_CountsSolutions(t *testing.T) {
	tests := []struct {
		name  string
		rows  []string
		limit int
		want  int
	}{
		{"straight corridor", []string{"S.oF"}, 4, 1},
		{"goal in a dead end cannot be solved", []string{
			"S.F",
			"#o#",
		}, 4, 0},
		{"two routes round a pillar", []string{
			"S..",
			".#.",
			"..F",
		}, 4, 2},
		{"the goal forces one of the two routes", []string{
			"S..",
			".#o",
			"..F",
		}, 4, 1},
		{"open room is capped at the limit", []string{
			"S...",
			"....",
			"....",
			"...F",
		}, 4, 4},
		{"limit of one stops at the first", []string{
			"S..",
			".#.",
			"..F",
		}, 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := mustMaze(t, tt.rows...)
			got := Solve(m, tt.limit)
			if len(got) != tt.want {
				t.Fatalf("Solve(limit %d) found %d solutions %v, want %d", tt.limit, len(got), got, tt.want)
			}
			for _, path := range got {
				replay(t, m, path)
			}
		})
	}
}
