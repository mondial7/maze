package api

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStaticApps(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"play/index.html":                "play index",
		"play/sw.js":                     "play sw",
		"play/manifest.webmanifest":      "{}",
		"play/_app/immutable/app.abc.js": "play js",
		"play/icon.png":                  "png",
		"studio/index.html":              "studio index",
		"studio/_app/immutable/s.def.js": "studio js",
		"secret.txt":                     "secret",
	})
	d := testDeps(t)
	d.PlayDir, d.StudioDir = filepath.Join(dir, "play"), filepath.Join(dir, "studio")
	h := New(d)

	const noCache, immutable = "no-cache", "public, max-age=31536000, immutable"
	tests := []struct {
		path      string
		wantCode  int
		wantBody  string
		wantCache string
	}{
		{"/", 200, "play index", noCache},
		{"/index.html", 200, "play index", noCache},
		{"/play/some/route", 200, "play index", noCache},
		{"/sw.js", 200, "play sw", noCache},
		{"/manifest.webmanifest", 200, "{}", noCache},
		{"/_app/immutable/app.abc.js", 200, "play js", immutable},
		{"/icon.png", 200, "png", ""},
		{"/missing.js", 404, "", ""},
		{"/_app/immutable/gone.js", 404, "", ""},
		{"/studio/", 200, "studio index", noCache},
		{"/studio/edit/abc", 200, "studio index", noCache},
		{"/studio/_app/immutable/s.def.js", 200, "studio js", immutable},
		{"/secret.txt", 404, "", ""},
		{"/api/health", 200, `"ok":true`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			r := do(t, h, "GET", tt.path, nil, false)
			if r.code != tt.wantCode {
				t.Fatalf("code = %d %s, want %d", r.code, r.body, tt.wantCode)
			}
			if !strings.Contains(string(r.body), tt.wantBody) {
				t.Errorf("body = %q, want %q", r.body, tt.wantBody)
			}
			if got := r.header.Get("Cache-Control"); got != tt.wantCache {
				t.Errorf("Cache-Control = %q, want %q", got, tt.wantCache)
			}
		})
	}

	r := do(t, h, "GET", "/studio", nil, false)
	if r.code/100 != 3 || r.header.Get("Location") != "/studio/" {
		t.Errorf("/studio = %d to %q, want a redirect to /studio/", r.code, r.header.Get("Location"))
	}

	// The mux cleans paths before they get here; the handler must hold even when called raw.
	req := httptest.NewRequest("GET", "/", nil)
	req.URL.Path = "/../secret.txt"
	rec := httptest.NewRecorder()
	spa{d.PlayDir}.ServeHTTP(rec, req)
	if rec.Code != 404 {
		t.Errorf("raw traversal = %d %s, want 404", rec.Code, rec.Body)
	}
	if r := do(t, h, "POST", "/", nil, false); r.code != 405 {
		t.Errorf("POST / = %d, want 405", r.code)
	}
}

func TestStaticNotConfigured(t *testing.T) {
	h := New(testDeps(t))
	for _, p := range []string{"/", "/studio/"} {
		if r := do(t, h, "GET", p, nil, false); r.code != 404 {
			t.Errorf("GET %s without a build = %d, want 404", p, r.code)
		}
	}
}
