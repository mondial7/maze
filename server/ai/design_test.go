package ai

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/mondial7/maze/engine"
)

type cell struct {
	Row  int    `json:"row"`
	Col  int    `json:"col"`
	Cell string `json:"cell"`
}

func setCells(cells ...cell) Response { return call("set_cells", map[string]any{"cells": cells}) }

var (
	analyze = call("analyze", map[string]any{})
	done    = call("done", map[string]any{"notes": "opened a second route"})
)

func design(t *testing.T, script []Response, req DesignRequest) (DesignResult, *fakeModel) {
	t.Helper()
	m := &fakeModel{script: script}
	res, err := NewDesigner(m).Design(context.Background(), req)
	if err != nil {
		t.Fatalf("Design: %v", err)
	}
	return res, m
}

func rows(m *engine.Maze) []string {
	if m == nil {
		return nil
	}
	return m.Text()
}

func TestDesignReachesTarget(t *testing.T) {
	// A 2x2 ring has two solutions; the agent opens the bottom-left cell to get there.
	res, m := design(t, []Response{analyze, setCells(cell{1, 0, "."}), analyze, done}, DesignRequest{
		Rows: []string{"S.", "#F"}, Instruction: "two routes please", Min: 2, Max: 3,
	})
	if !res.OK || res.Report.Solutions != 2 || res.Notes != "opened a second route" {
		t.Errorf("result = ok %v, %d solutions, notes %q; want ok with 2 solutions", res.OK, res.Report.Solutions, res.Notes)
	}
	if got := rows(res.Maze); !slices.Equal(got, []string{"S.", ".F"}) {
		t.Errorf("maze = %v", got)
	}
	first := m.requests[0]
	if !strings.Contains(first.Messages[0].Text, "S.\n#F") || !strings.Contains(first.Messages[0].Text, "two routes please") {
		t.Errorf("prompt lacks the rows or the instruction: %q", first.Messages[0].Text)
	}
	if !strings.Contains(first.System, "analyze") {
		t.Errorf("system prompt does not name the engine as judge: %q", first.System)
	}
	if got := lastText(m.requests[1]); !strings.Contains(got, `"solutions":1`) {
		t.Errorf("analyze result = %q, want the engine report", got)
	}
}

func TestDesignRefusesLockedAndBadCells(t *testing.T) {
	res, m := design(t, []Response{setCells(cell{0, 1, "#"}, cell{1, 0, "x"}, cell{5, 5, "."}), done}, DesignRequest{
		Rows: []string{"S.F"}, Locked: []engine.Pos{{Row: 0, Col: 1}}, Min: 1, Max: 1,
	})
	if got := rows(res.Maze); !slices.Equal(got, []string{"S.F"}) {
		t.Errorf("maze = %v, want unchanged", got)
	}
	result := lastText(m.requests[1])
	for _, want := range []string{"0,1 locked", "1,0", "5,5"} {
		if !strings.Contains(result, want) {
			t.Errorf("set_cells result %q does not mention %q", result, want)
		}
	}
}

func TestDesignKeepsBestMaze(t *testing.T) {
	// The agent reaches two solutions, then breaks the maze by removing the start.
	res, _ := design(t, []Response{setCells(cell{1, 0, "."}), setCells(cell{0, 0, "."}), done}, DesignRequest{
		Rows: []string{"S.", "#F"}, Min: 2, Max: 2,
	})
	if !res.OK || !slices.Equal(rows(res.Maze), []string{"S.", ".F"}) {
		t.Errorf("result = ok %v, maze %v; want the valid two-solution maze", res.OK, rows(res.Maze))
	}
}

func TestDesignStopsAfterMaxTurns(t *testing.T) {
	script := make([]Response, 20)
	for i := range script {
		script[i] = analyze
	}
	res, m := design(t, script, DesignRequest{Rows: []string{"S.F"}, Min: 2, Max: 3})
	if len(m.requests) != maxDesignTurns {
		t.Errorf("model called %d times, want %d", len(m.requests), maxDesignTurns)
	}
	if res.OK || !slices.Equal(rows(res.Maze), []string{"S.F"}) {
		t.Errorf("result = ok %v, maze %v; want not ok with the starting maze", res.OK, rows(res.Maze))
	}
}

func TestDesignTextEndsLoop(t *testing.T) {
	res, m := design(t, []Response{{Text: "all good"}}, DesignRequest{Rows: []string{"S.F"}, Min: 1, Max: 1})
	if len(m.requests) != 1 || !res.OK || res.Notes != "all good" {
		t.Errorf("calls %d, result %+v; want one call, ok, notes from text", len(m.requests), res)
	}
}

func TestDesignNoValidMaze(t *testing.T) {
	res, m := design(t, []Response{analyze, done}, DesignRequest{Rows: []string{"..F"}, Min: 1, Max: 1})
	if res.OK || res.Maze != nil {
		t.Errorf("result = %+v, want no maze", res)
	}
	if got := lastText(m.requests[1]); !strings.Contains(got, "start") {
		t.Errorf("analyze of an invalid maze = %q, want the engine's error", got)
	}
}

func TestDesignRejectsBadRequest(t *testing.T) {
	tests := []struct {
		name string
		req  DesignRequest
	}{
		{"unknown cell", DesignRequest{Rows: []string{"S?F"}, Min: 1, Max: 1}},
		{"ragged", DesignRequest{Rows: []string{"S.F", "#"}, Min: 1, Max: 1}},
		{"empty", DesignRequest{Min: 1, Max: 1}},
		{"bad target", DesignRequest{Rows: []string{"S.F"}, Min: 2, Max: 1}},
		{"too big", DesignRequest{Rows: []string{strings.Repeat(".", 42)}, Min: 1, Max: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &fakeModel{}
			_, err := NewDesigner(m).Design(context.Background(), tt.req)
			if !errors.Is(err, ErrBadRequest) {
				t.Errorf("err = %v, want ErrBadRequest", err)
			}
			if len(m.requests) != 0 {
				t.Errorf("model was called for a bad request")
			}
		})
	}
}

func TestDesignReplaysOpaqueAssistantContent(t *testing.T) {
	first := analyze
	first.Opaque = json.RawMessage(`{"provider":"blocks"}`)
	_, m := design(t, []Response{first, done}, DesignRequest{Rows: []string{"S.F"}, Min: 1, Max: 1})
	replayed := m.requests[1].Messages[1]
	if replayed.Role != Assistant || string(replayed.Opaque) != `{"provider":"blocks"}` {
		t.Errorf("assistant message = %+v, want the response's opaque content", replayed)
	}
}
