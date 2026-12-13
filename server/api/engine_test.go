package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/mondial7/maze/engine"
)

func TestPublish(t *testing.T) {
	h := New(testDeps(t))
	push(t, h,
		change{ID: "good", Name: "Good", Maze: json.RawMessage(oneWay), UpdatedAt: 1},
		change{ID: "blocked", Name: "Blocked", Maze: json.RawMessage(noRoute), UpdatedAt: 1},
		change{ID: "gone", Deleted: true, UpdatedAt: 1},
	)

	r := do(t, h, "POST", "/api/mazes/good/publish", nil, true)
	var rec record
	r.decode(t, &rec)
	if r.code != 200 || rec.Status != "published" || rec.UpdatedAt != 5000 {
		t.Errorf("publish good = %d %s", r.code, r.body)
	}
	if r := do(t, h, "GET", "/api/mazes/good", nil, false); r.code != 200 {
		t.Errorf("published maze not public: %d", r.code)
	}

	r = do(t, h, "POST", "/api/mazes/blocked/publish", nil, true)
	var bad struct {
		Error  string
		Report struct{ Solutions int }
	}
	r.decode(t, &bad)
	if r.code != 422 || !strings.Contains(bad.Error, "solutions") || bad.Report.Solutions != 0 {
		t.Errorf("publish blocked = %d %s, want 422 with the report", r.code, r.body)
	}

	r = do(t, h, "POST", "/api/mazes/good/unpublish", nil, true)
	r.decode(t, &rec)
	if r.code != 200 || rec.Status != "draft" {
		t.Errorf("unpublish = %d %s", r.code, r.body)
	}

	for _, tt := range []struct {
		path string
		auth bool
		want int
	}{
		{"/api/mazes/gone/publish", true, 404},
		{"/api/mazes/nope/publish", true, 404},
		{"/api/mazes/nope/unpublish", true, 404},
		{"/api/mazes/good/publish", false, 401},
	} {
		if r := do(t, h, "POST", tt.path, nil, tt.auth); r.code != tt.want {
			t.Errorf("POST %s = %d, want %d", tt.path, r.code, tt.want)
		}
	}
}

func TestAnalyze(t *testing.T) {
	h := New(testDeps(t))
	tests := []struct {
		name, body    string
		wantCode      int
		wantSolutions int
	}{
		{"ring", `{"maze":` + ring + `}`, 200, 2},
		{"invalid maze", `{"maze":` + noStart + `}`, 400, 0},
		{"no maze", `{}`, 400, 0},
		{"too big", `{"maze":{"v":1,"name":"x","rows":["S` + strings.Repeat(".", 41) + `F"]}}`, 400, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := do(t, h, "POST", "/api/analyze", tt.body, false)
			if r.code != tt.wantCode {
				t.Fatalf("code = %d %s, want %d", r.code, r.body, tt.wantCode)
			}
			if tt.wantCode != 200 {
				return
			}
			var rep struct {
				Solutions  int    `json:"solutions"`
				Difficulty string `json:"difficulty"`
			}
			r.decode(t, &rep)
			if rep.Solutions != tt.wantSolutions || rep.Difficulty == "" {
				t.Errorf("report = %s", r.body)
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	h := New(testDeps(t))
	params := map[string]any{"rows": 9, "cols": 9, "goals": 1, "minSolutions": 1, "maxSolutions": 1, "length": 0.7, "decoys": 0.3, "seed": 7}
	r := do(t, h, "POST", "/api/generate", map[string]any{
		"params": params,
		"locked": []map[string]any{{"row": 0, "col": 0, "cell": "#"}},
	}, false)
	var got struct {
		Maze struct {
			Rows []string `json:"rows"`
		} `json:"maze"`
		Report struct{ Solutions int } `json:"report"`
	}
	r.decode(t, &got)
	if r.code != 200 || len(got.Maze.Rows) != 9 || got.Report.Solutions != 1 || got.Maze.Rows[0][0] != '#' {
		t.Errorf("generate = %d %s", r.code, r.body)
	}

	tests := []struct {
		name string
		body any
		want int
	}{
		{"too big", map[string]any{"params": map[string]any{"rows": 43, "cols": 9, "minSolutions": 1, "maxSolutions": 1}}, 400},
		{"bad params", map[string]any{"params": map[string]any{"rows": 3, "cols": 9, "minSolutions": 1, "maxSolutions": 1}}, 400},
		{"bad locked cell", map[string]any{"params": params, "locked": []map[string]any{{"row": 0, "col": 0, "cell": "?"}}}, 400},
		{"impossible", map[string]any{"params": params, "locked": []map[string]any{{"row": 4, "col": 4, "cell": "S"}, {"row": 5, "col": 5, "cell": "S"}}}, 422},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if r := do(t, h, "POST", "/api/generate", tt.body, false); r.code != tt.want {
				t.Errorf("code = %d %s, want %d", r.code, r.body, tt.want)
			}
		})
	}
}

// TestCellOfMatchesEngine checks the text form against the engine's own parser.
func TestCellOfMatchesEngine(t *testing.T) {
	m, err := engine.ParseRows("all", []string{".#oSF"})
	if err != nil {
		t.Fatal(err)
	}
	for i, ch := range ".#oSF" {
		got, err := cellOf(string(ch))
		if err != nil || got != m.At(engine.Pos{Row: 0, Col: i}) {
			t.Errorf("cellOf(%q) = %v, %v; engine has %v", ch, got, err, m.At(engine.Pos{Row: 0, Col: i}))
		}
	}
	for _, bad := range []string{"", "x", "SF"} {
		if _, err := cellOf(bad); err == nil {
			t.Errorf("cellOf(%q) = nil error", bad)
		}
	}
}
