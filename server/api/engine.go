package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/mondial7/maze/engine"
	"github.com/mondial7/maze/server/ai"
	"github.com/mondial7/maze/server/store"
)

// cellChars is the v1 text form, in engine.Cell order (Path, Wall, Goal, Start, Finish).
const cellChars = ".#oSF"

func cellOf(s string) (engine.Cell, error) {
	i := strings.Index(cellChars, s)
	if len(s) != 1 || i < 0 {
		return 0, fmt.Errorf("unknown cell %q", s)
	}
	return engine.Cell(i), nil
}

func (s *server) setStatus(status store.Status) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		m, err := s.Store.GetMaze(r.Context(), id)
		if err == nil && m.Deleted {
			err = store.ErrNotFound
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if status == store.Published {
			parsed, err := parseMaze(m.Maze)
			if err != nil {
				writeError(w, http.StatusUnprocessableEntity, err.Error())
				return
			}
			if rep, err := publishable(parsed); err != nil {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": err.Error(), "report": rep})
				return
			}
		}
		m, err = s.Store.SetStatus(r.Context(), id, status, s.Now().UnixMilli())
		if err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, public(m))
	}
}

func (s *server) analyze(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, engine.Analyze(m))
}

type lockedCell struct {
	Row  int    `json:"row"`
	Col  int    `json:"col"`
	Cell string `json:"cell"`
}

type mazeAndReport struct {
	Maze   *engine.Maze  `json:"maze"`
	Report engine.Report `json:"report"`
}

func (s *server) generate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Params engine.Params `json:"params"`
		Locked []lockedCell  `json:"locked"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	p := body.Params
	if p.Rows > ai.MaxSize || p.Cols > ai.MaxSize {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("%dx%d is above the %dx%d cap", p.Rows, p.Cols, ai.MaxSize, ai.MaxSize))
		return
	}
	if len(body.Locked) > 0 {
		p.Locked = map[engine.Pos]engine.Cell{}
	}
	for _, l := range body.Locked {
		c, err := cellOf(l.Cell)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("locked %d,%d: %v", l.Row, l.Col, err))
			return
		}
		p.Locked[engine.Pos{Row: l.Row, Col: l.Col}] = c
	}
	m, err := engine.Generate(p)
	switch {
	case errors.Is(err, engine.ErrBadParams):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case errors.Is(err, engine.ErrNoMaze):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	case err != nil:
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, mazeAndReport{Maze: m, Report: engine.Analyze(m)})
}
