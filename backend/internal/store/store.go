// Package store keeps Rulda's data in a SQLite database.
//
// It uses modernc.org/sqlite, a pure-Go driver, so the binary builds without
// cgo and runs on a server with nothing else installed.
package store

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

type Store struct {
	db *sql.DB
}

type Signup struct {
	ID        int64
	Contact   string
	Kind      string
	CreatedAt time.Time
}

// Open opens (creating if needed) the database at path and applies the schema.
func Open(ctx context.Context, path string) (*Store, error) {
	q := url.Values{}
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "foreign_keys(ON)")
	dsn := "file:" + path + "?" + q.Encode()

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// SQLite allows one writer at a time; one connection avoids "database is
	// locked" errors and is plenty for an MVP's traffic.
	db.SetMaxOpenConns(1)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// AddSignup saves a contact. It reports created=false, without an error, when
// the contact had already signed up.
func (s *Store) AddSignup(ctx context.Context, contact, kind, userAgent string) (created bool, err error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO signups (contact, kind, user_agent, created_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT (contact) DO NOTHING`,
		contact, kind, userAgent, time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		return false, fmt.Errorf("insert signup: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("insert signup: %w", err)
	}
	return n == 1, nil
}

// ListSignups returns every sign-up, oldest first.
func (s *Store) ListSignups(ctx context.Context) ([]Signup, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, contact, kind, created_at FROM signups ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list signups: %w", err)
	}
	defer rows.Close()

	var out []Signup
	for rows.Next() {
		var su Signup
		var created string
		if err := rows.Scan(&su.ID, &su.Contact, &su.Kind, &created); err != nil {
			return nil, fmt.Errorf("list signups: %w", err)
		}
		su.CreatedAt, err = time.Parse(time.RFC3339, created)
		if err != nil {
			return nil, fmt.Errorf("signup %d: bad created_at %q: %w", su.ID, created, err)
		}
		out = append(out, su)
	}
	return out, rows.Err()
}
