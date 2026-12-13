package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/mondial7/maze/engine"
	"github.com/mondial7/maze/server/ai"
	"github.com/mondial7/maze/server/store"
	"github.com/mondial7/maze/server/style"
)

// The AI roles, as the API uses them.
type (
	Briefer interface {
		Brief(ctx context.Context, text string, p style.Profile) (engine.Params, error)
	}
	Designer interface {
		Design(ctx context.Context, req ai.DesignRequest) (ai.DesignResult, error)
	}
	Critic interface {
		Critique(ctx context.Context, m *engine.Maze, r engine.Report, p style.Profile) (ai.Critique, error)
	}
	Batcher interface {
		Submit(ctx context.Context, brief string, count int, p style.Profile) (string, error)
	}
)

func notConfigured(w http.ResponseWriter, role, env string) {
	writeError(w, http.StatusServiceUnavailable, "AI role "+role+" is not configured: set "+env+" to provider:model")
}

// aiFailed maps a role's error: a bad request is the caller's, anything else the provider's.
func aiFailed(w http.ResponseWriter, err error) {
	if errors.Is(err, ai.ErrBadRequest) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeError(w, http.StatusBadGateway, "AI provider failed: "+err.Error())
}

// profile measures the owner's mazes: every one that is not deleted, drafts included.
func (s *server) profile(ctx context.Context) (style.Profile, error) {
	recs, _, err := s.Store.Since(ctx, 0)
	if err != nil {
		return style.Profile{}, err
	}
	var mazes []*engine.Maze
	for _, rec := range recs {
		if rec.Deleted {
			continue
		}
		if m, err := parseMaze(rec.Maze); err == nil {
			mazes = append(mazes, m)
		}
	}
	return style.Compute(mazes), nil
}

func (s *server) style(w http.ResponseWriter, r *http.Request) {
	p, err := s.profile(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *server) brief(w http.ResponseWriter, r *http.Request) {
	if s.Briefer == nil {
		notConfigured(w, "brief", "MAZE_AI_BRIEF")
		return
	}
	var body struct {
		Text string `json:"text"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if strings.TrimSpace(body.Text) == "" {
		writeError(w, http.StatusBadRequest, "text is empty")
		return
	}
	p, err := s.profile(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	params, err := s.Briefer.Brief(r.Context(), body.Text, p)
	if err != nil {
		aiFailed(w, err)
		return
	}
	writeJSON(w, http.StatusOK, params)
}

type designResponse struct {
	Maze   *engine.Maze  `json:"maze"`
	Report engine.Report `json:"report"`
	Notes  string        `json:"notes"`
	OK     bool          `json:"ok"`
}

func (s *server) design(w http.ResponseWriter, r *http.Request) {
	if s.Designer == nil {
		notConfigured(w, "design", "MAZE_AI_DESIGN")
		return
	}
	var body struct {
		// The maze may be an unfinished sketch, so it is read as rows, not through the engine.
		Maze struct {
			Rows []string `json:"rows"`
		} `json:"maze"`
		Instruction  string    `json:"instruction"`
		Locked       []ai.Cell `json:"locked"`
		MinSolutions int       `json:"minSolutions"`
		MaxSolutions int       `json:"maxSolutions"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	req := ai.DesignRequest{Rows: body.Maze.Rows, Instruction: body.Instruction, Min: body.MinSolutions, Max: body.MaxSolutions}
	if req.Min == 0 {
		req.Min = 1
	}
	if req.Max == 0 {
		req.Max = engine.MaxSolutions
	}
	for _, c := range body.Locked {
		req.Locked = append(req.Locked, engine.Pos{Row: c.Row, Col: c.Col})
	}
	res, err := s.Designer.Design(r.Context(), req)
	if err != nil {
		aiFailed(w, err)
		return
	}
	writeJSON(w, http.StatusOK, designResponse{Maze: res.Maze, Report: res.Report, Notes: res.Notes, OK: res.OK})
}

func (s *server) critique(w http.ResponseWriter, r *http.Request) {
	if s.Critic == nil {
		notConfigured(w, "critic", "MAZE_AI_CRITIC")
		return
	}
	var body struct {
		Maze json.RawMessage `json:"maze"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	m, err := parseMaze(body.Maze)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := s.profile(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	c, err := s.Critic.Critique(r.Context(), m, engine.Analyze(m), p)
	if err != nil {
		aiFailed(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *server) startBatch(w http.ResponseWriter, r *http.Request) {
	if s.Batcher == nil {
		notConfigured(w, "batch", "MAZE_AI_BATCH")
		return
	}
	var body struct {
		Brief string `json:"brief"`
		Count int    `json:"count"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	p, err := s.profile(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id, err := s.Batcher.Submit(r.Context(), body.Brief, body.Count, p)
	switch {
	case errors.Is(err, ai.ErrBadRequest):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ai.ErrBusy):
		writeError(w, http.StatusTooManyRequests, err.Error())
	case errors.Is(err, ai.ErrNotRunning):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	case err != nil:
		s.fail(w, r, err)
	default:
		writeJSON(w, http.StatusAccepted, map[string]string{"jobId": id})
	}
}

func (s *server) getJob(w http.ResponseWriter, r *http.Request) {
	j, err := s.Store.GetJob(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, j)
}

func (s *server) pendingReviews(w http.ResponseWriter, r *http.Request) {
	rs, err := s.Store.PendingReviews(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, rs)
}

// acceptReview turns a queued maze into a new draft.
func (s *server) acceptReview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rv, err := s.Store.GetReview(r.Context(), id)
	if err == nil && rv.State != store.Pending {
		err = store.ErrNotFound
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var named struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(rv.Maze, &named) // the batch stored it through the engine; a missing name stays empty
	m := store.Maze{ID: s.NewID(), Name: named.Name, Maze: rv.Maze, Status: store.Draft, UpdatedAt: s.Now().UnixMilli()}
	m, err = s.Store.AcceptReview(r.Context(), id, m)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, public(m))
}

func (s *server) dropReview(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.DropReview(r.Context(), r.PathValue("id")); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
