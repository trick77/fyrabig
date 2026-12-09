// Package store opens the SQLite database (ncruces driver, no cgo), applies the embedded migrations and holds the
// household's profile.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/trick77/ship/kit/migrate"
	"github.com/trick77/ship/kit/sqlitex"

	// registers the "sqlite3" database/sql driver; the SQLite build comes with it.
	_ "github.com/ncruces/go-sqlite3/driver"
)

// FileName is the database's file in the data directory. Never the product's name: a rename would start a
// deployment on an empty database next to its data.
const FileName = "app.db"

//go:embed migrations/*.sql
var migrationsFS embed.FS

// migrations is the embedded migrations directory, files at its root as kit's runner reads them.
func migrations() fs.FS {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic(err) // embedded at build time; a programmer error
	}
	return sub
}

// Store is the database.
type Store struct {
	DB *sql.DB
}

// Open opens (creating if needed) the database at path, applies pending migrations and returns the store.
func Open(ctx context.Context, path string) (*Store, error) {
	// Migrations run on a pool of their own, closed before the app's opens: a failed no-transaction file must not
	// hand its connection state to the app.
	mdb, err := sql.Open("sqlite3", dsn(path))
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	_, err = migrate.Up(ctx, mdb, migrations(), migrate.Options{Dialect: migrate.SQLite})
	_ = mdb.Close()
	if err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	db, err := sql.Open("sqlite3", dsn(path))
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	return &Store{DB: db}, nil
}

// Close closes the pool.
func (s *Store) Close() error { return s.DB.Close() }

// Ping is the readiness check.
func (s *Store) Ping(ctx context.Context) error { return s.DB.PingContext(ctx) }

// dsn is kit's DSN plus _txlock=immediate (a write transaction takes the lock at BEGIN, so writers queue on the busy
// timeout instead of failing on upgrade) and temp_store in memory: the container's root is read-only.
func dsn(path string) string {
	return sqlitex.DSN(path, "_pragma=temp_store(memory)", "_txlock=immediate")
}

// Profile returns the stored profile; ok is false when none was saved yet.
func (s *Store) Profile(ctx context.Context) (row ProfileRow, ok bool, err error) {
	err = s.DB.QueryRowContext(ctx, `SELECT doc, updated_at FROM profile WHERE id = 1`).Scan(&row.Doc, &row.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ProfileRow{}, false, nil
	}
	return row, err == nil, err
}

// SaveProfile stores doc as the profile, replacing the one there.
func (s *Store) SaveProfile(ctx context.Context, doc string, now time.Time) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO profile (id, doc, updated_at) VALUES (1, ?, ?)
		ON CONFLICT (id) DO UPDATE SET doc = excluded.doc, updated_at = excluded.updated_at`,
		doc, now.UTC().Format(time.RFC3339))
	return err
}

// DeleteProfile removes the profile; none there is not an error.
func (s *Store) DeleteProfile(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM profile WHERE id = 1`)
	return err
}
