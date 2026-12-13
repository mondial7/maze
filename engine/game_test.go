package engine

import (
	"errors"
	"slices"
	"testing"
)

// mustMaze builds a maze from its text form: # wall, . path, o goal, S start, F finish.
func mustMaze(t *testing.T, rows ...string) *Maze {
	t.Helper()
	m, err := ParseRows("test", rows)
	if err != nil {
		t.Fatalf("mustMaze: %v", err)
	}
	return m
}

func mustMove(t *testing.T, g *Game, p Pos) {
	t.Helper()
	if err := g.Move(p); err != nil {
		t.Fatalf("Move(%v): %v", p, err)
	}
}

func TestNewGame_StartsAtStartWithOpenMoves(t *testing.T) {
	g := NewGame(mustMaze(t,
		"#S#",
		"...",
		"#F#",
	))
	if got, want := g.Pos(), (Pos{0, 1}); got != want {
		t.Errorf("Pos() = %v, want %v", got, want)
	}
	if got, want := g.Moves(), []Pos{{1, 1}}; !slices.Equal(got, want) {
		t.Errorf("Moves() = %v, want %v", got, want)
	}
	if got := g.Status(); got != Playing {
		t.Errorf("Status() = %v, want Playing", got)
	}
}

func TestMove_RejectsCellsThatAreNotOpenNeighbours(t *testing.T) {
	tests := []struct {
		name string
		to   Pos
	}{
		{"wall", Pos{0, 0}},
		{"not adjacent", Pos{2, 1}},
		{"diagonal", Pos{1, 0}},
		{"outside the grid", Pos{-1, 1}},
		{"standing still", Pos{0, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGame(mustMaze(t,
				"#S#",
				"...",
				"#F#",
			))
			if err := g.Move(tt.to); !errors.Is(err, ErrIllegalMove) {
				t.Errorf("Move(%v) error = %v, want ErrIllegalMove", tt.to, err)
			}
			if got, want := g.Pos(), (Pos{0, 1}); got != want {
				t.Errorf("Pos() = %v after illegal move, want %v", got, want)
			}
		})
	}
}

func TestMove_TheCellYouLeaveBecomesAWall(t *testing.T) {
	g := NewGame(mustMaze(t,
		"S..",
		"..F",
	))
	mustMove(t, g, Pos{0, 1})
	if slices.Contains(g.Moves(), Pos{0, 0}) {
		t.Errorf("Moves() = %v still offers the start you left", g.Moves())
	}
	if !g.Visited(Pos{0, 0}) {
		t.Errorf("Visited(start) = false after leaving it")
	}
}

func TestMove_CollectsGoals(t *testing.T) {
	g := NewGame(mustMaze(t,
		"So.",
		"..F",
	))
	if got := g.GoalsLeft(); got != 1 {
		t.Fatalf("GoalsLeft() = %d at start, want 1", got)
	}
	mustMove(t, g, Pos{0, 1})
	if got := g.GoalsLeft(); got != 0 {
		t.Errorf("GoalsLeft() = %d after stepping on the goal, want 0", got)
	}
}

func TestMove_FinishWithAllGoalsWins(t *testing.T) {
	g := NewGame(mustMaze(t, "SoF"))
	mustMove(t, g, Pos{0, 1})
	mustMove(t, g, Pos{0, 2})
	if got := g.Status(); got != Won {
		t.Errorf("Status() = %v, want Won", got)
	}
}

func TestMove_FinishBeforeAllGoalsLoses(t *testing.T) {
	g := NewGame(mustMaze(t,
		"SF",
		".o",
	))
	mustMove(t, g, Pos{0, 1})
	if got := g.Status(); got != LostFinishEarly {
		t.Errorf("Status() = %v, want LostFinishEarly", got)
	}
}

func TestMove_DeadEndLoses(t *testing.T) {
	g := NewGame(mustMaze(t,
		".S.",
		"#.F",
	))
	mustMove(t, g, Pos{0, 0})
	// (0,0) leads only to (1,0), a wall, and back to the start, which is now a wall.
	if got := g.Status(); got != LostTrapped {
		t.Errorf("Status() = %v, want LostTrapped", got)
	}
}

func TestMove_NextToTheFinishIsNotADeadEnd(t *testing.T) {
	g := NewGame(mustMaze(t,
		"S.#",
		"#F#",
	))
	mustMove(t, g, Pos{0, 1})
	if got := g.Status(); got != Playing {
		t.Errorf("Status() = %v next to the finish, want Playing", got)
	}
}

func TestMove_RefusedOnceTheGameIsOver(t *testing.T) {
	g := NewGame(mustMaze(t, "SF."))
	mustMove(t, g, Pos{0, 1})
	if err := g.Move(Pos{0, 2}); !errors.Is(err, ErrGameOver) {
		t.Errorf("Move after winning: error = %v, want ErrGameOver", err)
	}
}

func TestNewGame_StartWithNoWayOutIsLost(t *testing.T) {
	g := NewGame(mustMaze(t, "S#F"))
	if got := g.Status(); got != LostTrapped {
		t.Errorf("Status() = %v, want LostTrapped", got)
	}
}

func TestReplay_RebuildsAGameFromItsMoves(t *testing.T) {
	m := mustMaze(t, "S.oF")
	g, err := Replay(m, []Pos{{0, 1}, {0, 2}})
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if g.Pos() != (Pos{0, 2}) || g.GoalsLeft() != 0 || !g.Visited(Pos{0, 1}) {
		t.Errorf("Replay gave pos %v, goals left %d", g.Pos(), g.GoalsLeft())
	}
}

func TestReplay_StopsAtTheFirstIllegalMove(t *testing.T) {
	m := mustMaze(t, "S.oF")
	g, err := Replay(m, []Pos{{0, 1}, {0, 0}})
	if !errors.Is(err, ErrIllegalMove) {
		t.Errorf("error = %v, want ErrIllegalMove", err)
	}
	if g == nil || g.Pos() != (Pos{0, 1}) {
		t.Errorf("Replay should return the game as it stood before the bad move")
	}
}
