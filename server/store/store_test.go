package store

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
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
