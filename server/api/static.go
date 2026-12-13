package api

import (
	"net/http"
	"os"
	"path"
	"strings"
)

// spa serves a static app build from dir. Paths that look like app routes (no extension)
// fall back to index.html; missing assets are 404s so a stale page never gets HTML for JS.
type spa struct{ dir string }

func (a spa) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	root, err := os.OpenRoot(a.dir) // confines every open to the build directory
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" {
		name = "index.html"
	}
	f, err := root.Open(name)
	if err == nil {
		if st, serr := f.Stat(); serr != nil || st.IsDir() {
			f.Close()
			err = os.ErrNotExist
		}
	}
	if err != nil {
		if ext := path.Ext(name); ext != "" && ext != ".html" {
			http.NotFound(w, r)
			return
		}
		name = "index.html"
		if f, err = root.Open(name); err != nil {
			http.NotFound(w, r)
			return
		}
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch base := path.Base(name); {
	case base == "index.html" || base == "sw.js" || path.Ext(base) == ".webmanifest":
		w.Header().Set("Cache-Control", "no-cache")
	case strings.HasPrefix(name, "_app/immutable/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	http.ServeContent(w, r, name, st.ModTime(), f)
}
