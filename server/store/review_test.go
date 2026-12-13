package store

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func review(id string, created int64) Review {
	return Review{ID: id, Maze: json.RawMessage(tinyMaze), Report: json.RawMessage(`{"solutions":1}`), Source: "small and easy", Created: created}
}

func TestReviewQueue(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	for i, id := range []string{"r1", "r2", "r3"} {
		if err := s.AddReview(ctx, review(id, int64(i))); err != nil {
			t.Fatalf("AddReview: %v", err)
		}
	}

	m := maze("m1", 10)
	got, err := s.AcceptReview(ctx, "r1", m)
	if err != nil {
		t.Fatalf("AcceptReview: %v", err)
	}
	if got.ID != "m1" || got.Rev == 0 {
		t.Errorf("AcceptReview = %+v, want stored maze m1", got)
	}
	if _, err := s.GetMaze(ctx, "m1"); err != nil {
		t.Errorf("accepted maze not stored: %v", err)
	}
	if r, err := s.GetReview(ctx, "r1"); err != nil || r.State != Accepted {
		t.Errorf("GetReview(r1) = %+v, %v; want accepted", r, err)
	}
	if _, err := s.GetReview(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetReview(missing) err = %v, want ErrNotFound", err)
	}
	if err := s.DropReview(ctx, "r2"); err != nil {
		t.Fatalf("DropReview: %v", err)
	}

	pending, err := s.PendingReviews(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].ID != "r3" || pending[0].State != Pending || pending[0].Source != "small and easy" {
		t.Errorf("PendingReviews = %+v, want only r3, pending", pending)
	}
}

func TestReviewNotPending(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if err := s.AddReview(ctx, review("r1", 1)); err != nil {
		t.Fatal(err)
	}
	if err := s.DropReview(ctx, "r1"); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		do   func() error
	}{
		{"accept dropped", func() error { _, err := s.AcceptReview(ctx, "r1", maze("m", 1)); return err }},
		{"drop twice", func() error { return s.DropReview(ctx, "r1") }},
		{"accept missing", func() error { _, err := s.AcceptReview(ctx, "nope", maze("m", 1)); return err }},
		{"drop missing", func() error { return s.DropReview(ctx, "nope") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.do(); !errors.Is(err, ErrNotFound) {
				t.Errorf("err = %v, want ErrNotFound", err)
			}
		})
	}
	if _, err := s.GetMaze(ctx, "m"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a refused accept stored its maze")
	}
}

func TestJobs(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if err := s.CreateJob(ctx, Job{ID: "j1", Brief: "tiny", Count: 3, State: JobRunning}); err != nil {
		t.Fatalf("CreateJob: %v", err)
	}
	if err := s.UpdateJob(ctx, Job{ID: "j1", Brief: "tiny", Count: 3, Done: 3, State: JobFailed, Error: "boom"}); err != nil {
		t.Fatalf("UpdateJob: %v", err)
	}
	got, err := s.GetJob(ctx, "j1")
	if err != nil {
		t.Fatal(err)
	}
	want := Job{ID: "j1", Brief: "tiny", Count: 3, Done: 3, State: JobFailed, Error: "boom"}
	if got != want {
		t.Errorf("GetJob = %+v, want %+v", got, want)
	}
	if _, err := s.GetJob(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetJob(missing) err = %v, want ErrNotFound", err)
	}
	if err := s.UpdateJob(ctx, Job{ID: "nope"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateJob(missing) err = %v, want ErrNotFound", err)
	}
}
