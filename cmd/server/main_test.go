package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

func env(kv map[string]string) func(string) string { return func(k string) string { return kv[k] } }

func TestLoadConfig(t *testing.T) {
	got := loadConfig(env(nil))
	if got.Addr != ":8080" || got.DB != "maze.db" || len(got.CORSOrigins) != 0 {
		t.Errorf("defaults = %+v", got)
	}
	got = loadConfig(env(map[string]string{
		"MAZE_ADDR": ":9000", "MAZE_DB": "/data/m.db", "MAZE_TOKEN": "t",
		"MAZE_CORS_ORIGINS": "http://localhost:5173, http://localhost:5174,",
		"MAZE_PLAY_DIR":     "/srv/play", "MAZE_STUDIO_DIR": "/srv/studio",
	}))
	want := config{Addr: ":9000", DB: "/data/m.db", Token: "t", CORSOrigins: []string{"http://localhost:5173", "http://localhost:5174"}, PlayDir: "/srv/play", StudioDir: "/srv/studio"}
	if got.Addr != want.Addr || got.DB != want.DB || got.Token != want.Token || !slices.Equal(got.CORSOrigins, want.CORSOrigins) ||
		got.PlayDir != want.PlayDir || got.StudioDir != want.StudioDir {
		t.Errorf("config = %+v, want %+v", got, want)
	}
}

func TestNewID(t *testing.T) {
	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	a, b := newID(), newID()
	if !uuid.MatchString(a) || a == b {
		t.Errorf("newID = %q, %q; want distinct v4 UUIDs", a, b)
	}
}

func TestSetup(t *testing.T) {
	cfg := config{DB: filepath.Join(t.TempDir(), "m.db"), Token: "t"}
	getenv := env(map[string]string{"MAZE_AI_DESIGN": "ollama:llama3"})
	h, stop, err := setup(context.Background(), cfg, getenv, nil)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer stop()

	check := func(method, path string, want int) {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Authorization", "Bearer t")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s %s = %d %s, want %d", method, path, rec.Code, rec.Body, want)
		}
	}
	check("GET", "/api/health", http.StatusOK)
	check("POST", "/api/ai/brief", http.StatusServiceUnavailable)
	check("POST", "/api/ai/batch", http.StatusServiceUnavailable)
	check("POST", "/api/ai/design", http.StatusBadRequest) // configured: reaches the handler, which wants a body

	if _, _, err := setup(context.Background(), cfg, env(map[string]string{"MAZE_AI_BRIEF": "acme:x"}), nil); err == nil {
		t.Error("setup with a bad role = nil error")
	}
}
