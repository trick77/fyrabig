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

// Profile returns the account's stored profile; ok is false when none was saved yet. One started over is stored:
// EmptyDoc at the revision that followed.
func (s *Store) Profile(ctx context.Context, account int64) (row ProfileRow, ok bool, err error) {
	err = s.DB.QueryRowContext(ctx, `SELECT doc, revision, updated_at FROM profile WHERE account_id = ?`, account).
		Scan(&row.Doc, &row.Revision, &row.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ProfileRow{}, false, nil
	}
	return row, err == nil, err
}

// SaveProfile stores doc as the account's profile if the one there is still at revision from (0: none stored), and
// returns the new revision. ok is false when it is not: someone else saved in between, and nothing was written.
func (s *Store) SaveProfile(ctx context.Context, account int64, doc string, from int64, now time.Time) (rev int64, ok bool, err error) {
	// The transaction takes the write lock at BEGIN (_txlock=immediate): no other save gets between the check and
	// the write.
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback() }()
	var stored int64
	err = tx.QueryRowContext(ctx, `SELECT revision FROM profile WHERE account_id = ?`, account).Scan(&stored)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, false, err
	}
	if stored != from {
		return 0, false, nil
	}
	rev = stored + 1
	if _, err = tx.ExecContext(ctx, `INSERT INTO profile (account_id, doc, revision, updated_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (account_id) DO UPDATE SET doc = excluded.doc, revision = excluded.revision,
			updated_at = excluded.updated_at`, account, doc, rev, stamp(now)); err != nil {
		return 0, false, err
	}
	return rev, true, tx.Commit()
}

// EmptyDoc is the document of a profile started over.
const EmptyDoc = `{}`

// DeleteProfile empties the account's profile and returns its new revision, 0 when none was stored. The row stays
// and its revision goes on counting: starting again at 0 would climb back to a number a browser with a copy from
// before still holds, and its save would then pass for current.
func (s *Store) DeleteProfile(ctx context.Context, account int64, now time.Time) (rev int64, err error) {
	err = s.DB.QueryRowContext(ctx, `UPDATE profile SET doc = ?, revision = revision + 1, updated_at = ?
		WHERE account_id = ? RETURNING revision`, EmptyDoc, stamp(now), account).Scan(&rev)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return rev, err
}
