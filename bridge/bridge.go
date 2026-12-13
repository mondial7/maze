// Package bridge exposes the engine to JavaScript as functions with JSON strings in and out.
// It holds no state: a game is its maze plus its list of moves, replayed on every call.
package bridge

import (
	"encoding/json"
	"fmt"

	"github.com/mondial7/maze/engine"
)

// PlayState is a game as the apps see it. Positions are [row, col] pairs.
type PlayState struct {
	Pos       [2]int   `json:"pos"`
	Moves     [][2]int `json:"moves"`
	GoalsLeft int      `json:"goalsLeft"`
	Status    string   `json:"status"`
	Visited   [][2]int `json:"visited"`
	Error     string   `json:"error,omitempty"`
}

var statusNames = map[engine.Status]string{
	engine.Playing:         "playing",
	engine.Won:             "won",
	engine.LostFinishEarly: "lostFinishEarly",
	engine.LostTrapped:     "lostTrapped",
}

// Play replays moves (start left out) on maze and returns the game's state.
func Play(maze, moves string) string {
	m, err := parseMaze(maze)
	if err != nil {
		return encode(PlayState{Error: err.Error()})
	}
	var pairs [][2]int
	if err := json.Unmarshal([]byte(moves), &pairs); err != nil {
		return encode(PlayState{Error: fmt.Sprintf("moves: %v", err)})
	}
	path := toPositions(pairs)
	g, err := engine.Replay(m, path)
	st := PlayState{
		Pos:       toPair(g.Pos()),
		Moves:     toPairs(g.Moves()),
		GoalsLeft: g.GoalsLeft(),
		Status:    statusNames[g.Status()],
		Visited:   toPairs(visited(g, m.Start(), path)),
	}
	if err != nil {
		st.Error = err.Error()
	}
	return encode(st)
}

// visited lists the cells left behind, in order: the start and every move but the current one.
func visited(g *engine.Game, start engine.Pos, path []engine.Pos) []engine.Pos {
	out := []engine.Pos{start}
	out = append(out, path...)
	var left []engine.Pos
	for _, p := range out {
		if g.Visited(p) {
			left = append(left, p)
		}
	}
	return left
}

// Analyze returns the engine's report for maze.
func Analyze(maze string) string {
	m, err := parseMaze(maze)
	if err != nil {
		return failure(err)
	}
	return encode(engine.Analyze(m))
}

// Solve returns up to limit solutions as lists of [row, col] pairs.
func Solve(maze string, limit int) string {
	m, err := parseMaze(maze)
	if err != nil {
		return failure(err)
	}
	paths := [][][2]int{}
	for _, p := range engine.Solve(m, limit) {
		paths = append(paths, toPairs(p))
	}
	return encode(map[string]any{"paths": paths})
}

// LockedCell is a cell the designer fixed before generating.
type LockedCell struct {
	Row  int    `json:"row"`
	Col  int    `json:"col"`
	Cell string `json:"cell"`
}

// Generate builds a maze from engine params and locked cells, and reports on it.
func Generate(params, locked string) string {
	var p engine.Params
	if err := json.Unmarshal([]byte(params), &p); err != nil {
		return failure(fmt.Errorf("params: %w", err))
	}
	var cells []LockedCell
	if err := json.Unmarshal([]byte(locked), &cells); err != nil {
		return failure(fmt.Errorf("locked: %w", err))
	}
	p.Locked = map[engine.Pos]engine.Cell{}
	for _, lc := range cells {
		r := []rune(lc.Cell)
		if len(r) != 1 {
			return failure(fmt.Errorf("locked cell %d,%d: %q is not one character", lc.Row, lc.Col, lc.Cell))
		}
		cell, err := engine.CellFromChar(r[0])
		if err != nil {
			return failure(fmt.Errorf("locked cell %d,%d: %w", lc.Row, lc.Col, err))
		}
		p.Locked[engine.Pos{Row: lc.Row, Col: lc.Col}] = cell
	}
	m, err := engine.Generate(p)
	if err != nil {
		return failure(err)
	}
	return encode(map[string]any{"maze": m, "report": engine.Analyze(m)})
}

// ImportLegacy converts the original app's maze list to the current format.
func ImportLegacy(data string) string {
	mazes, err := engine.ImportLegacy([]byte(data))
	if err != nil {
		return failure(err)
	}
	return encode(map[string]any{"mazes": mazes})
}

func parseMaze(s string) (*engine.Maze, error) {
	var m engine.Maze
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil, fmt.Errorf("maze: %w", err)
	}
	return &m, nil
}

func encode(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return failure(err)
	}
	return string(data)
}

func failure(err error) string {
	data, _ := json.Marshal(map[string]string{"error": err.Error()})
	return string(data)
}

func toPair(p engine.Pos) [2]int { return [2]int{p.Row, p.Col} }

func toPairs(ps []engine.Pos) [][2]int {
	out := make([][2]int, 0, len(ps))
	for _, p := range ps {
		out = append(out, toPair(p))
	}
	return out
}

func toPositions(pairs [][2]int) []engine.Pos {
	out := make([]engine.Pos, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, engine.Pos{Row: p[0], Col: p[1]})
	}
	return out
}
