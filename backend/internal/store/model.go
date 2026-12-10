package store

// AccountRow is who may sign in: one partner of a household. Email is the sign-in name, lower-cased; PasswordHash
// and RecoveryHash are bcrypt; SessionEpoch is the count a session cookie must carry to be valid.
//
// Table: account
type AccountRow struct {
	ID           int64
	Email        string
	PasswordHash string
	RecoveryHash string
	SessionEpoch int64
	CreatedAt    string
}

// ProfileRow is an account's profile as stored: the JSON document internal/profile validates before it is
// written, how many times it was saved, and when last (RFC 3339, UTC).
//
// Table: profile
type ProfileRow struct {
	Doc       string
	Revision  int64
	UpdatedAt string
}
