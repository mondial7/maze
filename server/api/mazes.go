package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/mondial7/maze/engine"
	"github.com/mondial7/maze/server/ai"
	"github.com/mondial7/maze/server/store"
)

// parseMaze reads a v1 maze through the engine and applies the server's size cap.
func parseMaze(raw json.RawMessage) (*engine.Maze, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, errors.New("maze is missing")
	}
	var m engine.Maze
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	if m.Rows() > ai.MaxSize || m.Cols() > ai.MaxSize {
		return nil, fmt.Errorf("maze is %dx%d, above the %dx%d cap", m.Rows(), m.Cols(), ai.MaxSize, ai.MaxSize)
	}
	return &m, nil
}

// publishable reports whether m meets the rules for players: 1 to 3 solutions.
func publishable(m *engine.Maze) (engine.Report, error) {
	r := engine.Analyze(m)
	if r.Solutions < 1 || r.Solutions > engine.MaxSolutions {
		n := fmt.Sprint(r.Solutions)
		if r.TooMany() {
			n = "more than 3"
		}
		return r, fmt.Errorf("publishing needs 1 to %d solutions, found %s", engine.MaxSolutions, n)
	}
	return r, nil
}

type publicMaze struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Maze      json.RawMessage `json:"maze"`
	Status    store.Status    `json:"status"`
	Rev       int64           `json:"rev"`
	UpdatedAt int64           `json:"updatedAt"`
}

func public(m store.Maze) publicMaze {
	return publicMaze{ID: m.ID, Name: m.Name, Maze: m.Maze, Status: m.Status, Rev: m.Rev, UpdatedAt: m.UpdatedAt}
}

func (s *server) listMazes(w http.ResponseWriter, r *http.Request) {
	ms, err := s.Store.Published(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]publicMaze, len(ms))
	for i, m := range ms {
		out[i] = public(m)
	}
	writeJSON(w, http.StatusOK, out)
}

// getMaze serves a published maze to anyone and a draft to the owner only; others get 404.
func (s *server) getMaze(w http.ResponseWriter, r *http.Request) {
	m, err := s.Store.GetMaze(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if m.Deleted || (m.Status != store.Published && !s.isOwner(r)) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, public(m))
}
