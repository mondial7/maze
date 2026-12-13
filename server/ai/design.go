package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/mondial7/maze/engine"
)

// ErrBadRequest means a role was asked for something it cannot start on.
var ErrBadRequest = errors.New("bad request")

// maxDesignTurns bounds the designer's conversation with the model.
const maxDesignTurns = 12

const cellChars = "#.oSF"

// DesignRequest asks the designer to change a maze. Rows may be an unfinished sketch.
type DesignRequest struct {
	Rows        []string
	Instruction string
	Locked      []engine.Pos
	Min, Max    int // the solutions wanted
}

// DesignResult is the best maze the designer saw. Maze is nil when none was valid.
type DesignResult struct {
	Maze   *engine.Maze
	Report engine.Report
	Notes  string
	OK     bool // Maze is valid and its solutions are within [Min, Max]
}

// Designer is an agent that edits a maze through tools, with the engine as judge.
type Designer struct{ model Model }

func NewDesigner(m Model) *Designer { return &Designer{model: m} }

var designTools = []Tool{
	{
		Name:        "analyze",
		Description: "Solve the current maze with the engine and return its report (solutions, coverage, decoys, decisions, difficulty), or why it is not a valid maze.",
		Schema:      json.RawMessage(`{"type": "object", "properties": {}}`),
	},
	{
		Name:        "set_cells",
		Description: "Change cells of the current maze. Rows and columns count from 0. Locked cells are refused. Returns the maze after the change.",
		Schema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "cells": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "row": {"type": "integer"},
          "col": {"type": "integer"},
          "cell": {"type": "string", "enum": ["#", ".", "o", "S", "F"]}
        },
        "required": ["row", "col", "cell"]
      }
    }
  },
  "required": ["cells"]
}`),
	},
	{
		Name:        "done",
		Description: "Finish. Give short notes on what you changed and why.",
		Schema:      json.RawMessage(`{"type": "object", "properties": {"notes": {"type": "string"}}, "required": ["notes"]}`),
	},
}

// session is one design run: the working grid and the best maze seen so far.
type session struct {
	req      DesignRequest
	grid     [][]byte
	locked   map[engine.Pos]bool
	best     DesignResult
	bestDist int
}

// Design runs the tool loop for at most maxDesignTurns model calls.
func (d *Designer) Design(ctx context.Context, req DesignRequest) (DesignResult, error) {
	s, err := newSession(req)
	if err != nil {
		return DesignResult{}, err
	}
	locked := make([]string, len(req.Locked))
	for i, p := range req.Locked {
		locked[i] = fmt.Sprintf("%d,%d", p.Row, p.Col)
	}
	prompt := fmt.Sprintf("Maze (row 0 on top):\n%s\n\nLocked cells (row,col): %s\nWanted solutions: %d to %d\n\nInstruction: %s",
		s.text(), strings.Join(locked, " "), req.Min, req.Max, req.Instruction)
	msgs := []Message{{Role: User, Text: prompt}}
	notes := ""
	for range maxDesignTurns {
		resp, err := d.model.Complete(ctx, Request{System: designSystem, Messages: msgs, Tools: designTools, MaxTokens: 4096})
		if err != nil {
			return DesignResult{}, fmt.Errorf("design: %w", err)
		}
		msgs = append(msgs, Message{Role: Assistant, Text: resp.Text, ToolCalls: resp.ToolCalls})
		if len(resp.ToolCalls) == 0 {
			notes = resp.Text
			break
		}
		results := make([]ToolResult, 0, len(resp.ToolCalls))
		finished := false
		for _, c := range resp.ToolCalls {
			r := ToolResult{CallID: c.ID}
			switch c.Name {
			case "analyze":
				r.Content, r.IsError = s.analyze()
			case "set_cells":
				r.Content, r.IsError = s.setCells(c.Input)
			case "done":
				var in struct{ Notes string }
				_ = json.Unmarshal(c.Input, &in) // missing notes are fine
				notes, finished, r.Content = in.Notes, true, "ok"
			default:
				r.Content, r.IsError = "unknown tool "+c.Name, true
			}
			results = append(results, r)
		}
		msgs = append(msgs, Message{Role: User, ToolResults: results})
		if finished {
			break
		}
	}
	s.best.Notes = notes
	return s.best, nil
}

func newSession(req DesignRequest) (*session, error) {
	if len(req.Rows) == 0 || len(req.Rows[0]) == 0 {
		return nil, fmt.Errorf("no rows: %w", ErrBadRequest)
	}
	if len(req.Rows) > MaxSize || len(req.Rows[0]) > MaxSize {
		return nil, fmt.Errorf("above %dx%d: %w", MaxSize, MaxSize, ErrBadRequest)
	}
	if req.Min < 1 || req.Max > engine.MaxSolutions || req.Min > req.Max {
		return nil, fmt.Errorf("solutions %d to %d, want within 1 to %d: %w", req.Min, req.Max, engine.MaxSolutions, ErrBadRequest)
	}
	s := &session{req: req, locked: map[engine.Pos]bool{}, bestDist: math.MaxInt}
	for r, row := range req.Rows {
		if len(row) != len(req.Rows[0]) {
			return nil, fmt.Errorf("row %d: %w: %w", r, engine.ErrNotRectangular, ErrBadRequest)
		}
		if i := strings.IndexFunc(row, func(c rune) bool { return !strings.ContainsRune(cellChars, c) }); i >= 0 {
			return nil, fmt.Errorf("cell %d,%d: %w: %w", r, i, engine.ErrUnknownCell, ErrBadRequest)
		}
		s.grid = append(s.grid, []byte(row))
	}
	for _, p := range req.Locked {
		s.locked[p] = true
	}
	s.consider()
	return s, nil
}

func (s *session) rows() []string {
	out := make([]string, len(s.grid))
	for i, r := range s.grid {
		out[i] = string(r)
	}
	return out
}

func (s *session) text() string { return strings.Join(s.rows(), "\n") }

func (s *session) analyze() (string, bool) {
	m, err := engine.ParseRows("", s.rows())
	if err != nil {
		return "not a valid maze: " + err.Error(), true
	}
	b, err := json.Marshal(engine.Analyze(m))
	if err != nil {
		return err.Error(), true
	}
	return string(b), false
}

func (s *session) setCells(input json.RawMessage) (string, bool) {
	var in struct {
		Cells []struct {
			Row, Col int
			Cell     string
		}
	}
	if err := json.Unmarshal(input, &in); err != nil {
		return "bad input: " + err.Error(), true
	}
	var refused []string
	applied := 0
	for _, c := range in.Cells {
		switch {
		case c.Row < 0 || c.Row >= len(s.grid) || c.Col < 0 || c.Col >= len(s.grid[0]):
			refused = append(refused, fmt.Sprintf("%d,%d outside the grid", c.Row, c.Col))
		case s.locked[engine.Pos{Row: c.Row, Col: c.Col}]:
			refused = append(refused, fmt.Sprintf("%d,%d locked", c.Row, c.Col))
		case len(c.Cell) != 1 || !strings.Contains(cellChars, c.Cell):
			refused = append(refused, fmt.Sprintf("%d,%d unknown cell %q", c.Row, c.Col, c.Cell))
		default:
			s.grid[c.Row][c.Col] = c.Cell[0]
			applied++
		}
	}
	s.consider()
	out := fmt.Sprintf("applied %d", applied)
	if len(refused) > 0 {
		out += "; refused: " + strings.Join(refused, "; ")
	}
	return out + "\nMaze now:\n" + s.text(), false
}

// consider keeps the current grid if it is valid and at least as close to the target as the best.
func (s *session) consider() {
	m, err := engine.ParseRows("", s.rows())
	if err != nil {
		return
	}
	r := engine.Analyze(m)
	dist := s.distance(r)
	if dist > s.bestDist {
		return
	}
	s.bestDist = dist
	s.best = DesignResult{Maze: m, Report: r, OK: dist == 0}
}

func (s *session) distance(r engine.Report) int {
	switch {
	case r.Solutions == 0:
		return math.MaxInt - 1
	case r.Solutions < s.req.Min:
		return s.req.Min - r.Solutions
	case r.Solutions > s.req.Max:
		return r.Solutions - s.req.Max
	}
	return 0
}
