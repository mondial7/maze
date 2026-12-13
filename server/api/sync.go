package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/mondial7/maze/server/store"
)

type pullResponse struct {
	Rev     int64        `json:"rev"`
	Changes []store.Maze `json:"changes"`
}

// pull returns every record written after ?since=, tombstones included.
func (s *server) pull(w http.ResponseWriter, r *http.Request) {
	since := int64(0)
	if v := r.URL.Query().Get("since"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			writeError(w, http.StatusBadRequest, "since must be a rev")
			return
		}
		since = n
	}
	changes, rev, err := s.Store.Since(r.Context(), since)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, pullResponse{Rev: rev, Changes: changes})
}

type incoming struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Maze      json.RawMessage `json:"maze"`
	Status    store.Status    `json:"status"`
	UpdatedAt int64           `json:"updatedAt"`
	Deleted   bool            `json:"deleted"`
}

type rejection struct {
	ID    string `json:"id"`
	Error string `json:"error"`
}

type pushResponse struct {
	Rev      int64       `json:"rev"`
	Accepted []string    `json:"accepted"`
	Rejected []rejection `json:"rejected"`
}

// push applies the owner's changes, last write wins per maze. Changes that lose to a newer
// stored version are rejected as stale, so the client knows to pull.
func (s *server) push(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Changes []incoming `json:"changes"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	out := pushResponse{Accepted: []string{}, Rejected: []rejection{}}
	for _, c := range body.Changes {
		m, err := toRecord(c)
		if err != nil {
			out.Rejected = append(out.Rejected, rejection{c.ID, err.Error()})
			continue
		}
		_, ok, err := s.Store.PutMaze(r.Context(), m)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if !ok {
			out.Rejected = append(out.Rejected, rejection{c.ID, "stale: a newer version is on the server"})
			continue
		}
		out.Accepted = append(out.Accepted, c.ID)
	}
	rev, err := s.Store.Rev(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out.Rev = rev
	writeJSON(w, http.StatusOK, out)
}

// toRecord validates one change. A tombstone needs no maze; anything else must parse, and a
// published maze must meet the rules.
func toRecord(c incoming) (store.Maze, error) {
	if c.ID == "" {
		return store.Maze{}, errors.New("missing id")
	}
	if c.Status == "" {
		c.Status = store.Draft
	}
	if c.Status != store.Draft && c.Status != store.Published {
		return store.Maze{}, fmt.Errorf("unknown status %q", c.Status)
	}
	rec := store.Maze{ID: c.ID, Name: c.Name, Status: c.Status, UpdatedAt: c.UpdatedAt, Deleted: c.Deleted, Maze: json.RawMessage("null")}
	if c.Deleted {
		return rec, nil
	}
	m, err := parseMaze(c.Maze)
	if err != nil {
		return store.Maze{}, err
	}
	if c.Status == store.Published {
		if _, err := publishable(m); err != nil {
			return store.Maze{}, err
		}
	}
	if rec.Maze, err = json.Marshal(m); err != nil {
		return store.Maze{}, err
	}
	if rec.Name == "" {
		rec.Name = m.Name()
	}
	return rec, nil
}
