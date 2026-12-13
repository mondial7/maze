package ai

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/mondial7/maze/engine"
	"github.com/mondial7/maze/server/style"
)

func TestCritique(t *testing.T) {
	m, _ := engine.ParseRows("Tiny", []string{"S.F", "#.#"})
	answer := map[string]any{
		"summary": "Too short.",
		"suggestions": []map[string]any{
			{"text": "Wall off the bottom cell", "cells": []map[string]int{{"row": 1, "col": 1}, {"row": 9, "col": 9}}},
		},
	}
	f := &fakeModel{script: []Response{call("critique", answer)}}
	got, err := NewCritic(f).Critique(context.Background(), m, engine.Analyze(m), style.Profile{Mazes: 7})
	if err != nil {
		t.Fatal(err)
	}
	if got.Summary != "Too short." || len(got.Suggestions) != 1 {
		t.Fatalf("Critique = %+v", got)
	}
	cells := got.Suggestions[0].Cells
	if len(cells) != 1 || cells[0] != (Cell{Row: 1, Col: 1}) {
		t.Errorf("cells = %+v, want only the in-grid cell 1,1", cells)
	}
	req := f.requests[0]
	prompt := req.Messages[0].Text
	for _, want := range []string{"S.F\n#.#", `"solutions":1`, `"mazes":7`} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt lacks %q: %q", want, prompt)
		}
	}
	if req.ForceTool != "critique" {
		t.Errorf("ForceTool = %q, want critique", req.ForceTool)
	}
}

func TestCritiqueFailures(t *testing.T) {
	m, _ := engine.ParseRows("Tiny", []string{"S.F"})
	boom := errors.New("boom")
	tests := []struct {
		name  string
		model *fakeModel
	}{
		{"model error", &fakeModel{err: boom}},
		{"no tool call twice", &fakeModel{script: []Response{{Text: "nice maze"}, {Text: "really nice"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewCritic(tt.model).Critique(context.Background(), m, engine.Analyze(m), style.Profile{}); err == nil {
				t.Error("err = nil, want an error")
			}
		})
	}
}

func TestCritiqueRetriesOnceWithoutToolCall(t *testing.T) {
	m, _ := engine.ParseRows("Tiny", []string{"S.F"})
	f := &fakeModel{script: []Response{{Text: "nice maze"}, call("critique", map[string]any{"summary": "ok", "suggestions": []any{}})}}
	got, err := NewCritic(f).Critique(context.Background(), m, engine.Analyze(m), style.Profile{})
	if err != nil || got.Summary != "ok" {
		t.Fatalf("Critique = %+v, %v; want ok after one retry", got, err)
	}
	if len(f.requests) != 2 || !strings.Contains(lastText(f.requests[1]), "critique") {
		t.Errorf("retry request = %+v, want a reminder to call critique", f.requests[len(f.requests)-1].Messages)
	}
}
