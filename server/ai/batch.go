package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/mondial7/maze/engine"
	"github.com/mondial7/maze/server/store"
	"github.com/mondial7/maze/server/style"
)

// MaxBatch is the most mazes one batch job builds.
const MaxBatch = 50

// seedsPerMaze bounds how many seeds a job tries for each maze asked for.
const seedsPerMaze = 4

var (
	ErrNotRunning = errors.New("batch runner is not running")
	ErrBusy       = errors.New("batch queue is full")
)

// BatchQueue is where batch jobs and their mazes are kept.
type BatchQueue interface {
	CreateJob(ctx context.Context, j store.Job) error
	UpdateJob(ctx context.Context, j store.Job) error
	AddReview(ctx context.Context, r store.Review) error
}

type briefer interface {
	Brief(ctx context.Context, text string, profile style.Profile) (engine.Params, error)
}

type critic interface {
	Critique(ctx context.Context, m *engine.Maze, r engine.Report, p style.Profile) (Critique, error)
}

// BatchDeps are what a batch runner needs. Critic may be nil.
type BatchDeps struct {
	Queue    BatchQueue
	Briefer  briefer
	Critic   critic
	Generate func(engine.Params) (*engine.Maze, error)
	NewID    func() string
	Now      func() time.Time
}

type batchJob struct {
	job     store.Job
	profile style.Profile
}

// Batch builds packs of mazes in the background and queues them for review.
type Batch struct {
	deps BatchDeps

	mu      sync.Mutex
	running bool
	jobs    chan batchJob
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func NewBatch(d BatchDeps) *Batch { return &Batch{deps: d} }

// Start runs the worker until Stop is called or ctx ends.
func (b *Batch) Start(ctx context.Context) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.running {
		return
	}
	ctx, b.cancel = context.WithCancel(ctx)
	b.jobs = make(chan batchJob, 16)
	b.running = true
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case j := <-b.jobs:
				b.run(ctx, j.job, j.profile)
			}
		}
	}()
}

// Stop ends the worker and waits for it. A job in progress is left stopped.
func (b *Batch) Stop() {
	b.mu.Lock()
	if !b.running {
		b.mu.Unlock()
		return
	}
	b.running = false
	b.cancel()
	b.mu.Unlock()
	b.wg.Wait()
}

// Submit records a job and queues it.
func (b *Batch) Submit(ctx context.Context, brief string, count int, profile style.Profile) (string, error) {
	if count < 1 || count > MaxBatch {
		return "", fmt.Errorf("count %d, want 1 to %d: %w", count, MaxBatch, ErrBadRequest)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.running {
		return "", ErrNotRunning
	}
	j := store.Job{ID: b.deps.NewID(), Brief: brief, Count: count, State: store.JobRunning}
	if err := b.deps.Queue.CreateJob(ctx, j); err != nil {
		return "", err
	}
	select {
	case b.jobs <- batchJob{job: j, profile: profile}:
		return j.ID, nil
	default:
		j.State, j.Error = store.JobFailed, ErrBusy.Error()
		_ = b.deps.Queue.UpdateJob(ctx, j) // best effort; the caller gets the error
		return "", ErrBusy
	}
}

// run turns the brief into params once, then builds mazes from successive seeds.
func (b *Batch) run(ctx context.Context, j store.Job, profile style.Profile) {
	finish := func(state store.JobState, msg string) {
		j.State, j.Error = state, msg
		_ = b.deps.Queue.UpdateJob(context.WithoutCancel(ctx), j) // nowhere to report it; the job stays as it was
	}
	p, err := b.deps.Briefer.Brief(ctx, j.Brief, profile)
	if err != nil {
		finish(store.JobFailed, err.Error())
		return
	}
	name, base := p.Name, p.Seed
	for i := 0; j.Done < j.Count && i < j.Count*seedsPerMaze; i++ {
		if ctx.Err() != nil {
			finish(store.JobStopped, "")
			return
		}
		p.Seed, p.Name = base+uint64(i), fmt.Sprintf("%s %d", name, j.Done+1)
		m, err := b.deps.Generate(p)
		if errors.Is(err, engine.ErrNoMaze) {
			continue
		}
		if err != nil {
			finish(store.JobFailed, err.Error())
			return
		}
		if err := b.queue(ctx, j, m, profile); err != nil {
			finish(store.JobFailed, err.Error())
			return
		}
		j.Done++
		_ = b.deps.Queue.UpdateJob(ctx, j) // progress only; the final update tells the outcome
	}
	if ctx.Err() != nil && j.Done < j.Count {
		finish(store.JobStopped, "")
		return
	}
	if j.Done < j.Count {
		finish(store.JobFailed, fmt.Sprintf("built %d of %d mazes", j.Done, j.Count))
		return
	}
	finish(store.JobDone, "")
}

func (b *Batch) queue(ctx context.Context, j store.Job, m *engine.Maze, profile style.Profile) error {
	r := engine.Analyze(m)
	note := j.Brief
	if b.deps.Critic != nil {
		if c, err := b.deps.Critic.Critique(ctx, m, r, profile); err == nil {
			note += "\nCritic: " + c.Summary
		}
	}
	mj, err := json.Marshal(m)
	if err != nil {
		return err
	}
	rj, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return b.deps.Queue.AddReview(ctx, store.Review{
		ID: b.deps.NewID(), Maze: mj, Report: rj, Source: note, Created: b.deps.Now().UnixMilli(),
	})
}
