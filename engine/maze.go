// Package engine holds the rules of Maze: the maze format, play and solving.
// It has no I/O so it runs the same on the server and, compiled to WASM, in the apps.
package engine

import (
	"errors"
	"fmt"
)

// Cell is one square of a maze. The values match the legacy format so old mazes import as they are.
type Cell uint8

const (
	Path Cell = iota
	Wall
	Goal
	Start
	Finish
)

// Pos is a cell's row and column.
type Pos struct{ Row, Col int }

var (
	ErrEmpty          = errors.New("maze has no cells")
	ErrNotRectangular = errors.New("maze rows differ in length")
	ErrStartCount     = errors.New("maze needs exactly one start")
	ErrFinishCount    = errors.New("maze needs exactly one finish")
	ErrUnknownCell    = errors.New("maze has an unknown cell")
)

// Maze is a validated, immutable grid.
type Maze struct {
	name   string
	grid   [][]Cell
	start  Pos
	finish Pos
	goals  int
}

// NewMaze validates grid and returns a maze that owns a copy of it.
func NewMaze(name string, grid [][]Cell) (*Maze, error) {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return nil, ErrEmpty
	}
	m := &Maze{name: name, grid: make([][]Cell, len(grid))}
	starts, finishes := 0, 0
	for r, row := range grid {
		if len(row) != len(grid[0]) {
			return nil, fmt.Errorf("row %d: %w", r, ErrNotRectangular)
		}
		m.grid[r] = append([]Cell(nil), row...)
		for c, cell := range row {
			switch cell {
			case Path, Wall:
			case Goal:
				m.goals++
			case Start:
				starts++
				m.start = Pos{r, c}
			case Finish:
				finishes++
				m.finish = Pos{r, c}
			default:
				return nil, fmt.Errorf("cell %d,%d = %d: %w", r, c, cell, ErrUnknownCell)
			}
		}
	}
	if starts != 1 {
		return nil, fmt.Errorf("found %d: %w", starts, ErrStartCount)
	}
	if finishes != 1 {
		return nil, fmt.Errorf("found %d: %w", finishes, ErrFinishCount)
	}
	return m, nil
}

func (m *Maze) Name() string { return m.name }
func (m *Maze) Rows() int    { return len(m.grid) }
func (m *Maze) Cols() int    { return len(m.grid[0]) }
func (m *Maze) Start() Pos   { return m.start }
func (m *Maze) Finish() Pos  { return m.finish }
func (m *Maze) Goals() int   { return m.goals }

// At returns the cell at p; anything outside the grid reads as a wall.
func (m *Maze) At(p Pos) Cell {
	if p.Row < 0 || p.Row >= m.Rows() || p.Col < 0 || p.Col >= m.Cols() {
		return Wall
	}
	return m.grid[p.Row][p.Col]
}

// Neighbours returns the up to four orthogonal cells of p inside the grid. Diagonals are not moves.
func (m *Maze) Neighbours(p Pos) []Pos {
	out := make([]Pos, 0, 4)
	for _, d := range [4]Pos{{-1, 0}, {0, 1}, {1, 0}, {0, -1}} {
		q := Pos{p.Row + d.Row, p.Col + d.Col}
		if q.Row >= 0 && q.Row < m.Rows() && q.Col >= 0 && q.Col < m.Cols() {
			out = append(out, q)
		}
	}
	return out
}
