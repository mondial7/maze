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
