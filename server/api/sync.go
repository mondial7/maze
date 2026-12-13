package api

import (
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
