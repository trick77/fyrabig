package store

// ProfileRow is the household's profile as stored: the JSON document internal/profile validates before it is
// written, how many times it was saved, and when last (RFC 3339, UTC).
//
// Table: profile
type ProfileRow struct {
	Doc       string
	Revision  int64
	UpdatedAt string
}
