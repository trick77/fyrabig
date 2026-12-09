package store

import (
	"path/filepath"
	"testing"
	"time"
)

func open(t *testing.T) *Store {
	t.Helper()
	st, err := Open(t.Context(), filepath.Join(t.TempDir(), FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

// save stores doc from revision from and fails the test unless the store answers rev and ok.
func save(t *testing.T, st *Store, doc string, from, rev int64, ok bool) {
	t.Helper()
	at := time.Date(2026, 12, 9, 10, 0, 0, 0, time.FixedZone("CET", 3600))
	gotRev, gotOK, err := st.SaveProfile(t.Context(), doc, from, at)
	if err != nil || gotOK != ok || gotRev != rev {
		t.Fatalf("save %s from %d: rev=%d ok=%v err=%v, want rev=%d ok=%v", doc, from, gotRev, gotOK, err, rev, ok)
	}
}

func TestProfileRoundTrip(t *testing.T) {
	st := open(t)
	ctx := t.Context()
	if err := st.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.Profile(ctx); err != nil || ok {
		t.Fatalf("empty database: ok=%v err=%v, want no profile", ok, err)
	}
	save(t, st, `{"language":"de"}`, 0, 1, true)
	save(t, st, `{"language":"fr"}`, 1, 2, true)
	row, ok, err := st.Profile(ctx)
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v, want the saved profile", ok, err)
	}
	if row.Doc != `{"language":"fr"}` || row.Revision != 2 || row.UpdatedAt != "2026-12-09T09:00:00Z" {
		t.Fatalf("got %+v, want the second document at revision 2 and the time in UTC", row)
	}
	rev, err := st.DeleteProfile(ctx, time.Now())
	if err != nil || rev != 3 {
		t.Fatalf("delete: rev=%d err=%v, want the count to go on at 3", rev, err)
	}
	row, ok, err = st.Profile(ctx)
	if err != nil || !ok || row.Doc != EmptyDoc || row.Revision != 3 {
		t.Fatalf("after delete: %+v ok=%v err=%v, want the empty document at revision 3", row, ok, err)
	}
}

func TestDeleteNothing(t *testing.T) {
	st := open(t)
	if rev, err := st.DeleteProfile(t.Context(), time.Now()); err != nil || rev != 0 {
		t.Fatalf("rev=%d err=%v, want 0 and no error", rev, err)
	}
	if _, ok, err := st.Profile(t.Context()); err != nil || ok {
		t.Fatalf("ok=%v err=%v, want still no profile", ok, err)
	}
}

func TestSaveRefusesAnOlderCopy(t *testing.T) {
	st := open(t)
	// Nothing stored: only a save that knows so goes in.
	save(t, st, `{"n":"stale"}`, 3, 0, false)
	save(t, st, `{"n":1}`, 0, 1, true)
	save(t, st, `{"n":2}`, 1, 2, true)
	// A copy loaded before the second save, and one that believes nothing is stored.
	save(t, st, `{"n":"stale"}`, 1, 0, false)
	save(t, st, `{"n":"stale"}`, 0, 0, false)
	row, _, err := st.Profile(t.Context())
	if err != nil || row.Doc != `{"n":2}` || row.Revision != 2 {
		t.Fatalf("got %+v err=%v, want the second save untouched", row, err)
	}
	// Starting over does not start the count over: two saves later the row would be back at revision 2, and the
	// copy from before, still holding 2, would pass for current.
	if _, err := st.DeleteProfile(t.Context(), time.Now()); err != nil {
		t.Fatal(err)
	}
	save(t, st, `{"n":"new"}`, 3, 4, true)
	save(t, st, `{"n":"new"}`, 4, 5, true)
	save(t, st, `{"n":"stale"}`, 2, 0, false)
	save(t, st, `{"n":"stale"}`, 0, 0, false)
}

func TestOpenKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	st, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	save(t, st, `{}`, 0, 1, true)
	_ = st.Close()
	st, err = Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if _, ok, err := st.Profile(t.Context()); err != nil || !ok {
		t.Fatalf("reopened: ok=%v err=%v, want the profile kept", ok, err)
	}
}

func TestOpenFailsOnUnusablePath(t *testing.T) {
	if _, err := Open(t.Context(), filepath.Join(t.TempDir(), "missing", "dir", FileName)); err == nil {
		t.Fatal("want an error for a directory that does not exist")
	}
}

func TestSaveFailsOnClosedDatabase(t *testing.T) {
	st := open(t)
	_ = st.Close()
	if _, _, err := st.SaveProfile(t.Context(), `{}`, 0, time.Now()); err == nil {
		t.Fatal("want an error from a closed database")
	}
}
