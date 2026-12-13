package ai

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/mondial7/maze/engine"
	"github.com/mondial7/maze/server/style"
)

var goodParams = map[string]any{"name": "Small", "rows": 9, "cols": 9, "goals": 2, "minSolutions": 1, "maxSolutions": 1, "length": 0.8, "decoys": 0.5}

func badRows(p engine.Params) error {
	if p.Rows < 5 {
		return engine.ErrBadParams
	}
	return nil
}

func TestBrief(t *testing.T) {
	tiny := map[string]any{"rows": 2, "cols": 9, "goals": 2, "minSolutions": 1, "maxSolutions": 1}
	tests := []struct {
		name     string
		script   []Response
		wantRows int
		wantErr  bool
		calls    int
	}{
		{"valid first time", []Response{call("set_params", goodParams)}, 9, false, 1},
		{"retries once with the error", []Response{call("set_params", tiny), call("set_params", goodParams)}, 9, false, 2},
		{"gives up after the retry", []Response{call("set_params", tiny), call("set_params", tiny)}, 0, true, 2},
		{"no tool call", []Response{{Text: "sure!"}, {Text: "sure!"}}, 0, true, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &fakeModel{script: tt.script}
			b := NewBriefer(m, badRows)
			p, err := b.Brief(context.Background(), "a small one with two goals", style.Profile{})
			if (err != nil) != tt.wantErr {
				t.Fatalf("Brief err = %v, wantErr %v", err, tt.wantErr)
			}
			if p.Rows != tt.wantRows {
				t.Errorf("Rows = %d, want %d", p.Rows, tt.wantRows)
			}
			if len(m.requests) != tt.calls {
				t.Errorf("model called %d times, want %d", len(m.requests), tt.calls)
			}
			first := m.requests[0]
			if first.ForceTool != "set_params" || !strings.Contains(first.Messages[0].Text, "a small one with two goals") {
				t.Errorf("first request = %+v, want forced set_params and the brief", first)
			}
			if tt.calls == 2 && !strings.Contains(lastText(m.requests[1]), "invalid") {
				t.Errorf("retry does not explain the error: %+v", m.requests[1].Messages)
			}
		})
	}
}

func TestBriefCapsSize(t *testing.T) {
	huge := map[string]any{"rows": 99, "cols": 99, "goals": 2, "minSolutions": 1, "maxSolutions": 1}
	m := &fakeModel{script: []Response{call("set_params", huge), call("set_params", huge)}}
	_, err := NewBriefer(m, badRows).Brief(context.Background(), "huge", style.Profile{})
	if err == nil || !strings.Contains(err.Error(), "41") {
		t.Errorf("err = %v, want the 41 cap", err)
	}
}

func TestBriefModelError(t *testing.T) {
	boom := errors.New("boom")
	_, err := NewBriefer(&fakeModel{err: boom}, badRows).Brief(context.Background(), "x", style.Profile{})
	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want boom", err)
	}
}

func lastText(r Request) string {
	m := r.Messages[len(r.Messages)-1]
	s := m.Text
	for _, tr := range m.ToolResults {
		s += tr.Content
	}
	return s
}

func TestGenerateCheck(t *testing.T) {
	tests := []struct {
		name    string
		p       engine.Params
		wantErr error
	}{
		{"buildable", engine.Params{Rows: 9, Cols: 9, Goals: 1, MinSolutions: 1, MaxSolutions: 1, Length: 0.5, Decoys: 0.5}, nil},
		{"too small", engine.Params{Rows: 3, Cols: 9, MinSolutions: 1, MaxSolutions: 1}, engine.ErrBadParams},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := GenerateCheck(tt.p); !errors.Is(err, tt.wantErr) {
				t.Errorf("GenerateCheck = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestBriefReplaysOpaqueOnRetry(t *testing.T) {
	bad := call("set_params", map[string]any{"rows": 2})
	bad.Opaque = json.RawMessage(`"x"`)
	m := &fakeModel{script: []Response{bad, call("set_params", goodParams)}}
	if _, err := NewBriefer(m, badRows).Brief(context.Background(), "b", style.Profile{}); err != nil {
		t.Fatal(err)
	}
	if got := m.requests[1].Messages[1]; string(got.Opaque) != `"x"` {
		t.Errorf("retry assistant message = %+v, want opaque replayed", got)
	}
}
