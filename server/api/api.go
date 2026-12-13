// Package api is the HTTP API of the Maze server: public mazes, the owner's sync, publishing,
// engine tools and the AI roles, plus the two app builds.
package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/mondial7/maze/server/store"
)

// Store is what the API needs from storage.
type Store interface {
	PutMaze(ctx context.Context, m store.Maze) (store.Maze, bool, error)
	GetMaze(ctx context.Context, id string) (store.Maze, error)
	Published(ctx context.Context) ([]store.Maze, error)
	Since(ctx context.Context, rev int64) ([]store.Maze, int64, error)
	Rev(ctx context.Context) (int64, error)
	SetStatus(ctx context.Context, id string, status store.Status, updatedAt int64) (store.Maze, error)
	PendingReviews(ctx context.Context) ([]store.Review, error)
	GetReview(ctx context.Context, id string) (store.Review, error)
	AcceptReview(ctx context.Context, id string, m store.Maze) (store.Maze, error)
	DropReview(ctx context.Context, id string) error
	GetJob(ctx context.Context, id string) (store.Job, error)
}

// Deps are the API's collaborators. AI roles left nil answer 503.
type Deps struct {
	Store       Store
	Token       string   // the owner's bearer token; empty disables owner access
	CORSOrigins []string // origins allowed to call the API from another origin
	Now         func() time.Time
	NewID       func() string
	Log         *slog.Logger
	PlayDir     string // the Play app build, served at /
	StudioDir   string // the Studio app build, served at /studio/
	Briefer     Briefer
	Designer    Designer
	Critic      Critic
	Batcher     Batcher
}

type server struct{ Deps }

// New returns the API handler.
func New(d Deps) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	s := &server{d}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/mazes", s.listMazes)
	mux.HandleFunc("GET /api/mazes/{id}", s.getMaze)
	mux.Handle("GET /api/sync", s.owner(s.pull))
	mux.Handle("POST /api/sync", s.owner(s.push))
	mux.Handle("POST /api/mazes/{id}/publish", s.owner(s.setStatus(store.Published)))
	mux.Handle("POST /api/mazes/{id}/unpublish", s.owner(s.setStatus(store.Draft)))
	mux.HandleFunc("POST /api/analyze", s.analyze)
	mux.HandleFunc("POST /api/generate", s.generate)
	mux.Handle("GET /api/style", s.owner(s.style))
	mux.Handle("POST /api/ai/brief", s.owner(s.brief))
	mux.Handle("POST /api/ai/design", s.owner(s.design))
	mux.Handle("POST /api/ai/critique", s.owner(s.critique))
	mux.Handle("POST /api/ai/batch", s.owner(s.startBatch))
	mux.Handle("GET /api/ai/batch/{id}", s.owner(s.getJob))
	mux.Handle("GET /api/review", s.owner(s.pendingReviews))
	mux.Handle("POST /api/review/{id}/accept", s.owner(s.acceptReview))
	mux.Handle("POST /api/review/{id}/drop", s.owner(s.dropReview))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "no such endpoint")
	})
	// Both apps share this origin on purpose, so the two PWAs share IndexedDB.
	if d.PlayDir != "" {
		mux.Handle("/", spa{d.PlayDir})
	}
	if d.StudioDir != "" {
		mux.Handle("/studio/", http.StripPrefix("/studio", spa{d.StudioDir}))
	}
	return s.cors(mux)
}

// owner lets only requests with the owner's token through.
func (s *server) owner(h http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.isOwner(r) {
			writeError(w, http.StatusUnauthorized, "owner token required")
			return
		}
		h(w, r)
	})
}

func (s *server) isOwner(r *http.Request) bool {
	if s.Token == "" {
		return false
	}
	got := []byte(r.Header.Get("Authorization"))
	want := []byte("Bearer " + s.Token)
	return subtle.ConstantTimeCompare(got, want) == 1
}

func (s *server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && strings.HasPrefix(r.URL.Path, "/api/") && slices.Contains(s.CORSOrigins, origin) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Add("Vary", "Origin")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v) // the client went away; nothing left to do
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// fail answers 404 for missing records and 500 for anything else, logging the latter.
func (s *server) fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	s.Log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}

// maxBody bounds request bodies.
const maxBody = 8 << 20

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad JSON: "+err.Error())
		return false
	}
	return true
}
