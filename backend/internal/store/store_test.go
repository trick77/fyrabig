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

func TestProfileRoundTrip(t *testing.T) {
	st := open(t)
	ctx := t.Context()
	if err := st.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.Profile(ctx); err != nil || ok {
		t.Fatalf("empty database: ok=%v err=%v, want no profile", ok, err)
	}
	at := time.Date(2026, 12, 9, 10, 0, 0, 0, time.FixedZone("CET", 3600))
	if err := st.SaveProfile(ctx, `{"language":"de"}`, at); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveProfile(ctx, `{"language":"fr"}`, at); err != nil {
		t.Fatal(err)
	}
	row, ok, err := st.Profile(ctx)
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v, want the saved profile", ok, err)
	}
	if row.Doc != `{"language":"fr"}` || row.UpdatedAt != "2026-12-09T09:00:00Z" {
		t.Fatalf("got %+v, want the second document and the time in UTC", row)
	}
	if err := st.DeleteProfile(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.Profile(ctx); err != nil || ok {
		t.Fatalf("after delete: ok=%v err=%v, want no profile", ok, err)
	}
	if err := st.DeleteProfile(ctx); err != nil {
		t.Fatalf("deleting nothing: %v", err)
	}
}

func TestOpenKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	st, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SaveProfile(t.Context(), `{}`, time.Now()); err != nil {
		t.Fatal(err)
	}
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
