package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mondial7/maze/engine"
	"github.com/mondial7/maze/server/store"
	"github.com/mondial7/maze/server/style"
)

type fakeQueue struct {
	mu      sync.Mutex
	jobs    map[string]store.Job
	reviews []store.Review
}

func newFakeQueue() *fakeQueue { return &fakeQueue{jobs: map[string]store.Job{}} }

func (q *fakeQueue) CreateJob(_ context.Context, j store.Job) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobs[j.ID] = j
	return nil
}

func (q *fakeQueue) UpdateJob(_ context.Context, j store.Job) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobs[j.ID] = j
	return nil
}

func (q *fakeQueue) AddReview(_ context.Context, r store.Review) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.reviews = append(q.reviews, r)
	return nil
}

func (q *fakeQueue) job(id string) store.Job {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.jobs[id]
}

type fakeBriefer struct {
	params engine.Params
	err    error
}

func (f fakeBriefer) Brief(context.Context, string, style.Profile) (engine.Params, error) {
	return f.params, f.err
}

type fakeCritic struct{ err error }

func (f fakeCritic) Critique(context.Context, *engine.Maze, engine.Report, style.Profile) (Critique, error) {
	return Critique{Summary: "looks fine"}, f.err
}

// generateEvery fails on seeds that are multiples of skip, then builds a tiny maze named after the seed.
func generateEvery(skip uint64) func(engine.Params) (*engine.Maze, error) {
	return func(p engine.Params) (*engine.Maze, error) {
		if skip > 0 && p.Seed%skip == 0 {
			return nil, engine.ErrNoMaze
		}
		return engine.ParseRows(fmt.Sprintf("%s seed %d", p.Name, p.Seed), []string{"S.F"})
	}
}

func counter() func() string {
	n := 0
	return func() string { n++; return fmt.Sprintf("id%d", n) }
}

func newTestBatch(q *fakeQueue, b briefer, c critic, gen func(engine.Params) (*engine.Maze, error)) *Batch {
	return NewBatch(BatchDeps{
		Queue: q, Briefer: b, Critic: c, Generate: gen, NewID: counter(),
		Now: func() time.Time { return time.UnixMilli(1000) },
	})
}

func TestBatchRun(t *testing.T) {
	params := engine.Params{Name: "Pack", Rows: 9, Cols: 9, MinSolutions: 1, MaxSolutions: 1, Seed: 10}
	tests := []struct {
		name      string
		briefer   fakeBriefer
		critic    critic
		gen       func(engine.Params) (*engine.Maze, error)
		count     int
		wantState store.JobState
		wantDone  int
		wantNote  string
	}{
		{"fills the queue", fakeBriefer{params: params}, nil, generateEvery(0), 3, store.JobDone, 3, ""},
		{"skips seeds with no maze", fakeBriefer{params: params}, nil, generateEvery(2), 3, store.JobDone, 3, ""},
		{"adds the critic's note", fakeBriefer{params: params}, fakeCritic{}, generateEvery(0), 1, store.JobDone, 1, "looks fine"},
		{"ignores a failing critic", fakeBriefer{params: params}, fakeCritic{err: errors.New("down")}, generateEvery(0), 1, store.JobDone, 1, ""},
		{"brief fails", fakeBriefer{err: errors.New("no params")}, nil, generateEvery(0), 3, store.JobFailed, 0, ""},
		{"never generates", fakeBriefer{params: params}, nil, generateEvery(1), 2, store.JobFailed, 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := newFakeQueue()
			b := newTestBatch(q, tt.briefer, tt.critic, tt.gen)
			job := store.Job{ID: "j", Brief: "a pack", Count: tt.count, State: store.JobRunning}
			b.run(context.Background(), job, style.Profile{})

			got := q.job("j")
			if got.State != tt.wantState || got.Done != tt.wantDone {
				t.Errorf("job = %+v, want state %s, done %d", got, tt.wantState, tt.wantDone)
			}
			if tt.wantState == store.JobFailed && got.Error == "" {
				t.Error("failed job has no error")
			}
			if len(q.reviews) != tt.wantDone {
				t.Fatalf("reviews = %d, want %d", len(q.reviews), tt.wantDone)
			}
			seen := map[string]bool{}
			for _, r := range q.reviews {
				if r.Created != 1000 || !strings.HasPrefix(r.Source, "a pack") || !strings.Contains(r.Source, tt.wantNote) {
					t.Errorf("review = %+v", r)
				}
				var rep struct{ Solutions int }
				if err := json.Unmarshal(r.Report, &rep); err != nil || rep.Solutions != 1 {
					t.Errorf("review report = %s, %v", r.Report, err)
				}
				if seen[string(r.Maze)] {
					t.Errorf("duplicate maze %s", r.Maze)
				}
				seen[string(r.Maze)] = true
			}
		})
	}
}

func TestBatchStartSubmitStop(t *testing.T) {
	q := newFakeQueue()
	params := engine.Params{Name: "Pack", Rows: 9, Cols: 9, MinSolutions: 1, MaxSolutions: 1}
	b := newTestBatch(q, fakeBriefer{params: params}, nil, generateEvery(0))

	if _, err := b.Submit(context.Background(), "early", 1, style.Profile{}); !errors.Is(err, ErrNotRunning) {
		t.Errorf("Submit before Start err = %v, want ErrNotRunning", err)
	}
	b.Start(context.Background())
	id, err := b.Submit(context.Background(), "a pack", 2, style.Profile{})
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if j := q.job(id); j.Count != 2 || j.Brief != "a pack" {
		t.Errorf("job not created at submit: %+v", j)
	}
	deadline := time.Now().Add(5 * time.Second)
	for q.job(id).State != store.JobDone {
		if time.Now().After(deadline) {
			t.Fatalf("job never finished: %+v", q.job(id))
		}
		time.Sleep(5 * time.Millisecond)
	}
	b.Stop()
	if _, err := b.Submit(context.Background(), "late", 1, style.Profile{}); !errors.Is(err, ErrNotRunning) {
		t.Errorf("Submit after Stop err = %v, want ErrNotRunning", err)
	}
}

func TestBatchSubmitRejectsBadCount(t *testing.T) {
	b := newTestBatch(newFakeQueue(), fakeBriefer{}, nil, generateEvery(0))
	b.Start(context.Background())
	defer b.Stop()
	for _, n := range []int{0, -1, MaxBatch + 1} {
		if _, err := b.Submit(context.Background(), "x", n, style.Profile{}); !errors.Is(err, ErrBadRequest) {
			t.Errorf("Submit(count %d) err = %v, want ErrBadRequest", n, err)
		}
	}
}

func TestBatchStopsMidJob(t *testing.T) {
	q := newFakeQueue()
	ctx, cancel := context.WithCancel(context.Background())
	gen := func(p engine.Params) (*engine.Maze, error) {
		cancel() // the server shuts down while the first maze is built
		return generateEvery(0)(p)
	}
	b := newTestBatch(q, fakeBriefer{params: engine.Params{Name: "P"}}, nil, gen)
	b.run(ctx, store.Job{ID: "j", Count: 5, State: store.JobRunning}, style.Profile{})
	if got := q.job("j"); got.State != store.JobStopped || got.Done >= 5 {
		t.Errorf("job = %+v, want stopped early", got)
	}
}
