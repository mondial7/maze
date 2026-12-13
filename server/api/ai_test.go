package api

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/mondial7/maze/engine"
	"github.com/mondial7/maze/server/ai"
	"github.com/mondial7/maze/server/store"
	"github.com/mondial7/maze/server/style"
)

type fakeBriefer struct {
	params  engine.Params
	err     error
	profile style.Profile
}

func (f *fakeBriefer) Brief(_ context.Context, _ string, p style.Profile) (engine.Params, error) {
	f.profile = p
	return f.params, f.err
}

type fakeDesigner struct {
	req ai.DesignRequest
	res ai.DesignResult
	err error
}

func (f *fakeDesigner) Design(_ context.Context, req ai.DesignRequest) (ai.DesignResult, error) {
	f.req = req
	return f.res, f.err
}

type fakeCritic struct{ report engine.Report }

func (f *fakeCritic) Critique(_ context.Context, m *engine.Maze, r engine.Report, _ style.Profile) (ai.Critique, error) {
	f.report = r
	return ai.Critique{Summary: "fine: " + m.Name(), Suggestions: []ai.Suggestion{{Text: "x", Cells: []ai.Cell{{Row: 0, Col: 1}}}}}, nil
}

type fakeBatcher struct {
	brief string
	count int
	err   error
}

func (f *fakeBatcher) Submit(_ context.Context, brief string, count int, _ style.Profile) (string, error) {
	f.brief, f.count = brief, count
	return "job-1", f.err
}

func TestAIRolesNotConfigured(t *testing.T) {
	h := New(testDeps(t))
	for _, path := range []string{"/api/ai/brief", "/api/ai/design", "/api/ai/critique", "/api/ai/batch"} {
		r := do(t, h, "POST", path, `{}`, true)
		var e struct{ Error string }
		r.decode(t, &e)
		if r.code != 503 || !strings.Contains(e.Error, "MAZE_AI_") {
			t.Errorf("POST %s = %d %s, want 503 naming the setting", path, r.code, r.body)
		}
	}
	if r := do(t, h, "POST", "/api/ai/brief", `{}`, false); r.code != 401 {
		t.Errorf("AI without token = %d, want 401", r.code)
	}
}

func TestBriefEndpoint(t *testing.T) {
	d := testDeps(t)
	b := &fakeBriefer{params: engine.Params{Rows: 9, Cols: 11, MinSolutions: 1, MaxSolutions: 2}}
	d.Briefer = b
	h := New(d)
	push(t, h, change{ID: "a", Name: "A", Maze: json.RawMessage(oneWay), UpdatedAt: 1})

	r := do(t, h, "POST", "/api/ai/brief", map[string]string{"text": "wide"}, true)
	var p engine.Params
	r.decode(t, &p)
	if r.code != 200 || p.Cols != 11 {
		t.Errorf("brief = %d %s", r.code, r.body)
	}
	if b.profile.Mazes != 1 {
		t.Errorf("brief got profile of %d mazes, want 1", b.profile.Mazes)
	}
	if r := do(t, h, "POST", "/api/ai/brief", map[string]string{"text": ""}, true); r.code != 400 {
		t.Errorf("empty brief = %d, want 400", r.code)
	}
	b.err = errors.New("provider down")
	if r := do(t, h, "POST", "/api/ai/brief", map[string]string{"text": "x"}, true); r.code != 502 {
		t.Errorf("failing provider = %d, want 502", r.code)
	}
}

func TestDesignEndpoint(t *testing.T) {
	d := testDeps(t)
	m, _ := engine.ParseRows("Ring", []string{"S.", ".F"})
	f := &fakeDesigner{res: ai.DesignResult{Maze: m, Report: engine.Analyze(m), Notes: "opened", OK: true}}
	d.Designer = f
	h := New(d)

	r := do(t, h, "POST", "/api/ai/design", `{"maze":{"v":1,"name":"Sketch","rows":["S.","#F"]},"instruction":"two ways",
		"locked":[{"row":0,"col":0}],"minSolutions":2,"maxSolutions":3}`, true)
	var got struct {
		Maze   struct{ Rows []string } `json:"maze"`
		Report struct{ Solutions int } `json:"report"`
		Notes  string                  `json:"notes"`
		OK     bool                    `json:"ok"`
	}
	r.decode(t, &got)
	if r.code != 200 || !got.OK || got.Notes != "opened" || got.Report.Solutions != 2 || len(got.Maze.Rows) != 2 {
		t.Errorf("design = %d %s", r.code, r.body)
	}
	want := ai.DesignRequest{Rows: []string{"S.", "#F"}, Instruction: "two ways", Locked: []engine.Pos{{Row: 0, Col: 0}}, Min: 2, Max: 3}
	if f.req.Instruction != want.Instruction || len(f.req.Locked) != 1 || f.req.Locked[0] != want.Locked[0] || f.req.Min != 2 || f.req.Max != 3 || len(f.req.Rows) != 2 {
		t.Errorf("designer got %+v, want %+v", f.req, want)
	}

	// Solutions default to the rules' range.
	do(t, h, "POST", "/api/ai/design", `{"maze":{"v":1,"name":"S","rows":["S.F"]}}`, true)
	if f.req.Min != 1 || f.req.Max != 3 {
		t.Errorf("default target = %d..%d, want 1..3", f.req.Min, f.req.Max)
	}

	f.res, f.err = ai.DesignResult{}, ai.ErrBadRequest
	if r := do(t, h, "POST", "/api/ai/design", `{"maze":{"v":1,"rows":["S?F"]}}`, true); r.code != 400 {
		t.Errorf("bad sketch = %d, want 400", r.code)
	}
	f.err = nil
	r = do(t, h, "POST", "/api/ai/design", `{"maze":{"v":1,"rows":["..F"]}}`, true)
	if r.code != 200 || !strings.Contains(string(r.body), `"maze":null`) {
		t.Errorf("no valid maze = %d %s, want maze null", r.code, r.body)
	}
}

func TestCritiqueEndpoint(t *testing.T) {
	d := testDeps(t)
	c := &fakeCritic{}
	d.Critic = c
	h := New(d)
	r := do(t, h, "POST", "/api/ai/critique", `{"maze":`+ring+`}`, true)
	var got ai.Critique
	r.decode(t, &got)
	if r.code != 200 || got.Summary != "fine: Ring" || len(got.Suggestions[0].Cells) != 1 || c.report.Solutions != 2 {
		t.Errorf("critique = %d %s", r.code, r.body)
	}
	if r := do(t, h, "POST", "/api/ai/critique", `{"maze":`+noStart+`}`, true); r.code != 400 {
		t.Errorf("invalid maze = %d, want 400", r.code)
	}
}

func TestBatchEndpoints(t *testing.T) {
	d := testDeps(t)
	b := &fakeBatcher{}
	d.Batcher = b
	h := New(d)

	r := do(t, h, "POST", "/api/ai/batch", map[string]any{"brief": "pack", "count": 4}, true)
	if r.code != 202 || !strings.Contains(string(r.body), `"jobId":"job-1"`) || b.brief != "pack" || b.count != 4 {
		t.Errorf("batch = %d %s", r.code, r.body)
	}
	for _, tt := range []struct {
		err  error
		want int
	}{{ai.ErrBadRequest, 400}, {ai.ErrBusy, 429}, {ai.ErrNotRunning, 503}} {
		b.err = tt.err
		if r := do(t, h, "POST", "/api/ai/batch", map[string]any{"brief": "p", "count": 1}, true); r.code != tt.want {
			t.Errorf("batch with %v = %d, want %d", tt.err, r.code, tt.want)
		}
	}

	s := d.Store.(*store.Store)
	if err := s.CreateJob(context.Background(), store.Job{ID: "j1", Brief: "pack", Count: 2, Done: 1, State: store.JobRunning}); err != nil {
		t.Fatal(err)
	}
	r = do(t, h, "GET", "/api/ai/batch/j1", nil, true)
	var job store.Job
	r.decode(t, &job)
	if r.code != 200 || job.Done != 1 || job.State != store.JobRunning {
		t.Errorf("job = %d %s", r.code, r.body)
	}
	if r := do(t, h, "GET", "/api/ai/batch/nope", nil, true); r.code != 404 {
		t.Errorf("missing job = %d, want 404", r.code)
	}
}

func TestReviewEndpoints(t *testing.T) {
	d := testDeps(t)
	h := New(d)
	s := d.Store.(*store.Store)
	ctx := context.Background()
	for _, id := range []string{"r1", "r2"} {
		if err := s.AddReview(ctx, store.Review{ID: id, Maze: json.RawMessage(ring), Report: json.RawMessage(`{"solutions":2}`), Source: "pack"}); err != nil {
			t.Fatal(err)
		}
	}

	r := do(t, h, "GET", "/api/review", nil, true)
	var pending []store.Review
	r.decode(t, &pending)
	if r.code != 200 || len(pending) != 2 {
		t.Fatalf("review = %d %s", r.code, r.body)
	}

	r = do(t, h, "POST", "/api/review/r1/accept", nil, true)
	var m record
	r.decode(t, &m)
	if r.code != 200 || m.ID != "new-1" || m.Name != "Ring" || m.Status != "draft" || m.UpdatedAt != 5000 {
		t.Errorf("accept = %d %s", r.code, r.body)
	}
	if r := do(t, h, "GET", "/api/mazes/new-1", nil, true); r.code != 200 {
		t.Errorf("accepted maze not stored: %d", r.code)
	}
	if r := do(t, h, "POST", "/api/review/r2/drop", nil, true); r.code != 200 {
		t.Errorf("drop = %d", r.code)
	}
	for _, path := range []string{"/api/review/r1/accept", "/api/review/r2/drop", "/api/review/nope/accept"} {
		if r := do(t, h, "POST", path, nil, true); r.code != 404 {
			t.Errorf("POST %s = %d, want 404", path, r.code)
		}
	}
	if r := do(t, h, "GET", "/api/review", nil, false); r.code != 401 {
		t.Errorf("review without token = %d, want 401", r.code)
	}
}

func TestStyleEndpoint(t *testing.T) {
	h := New(testDeps(t))
	push(t, h,
		change{ID: "a", Name: "A", Maze: json.RawMessage(oneWay), UpdatedAt: 1},
		change{ID: "b", Name: "B", Maze: json.RawMessage(ring), UpdatedAt: 1},
		change{ID: "c", Deleted: true, UpdatedAt: 1},
	)
	r := do(t, h, "GET", "/api/style", nil, true)
	var p style.Profile
	r.decode(t, &p)
	if r.code != 200 || p.Mazes != 2 || p.Rows.Max != 2 {
		t.Errorf("style = %d %s", r.code, r.body)
	}
	if r := do(t, h, "GET", "/api/style", nil, false); r.code != 401 {
		t.Errorf("style without token = %d, want 401", r.code)
	}
}
