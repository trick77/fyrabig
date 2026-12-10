package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// stamp is a time as the tables hold it.
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// NewAccount is what CreateAccount stores. Email is already lower-cased, the hashes are bcrypt, Doc is the profile
// the account starts with, already validated; empty for none.
type NewAccount struct {
	Email        string
	PasswordHash string
	RecoveryHash string
	Doc          string
}

// CreateAccount stores the account and the profile it brings, both or neither. ok is false when the email already
// has an account.
func (s *Store) CreateAccount(ctx context.Context, a NewAccount, now time.Time) (id int64, ok bool, err error) {
	// The write lock is taken at BEGIN (_txlock=immediate): no other registration gets between the check and the
	// insert, so the UNIQUE constraint is never what answers.
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback() }()
	var taken int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM account WHERE email = ?`, a.Email).Scan(&taken); err != nil {
		return 0, false, err
	}
	if taken > 0 {
		return 0, false, nil
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO account (email, password_hash, recovery_hash, created_at)
		VALUES (?, ?, ?, ?) RETURNING id`, a.Email, a.PasswordHash, a.RecoveryHash, stamp(now)).Scan(&id)
	if err != nil {
		return 0, false, err
	}
	if a.Doc != "" {
		if _, err = tx.ExecContext(ctx, `INSERT INTO profile (account_id, doc, revision, updated_at)
			VALUES (?, ?, 1, ?)`, id, a.Doc, stamp(now)); err != nil {
			return 0, false, err
		}
	}
	return id, true, tx.Commit()
}

const accountColumns = `id, email, password_hash, recovery_hash, session_epoch, created_at`

func scanAccount(row *sql.Row) (a AccountRow, ok bool, err error) {
	err = row.Scan(&a.ID, &a.Email, &a.PasswordHash, &a.RecoveryHash, &a.SessionEpoch, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return AccountRow{}, false, nil
	}
	return a, err == nil, err
}

// Account returns the account with that id; ok is false when there is none (any more).
func (s *Store) Account(ctx context.Context, id int64) (AccountRow, bool, error) {
	return scanAccount(s.DB.QueryRowContext(ctx, `SELECT `+accountColumns+` FROM account WHERE id = ?`, id))
}

// AccountByEmail returns the account that signs in with email (lower-cased).
func (s *Store) AccountByEmail(ctx context.Context, email string) (AccountRow, bool, error) {
	return scanAccount(s.DB.QueryRowContext(ctx, `SELECT `+accountColumns+` FROM account WHERE email = ?`, email))
}

// SetPassword replaces the account's password hash; the recovery hash stands. Every session issued so far ends with
// it; the new epoch is returned for the one that goes on. ok is false when the account is at another epoch than
// from: a second change got in between.
func (s *Store) SetPassword(ctx context.Context, id, from int64, passwordHash string) (epoch int64, ok bool, err error) {
	return newEpoch(s.DB.QueryRowContext(ctx, `UPDATE account SET password_hash = ?, session_epoch = session_epoch + 1
		WHERE id = ? AND session_epoch = ? RETURNING session_epoch`, passwordHash, id, from))
}

// Redeem spends the recovery code whose hash is spent: it replaces the password hash and the recovery hash, and ends
// every session issued so far. ok is false when the account holds another recovery hash by now: the code was spent
// or replaced in between. The epoch is no condition: sessions ending meanwhile leave the code as good as it was.
func (s *Store) Redeem(ctx context.Context, id int64, spent, passwordHash, recoveryHash string) (epoch int64, ok bool, err error) {
	return newEpoch(s.DB.QueryRowContext(ctx, `UPDATE account SET password_hash = ?, recovery_hash = ?,
			session_epoch = session_epoch + 1
		WHERE id = ? AND recovery_hash = ? RETURNING session_epoch`, passwordHash, recoveryHash, id, spent))
}

// newEpoch reads the epoch an update returns; ok is false when it matched no account.
func newEpoch(row *sql.Row) (epoch int64, ok bool, err error) {
	err = row.Scan(&epoch)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return epoch, err == nil, err
}

// SetRecovery replaces the account's recovery hash: the code before it is spent. The sessions go on. ok is false
// when the account is at another epoch than from: the password changed in between, and with it who may ask.
func (s *Store) SetRecovery(ctx context.Context, id, from int64, recoveryHash string) (bool, error) {
	res, err := s.DB.ExecContext(ctx, `UPDATE account SET recovery_hash = ? WHERE id = ? AND session_epoch = ?`,
		recoveryHash, id, from)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// EndSessions ends every session of the account issued so far, the asking one included. ok is false when the
// account is at another epoch than from: they ended already.
func (s *Store) EndSessions(ctx context.Context, id, from int64) (bool, error) {
	res, err := s.DB.ExecContext(ctx, `UPDATE account SET session_epoch = session_epoch + 1
		WHERE id = ? AND session_epoch = ?`, id, from)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// DeleteAccount removes the account and its profile.
func (s *Store) DeleteAccount(ctx context.Context, id int64) error {
	// The profile goes with it (ON DELETE CASCADE; the DSN turns foreign keys on).
	_, err := s.DB.ExecContext(ctx, `DELETE FROM account WHERE id = ?`, id)
	return err
}
