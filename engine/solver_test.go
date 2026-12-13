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

func TestSearch_StopsAtTheNodeBudget(t *testing.T) {
	m := mustMaze(t, "S.....o.....F")
	got := Search(m, SearchOptions{Limit: 4, MaxNodes: 5})
	if got.Complete {
		t.Errorf("Complete = true with a budget of 5 nodes on a 13-cell corridor, want false")
	}
	if got.Nodes > 5 {
		t.Errorf("Nodes = %d, want at most the budget of 5", got.Nodes)
	}
}

func TestSearch_GivesUpEarlyWhenTheFinishIsCutOff(t *testing.T) {
	// A wide open room explodes without pruning; the walled-in finish makes it hopeless from the first step.
	m := mustMaze(t,
		"S.......",
		"........",
		"........",
		"........",
		"........",
		"......##",
		"......#F",
	)
	got := Search(m, SearchOptions{Limit: 4, MaxNodes: 1000})
	if !got.Complete || len(got.Paths) != 0 {
		t.Errorf("Search = %d paths, complete %v, want 0 paths, complete", len(got.Paths), got.Complete)
	}
}

func TestSearch_PrunesBranchesThatStrandAGoal(t *testing.T) {
	m := mustMaze(t,
		"S.......",
		"........",
		"........",
		"........",
		"........",
		"........",
		"o......F",
	)
	got := Search(m, SearchOptions{Limit: 1, MaxNodes: 1_000_000})
	if !got.Complete && len(got.Paths) == 0 {
		t.Fatalf("Search found nothing within a million nodes")
	}
	for _, p := range got.Paths {
		replay(t, m, p)
	}
}
