package store

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"testing"
)

const tinyMaze = `{"v":1,"name":"Tiny","rows":["S.F"]}`

func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "maze.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func maze(id string, updatedAt int64) Maze {
	return Maze{ID: id, Name: "Tiny", Maze: json.RawMessage(tinyMaze), Status: Draft, UpdatedAt: updatedAt}
}

func TestPutAndGetMaze(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()

	got, ok, err := s.PutMaze(ctx, maze("a", 100))
	if err != nil || !ok {
		t.Fatalf("PutMaze = %v, %v; want accepted", ok, err)
	}
	if got.Rev != 1 {
		t.Errorf("first rev = %d, want 1", got.Rev)
	}

	read, err := s.GetMaze(ctx, "a")
	if err != nil {
		t.Fatalf("GetMaze: %v", err)
	}
	if read.Name != "Tiny" || read.Status != Draft || read.UpdatedAt != 100 || read.Rev != 1 || string(read.Maze) != tinyMaze {
		t.Errorf("GetMaze = %+v", read)
	}
}

func TestGetMazeMissing(t *testing.T) {
	s := openTest(t)
	if _, err := s.GetMaze(context.Background(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetMaze(missing) err = %v, want ErrNotFound", err)
	}
}

func TestPutMazeLastWriteWins(t *testing.T) {
	tests := []struct {
		name       string
		incomingAt int64
		wantOK     bool
		wantName   string
	}{
		{"newer wins", 200, true, "Second"},
		{"same time wins", 100, true, "Second"},
		{"older is ignored", 50, false, "Tiny"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := openTest(t)
			ctx := context.Background()
			first, _, err := s.PutMaze(ctx, maze("a", 100))
			if err != nil {
				t.Fatal(err)
			}
			in := maze("a", tt.incomingAt)
			in.Name = "Second"
			got, ok, err := s.PutMaze(ctx, in)
			if err != nil {
				t.Fatal(err)
			}
			if ok != tt.wantOK {
				t.Errorf("accepted = %v, want %v", ok, tt.wantOK)
			}
			stored, _ := s.GetMaze(ctx, "a")
			if stored.Name != tt.wantName {
				t.Errorf("stored name = %q, want %q", stored.Name, tt.wantName)
			}
			if !ok && (got.Rev != first.Rev || stored.Rev != first.Rev) {
				t.Errorf("ignored change moved rev: got %d stored %d, want %d", got.Rev, stored.Rev, first.Rev)
			}
			if ok && stored.Rev <= first.Rev {
				t.Errorf("accepted change kept rev %d, want > %d", stored.Rev, first.Rev)
			}
		})
	}
}

func put(t *testing.T, s *Store, m Maze) Maze {
	t.Helper()
	got, _, err := s.PutMaze(context.Background(), m)
	if err != nil {
		t.Fatalf("PutMaze(%s): %v", m.ID, err)
	}
	return got
}

func ids(ms []Maze) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.ID
	}
	return out
}

func TestPublished(t *testing.T) {
	s := openTest(t)
	pub := maze("pub", 1)
	pub.Status = Published
	gone := maze("gone", 1)
	gone.Status, gone.Deleted = Published, true
	put(t, s, maze("draft", 1))
	put(t, s, pub)
	put(t, s, gone)

	got, err := s.Published(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if g := ids(got); len(g) != 1 || g[0] != "pub" {
		t.Errorf("Published = %v, want [pub]", g)
	}
}

func TestSince(t *testing.T) {
	s := openTest(t)
	put(t, s, maze("a", 1))
	put(t, s, maze("b", 1))
	del := maze("a", 2)
	del.Deleted = true
	put(t, s, del)

	tests := []struct {
		since int64
		want  []string
	}{
		{0, []string{"b", "a"}},
		{2, []string{"a"}},
		{3, []string{}},
	}
	for _, tt := range tests {
		changes, rev, err := s.Since(context.Background(), tt.since)
		if err != nil {
			t.Fatal(err)
		}
		if rev != 3 {
			t.Errorf("Since(%d) rev = %d, want 3", tt.since, rev)
		}
		if g := ids(changes); !slices.Equal(g, tt.want) {
			t.Errorf("Since(%d) = %v, want %v", tt.since, g, tt.want)
		}
	}
}

func TestSetStatus(t *testing.T) {
	s := openTest(t)
	put(t, s, maze("a", 1))
	got, err := s.SetStatus(context.Background(), "a", Published, 500)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != Published || got.Rev != 2 || got.UpdatedAt != 500 {
		t.Errorf("SetStatus = %+v, want published at rev 2, updatedAt 500", got)
	}
	if _, err := s.SetStatus(context.Background(), "nope", Published, 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("SetStatus(missing) err = %v, want ErrNotFound", err)
	}
}

func TestRev(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if rev, err := s.Rev(ctx); err != nil || rev != 0 {
		t.Errorf("Rev on empty store = %d, %v; want 0", rev, err)
	}
	put(t, s, maze("a", 1))
	put(t, s, maze("b", 1))
	if rev, err := s.Rev(ctx); err != nil || rev != 2 {
		t.Errorf("Rev = %d, %v; want 2", rev, err)
	}
}
