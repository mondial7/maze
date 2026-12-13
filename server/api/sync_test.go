package api

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

const (
	oneWay  = `{"v":1,"name":"One","rows":["S.F"]}`
	ring    = `{"v":1,"name":"Ring","rows":["S.",".F"]}`
	noStart = `{"v":1,"name":"Bad","rows":["..F"]}`
	noRoute = `{"v":1,"name":"Blocked","rows":["S#F"]}`
)

type change struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Maze      json.RawMessage `json:"maze,omitempty"`
	Status    string          `json:"status,omitempty"`
	UpdatedAt int64           `json:"updatedAt"`
	Deleted   bool            `json:"deleted,omitempty"`
}

type pushResult struct {
	Rev      int64    `json:"rev"`
	Accepted []string `json:"accepted"`
	Rejected []struct {
		ID    string `json:"id"`
		Error string `json:"error"`
	} `json:"rejected"`
}

type record struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Maze      json.RawMessage `json:"maze"`
	Status    string          `json:"status"`
	Rev       int64           `json:"rev"`
	UpdatedAt int64           `json:"updatedAt"`
	Deleted   bool            `json:"deleted"`
}

func push(t *testing.T, h testHandler, changes ...change) pushResult {
	t.Helper()
	r := do(t, h, "POST", "/api/sync", map[string]any{"changes": changes}, true)
	if r.code != 200 {
		t.Fatalf("push = %d %s", r.code, r.body)
	}
	var out pushResult
	r.decode(t, &out)
	return out
}

func TestSyncPush(t *testing.T) {
	h := New(testDeps(t))
	push(t, h, change{ID: "kept", Name: "Kept", Maze: json.RawMessage(oneWay), UpdatedAt: 100})

	got := push(t, h,
		change{ID: "a", Name: "A", Maze: json.RawMessage(oneWay), UpdatedAt: 10},
		change{ID: "bad", Name: "Bad", Maze: json.RawMessage(noStart), UpdatedAt: 10},
		change{ID: "kept", Name: "Older", Maze: json.RawMessage(oneWay), UpdatedAt: 50},
		change{ID: "", Name: "No id", Maze: json.RawMessage(oneWay), UpdatedAt: 10},
		change{ID: "st", Name: "St", Maze: json.RawMessage(oneWay), Status: "weird", UpdatedAt: 10},
		change{ID: "gone", Deleted: true, UpdatedAt: 10},
		change{ID: "pub", Name: "Pub", Maze: json.RawMessage(noRoute), Status: "published", UpdatedAt: 10},
	)
	if !slices.Equal(got.Accepted, []string{"a", "gone"}) {
		t.Errorf("accepted = %v, want [a gone]", got.Accepted)
	}
	rejected := map[string]string{}
	for _, r := range got.Rejected {
		rejected[r.ID] = r.Error
	}
	for id, want := range map[string]string{"bad": "start", "kept": "newer", "": "id", "st": "status", "pub": "solutions"} {
		if !strings.Contains(rejected[id], want) {
			t.Errorf("rejected[%q] = %q, want it to mention %q", id, rejected[id], want)
		}
	}
	if got.Rev != 3 {
		t.Errorf("rev = %d, want 3", got.Rev)
	}
}

func TestSyncPull(t *testing.T) {
	h := New(testDeps(t))
	push(t, h, change{ID: "a", Name: "A", Maze: json.RawMessage(oneWay), UpdatedAt: 10})
	push(t, h, change{ID: "b", Name: "", Maze: json.RawMessage(ring), UpdatedAt: 10})
	push(t, h, change{ID: "a", Deleted: true, UpdatedAt: 20})

	r := do(t, h, "GET", "/api/sync?since=1", nil, true)
	var got struct {
		Rev     int64    `json:"rev"`
		Changes []record `json:"changes"`
	}
	r.decode(t, &got)
	if got.Rev != 3 || len(got.Changes) != 2 {
		t.Fatalf("pull = %s", r.body)
	}
	b, a := got.Changes[0], got.Changes[1]
	if b.ID != "b" || b.Name != "Ring" || b.Status != "draft" || b.Rev != 2 {
		t.Errorf("b = %+v, want draft named after its maze", b)
	}
	if a.ID != "a" || !a.Deleted {
		t.Errorf("a = %+v, want a tombstone", a)
	}

	if r := do(t, h, "GET", "/api/sync?since=x", nil, true); r.code != 400 {
		t.Errorf("bad since = %d, want 400", r.code)
	}
	if r := do(t, h, "POST", "/api/sync", "{", true); r.code != 400 {
		t.Errorf("bad body = %d, want 400", r.code)
	}
	if r := do(t, h, "POST", "/api/sync", map[string]any{}, false); r.code != 401 {
		t.Errorf("push without token = %d, want 401", r.code)
	}
}

func TestPublicMazes(t *testing.T) {
	h := New(testDeps(t))
	push(t, h,
		change{ID: "draft", Name: "Draft", Maze: json.RawMessage(oneWay), UpdatedAt: 1},
		change{ID: "pub", Name: "Pub", Maze: json.RawMessage(oneWay), Status: "published", UpdatedAt: 1},
		change{ID: "gone", Name: "Gone", Maze: json.RawMessage(oneWay), Status: "published", UpdatedAt: 1, Deleted: true},
	)

	r := do(t, h, "GET", "/api/mazes", nil, false)
	var list []map[string]any
	r.decode(t, &list)
	if len(list) != 1 || list[0]["id"] != "pub" {
		t.Fatalf("list = %s, want only pub", r.body)
	}
	for _, k := range []string{"id", "name", "maze", "rev", "updatedAt"} {
		if _, ok := list[0][k]; !ok {
			t.Errorf("list entry lacks %q", k)
		}
	}

	tests := []struct {
		id   string
		auth bool
		want int
	}{
		{"pub", false, 200},
		{"draft", false, 404},
		{"draft", true, 200},
		{"gone", true, 404},
		{"nope", true, 404},
	}
	for _, tt := range tests {
		if r := do(t, h, "GET", "/api/mazes/"+tt.id, nil, tt.auth); r.code != tt.want {
			t.Errorf("GET %s (auth %v) = %d, want %d", tt.id, tt.auth, r.code, tt.want)
		}
	}
}
