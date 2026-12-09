package store

// ProfileRow is the household's profile as stored: the JSON document internal/profile validates before it is
// written, and when it was last saved (RFC 3339, UTC).
//
// Table: profile
type ProfileRow struct {
	Doc       string
	UpdatedAt string
}
