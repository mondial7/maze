package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/mondial7/maze/server/store"
)

const token = "s3cret"

type testHandler = http.Handler

// testDeps wires the API to a temp SQLite store; SQLite on a temp file is fast and honest.
func testDeps(t *testing.T) Deps {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "maze.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	n := 0
	return Deps{
		Store: s,
		Token: token,
		Now:   func() time.Time { return time.UnixMilli(5000) },
		NewID: func() string { n++; return fmt.Sprintf("new-%d", n) },
	}
}

type result struct {
	code   int
	header http.Header
	body   []byte
}

func (r result) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.body, v); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
}

// do sends a request; auth adds the owner token; body is marshalled unless it is a string.
func do(t *testing.T, h http.Handler, method, path string, body any, auth bool) result {
	t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = bytes.NewBufferString(b)
	default:
		j, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(j)
	}
	req := httptest.NewRequest(method, path, rd)
	if auth {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return result{rec.Code, rec.Header(), rec.Body.Bytes()}
}

func TestHealth(t *testing.T) {
	r := do(t, New(testDeps(t)), "GET", "/api/health", nil, false)
	if r.code != 200 || r.header.Get("Content-Type") != "application/json" {
		t.Errorf("health = %d %q", r.code, r.header.Get("Content-Type"))
	}
}

func TestOwnerAuth(t *testing.T) {
	tests := []struct {
		name       string
		configured string
		header     string
		want       int
	}{
		{"right token", token, "Bearer " + token, 200},
		{"no header", token, "", 401},
		{"wrong token", token, "Bearer nope", 401},
		{"not bearer", token, token, 401},
		{"server without a token", "", "Bearer ", 401},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := testDeps(t)
			d.Token = tt.configured
			req := httptest.NewRequest("GET", "/api/sync?since=0", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			New(d).ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Errorf("code = %d, want %d (%s)", rec.Code, tt.want, rec.Body)
			}
		})
	}
}

func TestUnknownAPIPath(t *testing.T) {
	r := do(t, New(testDeps(t)), "GET", "/api/nope", nil, false)
	var e struct{ Error string }
	r.decode(t, &e)
	if r.code != 404 || e.Error == "" {
		t.Errorf("unknown path = %d %s, want a JSON 404", r.code, r.body)
	}
}

func TestCORS(t *testing.T) {
	d := testDeps(t)
	d.CORSOrigins = []string{"http://localhost:5173"}
	h := New(d)
	tests := []struct {
		name, method, origin string
		wantCode             int
		wantAllow            string
	}{
		{"allowed origin", "GET", "http://localhost:5173", 200, "http://localhost:5173"},
		{"other origin", "GET", "http://evil.test", 200, ""},
		{"preflight", "OPTIONS", "http://localhost:5173", 204, "http://localhost:5173"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/api/health", nil)
			req.Header.Set("Origin", tt.origin)
			req.Header.Set("Access-Control-Request-Method", "POST")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.wantCode || rec.Header().Get("Access-Control-Allow-Origin") != tt.wantAllow {
				t.Errorf("code %d allow %q, want %d %q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"), tt.wantCode, tt.wantAllow)
			}
			if tt.wantAllow != "" && rec.Header().Get("Access-Control-Allow-Headers") == "" {
				t.Error("no Access-Control-Allow-Headers")
			}
		})
	}
}

// brokenStore fails every call it overrides; the embedded nil Store panics on anything else.
type brokenStore struct{ Store }

var errDisk = errors.New("disk on fire")

func (brokenStore) Published(context.Context) ([]store.Maze, error) { return nil, errDisk }
func (brokenStore) Since(context.Context, int64) ([]store.Maze, int64, error) {
	return nil, 0, errDisk
}

func TestStoreFailureIs500(t *testing.T) {
	d := testDeps(t)
	d.Store = brokenStore{}
	h := New(d)
	for _, path := range []string{"/api/mazes", "/api/sync?since=0"} {
		r := do(t, h, "GET", path, nil, true)
		if r.code != 500 || bytes.Contains(r.body, []byte("fire")) {
			t.Errorf("GET %s = %d %s, want a 500 that hides the cause", path, r.code, r.body)
		}
	}
}
