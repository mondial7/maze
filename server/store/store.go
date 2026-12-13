// Package store keeps mazes, the review queue and batch jobs in SQLite.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	_ "modernc.org/sqlite" // pure-Go driver, no cgo
)

// ErrNotFound means no record has the id asked for.
var ErrNotFound = errors.New("not found")

// Status is whether a maze is visible to players.
type Status string

const (
	Draft     Status = "draft"
	Published Status = "published"
)

// Maze is one stored maze. Rev is assigned by the store on every write; UpdatedAt is the
// client's clock in milliseconds and decides which of two edits wins.
type Maze struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Maze      json.RawMessage `json:"maze"`
	Status    Status          `json:"status"`
	Rev       int64           `json:"rev"`
	UpdatedAt int64           `json:"updatedAt"`
	Deleted   bool            `json:"deleted"`
}

const schema = `
CREATE TABLE IF NOT EXISTS meta (id INTEGER PRIMARY KEY CHECK (id = 1), rev INTEGER NOT NULL);
INSERT OR IGNORE INTO meta (id, rev) VALUES (1, 0);
CREATE TABLE IF NOT EXISTS mazes (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	maze TEXT NOT NULL,
	status TEXT NOT NULL,
	rev INTEGER NOT NULL,
	updated_at INTEGER NOT NULL,
	deleted INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS mazes_rev ON mazes (rev);
CREATE TABLE IF NOT EXISTS reviews (
	id TEXT PRIMARY KEY,
	maze TEXT NOT NULL,
	report TEXT NOT NULL,
	source TEXT NOT NULL,
	state TEXT NOT NULL,
	created INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS jobs (
	id TEXT PRIMARY KEY,
	brief TEXT NOT NULL,
	count INTEGER NOT NULL,
	done INTEGER NOT NULL,
	state TEXT NOT NULL,
	error TEXT NOT NULL
);
`

// Store is a SQLite database of mazes.
type Store struct{ db *sql.DB }

// Open opens or creates the database at path.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	// SQLite has one writer; one connection keeps rev assignment serial.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("schema: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// nextRev bumps the server-wide revision inside tx.
func nextRev(ctx context.Context, tx *sql.Tx) (int64, error) {
	var rev int64
	err := tx.QueryRowContext(ctx, `UPDATE meta SET rev = rev + 1 WHERE id = 1 RETURNING rev`).Scan(&rev)
	return rev, err
}

// PutMaze writes m with a new rev, last write wins: if the stored maze was updated later than m,
// m is ignored and the stored maze is returned with false.
func (s *Store) PutMaze(ctx context.Context, m Maze) (Maze, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Maze{}, false, err
	}
	defer tx.Rollback()
	m, ok, err := putMaze(ctx, tx, m)
	if err != nil || !ok {
		return m, ok, err
	}
	return m, true, tx.Commit()
}

func putMaze(ctx context.Context, tx *sql.Tx, m Maze) (Maze, bool, error) {
	cur, err := scanMaze(tx.QueryRowContext(ctx, `SELECT `+mazeCols+` FROM mazes WHERE id = ?`, m.ID))
	switch {
	case err == nil && cur.UpdatedAt > m.UpdatedAt:
		return cur, false, nil
	case err != nil && !errors.Is(err, sql.ErrNoRows):
		return Maze{}, false, fmt.Errorf("read maze %s: %w", m.ID, err)
	}
	rev, err := nextRev(ctx, tx)
	if err != nil {
		return Maze{}, false, fmt.Errorf("rev: %w", err)
	}
	m.Rev = rev
	_, err = tx.ExecContext(ctx, `INSERT INTO mazes (id, name, maze, status, rev, updated_at, deleted)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET name = excluded.name, maze = excluded.maze, status = excluded.status,
			rev = excluded.rev, updated_at = excluded.updated_at, deleted = excluded.deleted`,
		m.ID, m.Name, string(m.Maze), m.Status, m.Rev, m.UpdatedAt, m.Deleted)
	if err != nil {
		return Maze{}, false, fmt.Errorf("put maze %s: %w", m.ID, err)
	}
	return m, true, nil
}

const mazeCols = `id, name, maze, status, rev, updated_at, deleted`

type scanner interface{ Scan(...any) error }

func scanMaze(row scanner) (Maze, error) {
	var m Maze
	var raw string
	err := row.Scan(&m.ID, &m.Name, &raw, &m.Status, &m.Rev, &m.UpdatedAt, &m.Deleted)
	m.Maze = json.RawMessage(raw)
	return m, err
}

// GetMaze returns the maze with id, tombstones included.
func (s *Store) GetMaze(ctx context.Context, id string) (Maze, error) {
	m, err := scanMaze(s.db.QueryRowContext(ctx, `SELECT `+mazeCols+` FROM mazes WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Maze{}, fmt.Errorf("maze %s: %w", id, ErrNotFound)
	}
	return m, err
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func queryMazes(ctx context.Context, q querier, query string, args ...any) ([]Maze, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Maze{}
	for rows.Next() {
		m, err := scanMaze(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// Published returns the mazes players can see, oldest change first.
func (s *Store) Published(ctx context.Context) ([]Maze, error) {
	return queryMazes(ctx, s.db, `SELECT `+mazeCols+` FROM mazes WHERE status = ? AND deleted = 0 ORDER BY rev`, Published)
}

// Rev returns the latest rev handed out.
func (s *Store) Rev(ctx context.Context) (int64, error) {
	var rev int64
	err := s.db.QueryRowContext(ctx, `SELECT rev FROM meta WHERE id = 1`).Scan(&rev)
	return rev, err
}

// Since returns every maze written after rev, tombstones included, and the current rev.
func (s *Store) Since(ctx context.Context, rev int64) ([]Maze, int64, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()
	var cur int64
	if err := tx.QueryRowContext(ctx, `SELECT rev FROM meta WHERE id = 1`).Scan(&cur); err != nil {
		return nil, 0, fmt.Errorf("current rev: %w", err)
	}
	out, err := queryMazes(ctx, tx, `SELECT `+mazeCols+` FROM mazes WHERE rev > ? ORDER BY rev`, rev)
	return out, cur, err
}

// SetStatus publishes or unpublishes a maze. updatedAt is stamped so the change wins over
// older edits still on their way from a client.
func (s *Store) SetStatus(ctx context.Context, id string, status Status, updatedAt int64) (Maze, error) {
	m, err := s.GetMaze(ctx, id)
	if err != nil {
		return Maze{}, err
	}
	if m.Deleted {
		return Maze{}, fmt.Errorf("maze %s is deleted: %w", id, ErrNotFound)
	}
	m.Status, m.UpdatedAt = status, max(updatedAt, m.UpdatedAt)
	m, _, err = s.PutMaze(ctx, m)
	return m, err
}
