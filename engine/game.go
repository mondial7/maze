package engine

import (
	"errors"
	"fmt"
	"slices"
)

// Status is where a game stands.
type Status uint8

const (
	Playing         Status = iota
	Won                    // reached the finish with every goal collected
	LostFinishEarly        // stepped on the finish with goals left
	LostTrapped            // no cell left to move to
)

func (s Status) String() string {
	return [...]string{"Playing", "Won", "LostFinishEarly", "LostTrapped"}[s]
}

var (
	ErrIllegalMove = errors.New("illegal move")
	ErrGameOver    = errors.New("game is over")
)

// Game is one play-through. Every cell you leave becomes a wall, so the path can never cross itself.
type Game struct {
	maze      *Maze
	pos       Pos
	visited   map[Pos]bool
	goalsLeft int
	status    Status
}

// NewGame puts the player on the maze's start.
func NewGame(m *Maze) *Game {
	g := &Game{maze: m, pos: m.Start(), visited: map[Pos]bool{}, goalsLeft: m.Goals()}
	if len(g.Moves()) == 0 {
		g.status = LostTrapped
	}
	return g
}

func (g *Game) Pos() Pos           { return g.pos }
func (g *Game) Status() Status     { return g.status }
func (g *Game) GoalsLeft() int     { return g.goalsLeft }
func (g *Game) Visited(p Pos) bool { return g.visited[p] }

// Moves returns the cells the player can step on next.
func (g *Game) Moves() []Pos {
	var out []Pos
	for _, q := range g.maze.Neighbours(g.pos) {
		if g.maze.At(q) != Wall && !g.visited[q] {
			out = append(out, q)
		}
	}
	return out
}

// Move steps the player onto p, which must be one of Moves().
func (g *Game) Move(p Pos) error {
	if g.status != Playing {
		return ErrGameOver
	}
	if !slices.Contains(g.Moves(), p) {
		return fmt.Errorf("to %v: %w", p, ErrIllegalMove)
	}
	g.visited[g.pos] = true
	g.pos = p
	switch g.maze.At(p) {
	case Finish:
		if g.goalsLeft == 0 {
			g.status = Won
		} else {
			g.status = LostFinishEarly
		}
		return nil
	case Goal:
		g.goalsLeft--
	}
	if len(g.Moves()) == 0 {
		g.status = LostTrapped
	}
	return nil
}

// Replay rebuilds a game from its moves, the start left out. On an illegal move it returns the
// game as it stood before that move, with the error.
func Replay(m *Maze, moves []Pos) (*Game, error) {
	g := NewGame(m)
	for i, p := range moves {
		if err := g.Move(p); err != nil {
			return g, fmt.Errorf("move %d: %w", i+1, err)
		}
	}
	return g, nil
}
