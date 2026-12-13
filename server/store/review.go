package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// ReviewState is where a generated maze stands in the owner's review queue.
type ReviewState string

const (
	Pending  ReviewState = "pending"
	Accepted ReviewState = "accepted"
	Dropped  ReviewState = "dropped"
)

// Review is a generated maze waiting for the owner. Source is the brief it came from.
type Review struct {
	ID      string          `json:"id"`
	Maze    json.RawMessage `json:"maze"`
	Report  json.RawMessage `json:"report"`
	Source  string          `json:"source"`
	State   ReviewState     `json:"state"`
	Created int64           `json:"created"`
}

// AddReview queues r as pending.
func (s *Store) AddReview(ctx context.Context, r Review) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO reviews (id, maze, report, source, state, created) VALUES (?, ?, ?, ?, ?, ?)`,
		r.ID, string(r.Maze), string(r.Report), r.Source, Pending, r.Created)
	if err != nil {
		return fmt.Errorf("add review %s: %w", r.ID, err)
	}
	return nil
}

// PendingReviews returns the queue, oldest first.
func (s *Store) PendingReviews(ctx context.Context) ([]Review, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, maze, report, source, state, created FROM reviews WHERE state = ? ORDER BY created, id`, Pending)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Review{}
	for rows.Next() {
		var r Review
		var m, rep string
		if err := rows.Scan(&r.ID, &m, &rep, &r.Source, &r.State, &r.Created); err != nil {
			return nil, err
		}
		r.Maze, r.Report = json.RawMessage(m), json.RawMessage(rep)
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetReview returns one review in any state.
func (s *Store) GetReview(ctx context.Context, id string) (Review, error) {
	var r Review
	var m, rep string
	err := s.db.QueryRowContext(ctx, `SELECT id, maze, report, source, state, created FROM reviews WHERE id = ?`, id).
		Scan(&r.ID, &m, &rep, &r.Source, &r.State, &r.Created)
	if errors.Is(err, sql.ErrNoRows) {
		return Review{}, fmt.Errorf("review %s: %w", id, ErrNotFound)
	}
	r.Maze, r.Report = json.RawMessage(m), json.RawMessage(rep)
	return r, err
}

// AcceptReview marks a pending review accepted and stores m, in one transaction.
func (s *Store) AcceptReview(ctx context.Context, id string, m Maze) (Maze, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Maze{}, err
	}
	defer tx.Rollback()
	if err := resolve(ctx, tx, id, Accepted); err != nil {
		return Maze{}, err
	}
	m, _, err = putMaze(ctx, tx, m)
	if err != nil {
		return Maze{}, err
	}
	return m, tx.Commit()
}

// DropReview marks a pending review dropped.
func (s *Store) DropReview(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := resolve(ctx, tx, id, Dropped); err != nil {
		return err
	}
	return tx.Commit()
}

func resolve(ctx context.Context, tx *sql.Tx, id string, state ReviewState) error {
	res, err := tx.ExecContext(ctx, `UPDATE reviews SET state = ? WHERE id = ? AND state = ?`, state, id, Pending)
	if err != nil {
		return fmt.Errorf("review %s: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("no pending review %s: %w", id, ErrNotFound)
	}
	return nil
}

// JobState is where a batch job stands.
type JobState string

const (
	JobRunning JobState = "running"
	JobDone    JobState = "done"
	JobFailed  JobState = "failed"
	JobStopped JobState = "stopped"
)

// Job is a batch of generated mazes on its way to the review queue.
type Job struct {
	ID    string   `json:"id"`
	Brief string   `json:"brief"`
	Count int      `json:"count"`
	Done  int      `json:"done"`
	State JobState `json:"state"`
	Error string   `json:"error,omitempty"`
}

func (s *Store) CreateJob(ctx context.Context, j Job) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO jobs (id, brief, count, done, state, error) VALUES (?, ?, ?, ?, ?, ?)`,
		j.ID, j.Brief, j.Count, j.Done, j.State, j.Error)
	if err != nil {
		return fmt.Errorf("create job %s: %w", j.ID, err)
	}
	return nil
}

func (s *Store) UpdateJob(ctx context.Context, j Job) error {
	res, err := s.db.ExecContext(ctx, `UPDATE jobs SET brief = ?, count = ?, done = ?, state = ?, error = ? WHERE id = ?`,
		j.Brief, j.Count, j.Done, j.State, j.Error, j.ID)
	if err != nil {
		return fmt.Errorf("update job %s: %w", j.ID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("job %s: %w", j.ID, ErrNotFound)
	}
	return nil
}

func (s *Store) GetJob(ctx context.Context, id string) (Job, error) {
	var j Job
	err := s.db.QueryRowContext(ctx, `SELECT id, brief, count, done, state, error FROM jobs WHERE id = ?`, id).
		Scan(&j.ID, &j.Brief, &j.Count, &j.Done, &j.State, &j.Error)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, fmt.Errorf("job %s: %w", id, ErrNotFound)
	}
	return j, err
}
