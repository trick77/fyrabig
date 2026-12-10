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

var at = time.Date(2026, 12, 9, 10, 0, 0, 0, time.FixedZone("CET", 3600))

// account registers email without a profile and returns its id.
func account(t *testing.T, st *Store, email string) int64 {
	t.Helper()
	id, ok, err := st.CreateAccount(t.Context(), NewAccount{Email: email, PasswordHash: "p", RecoveryHash: "r"}, at)
	if err != nil || !ok {
		t.Fatalf("create %s: ok=%v err=%v", email, ok, err)
	}
	return id
}

// save stores doc from revision from and fails the test unless the store answers rev and ok.
func save(t *testing.T, st *Store, id int64, doc string, from, rev int64, ok bool) {
	t.Helper()
	gotRev, gotOK, err := st.SaveProfile(t.Context(), id, doc, from, at)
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
	id := account(t, st, "jan@example.com")
	if _, ok, err := st.Profile(ctx, id); err != nil || ok {
		t.Fatalf("new account: ok=%v err=%v, want no profile", ok, err)
	}
	save(t, st, id, `{"language":"de"}`, 0, 1, true)
	save(t, st, id, `{"language":"fr"}`, 1, 2, true)
	row, ok, err := st.Profile(ctx, id)
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v, want the saved profile", ok, err)
	}
	if row.Doc != `{"language":"fr"}` || row.Revision != 2 || row.UpdatedAt != "2026-12-09T09:00:00Z" {
		t.Fatalf("got %+v, want the second document at revision 2 and the time in UTC", row)
	}
	rev, err := st.DeleteProfile(ctx, id, time.Now())
	if err != nil || rev != 3 {
		t.Fatalf("delete: rev=%d err=%v, want the count to go on at 3", rev, err)
	}
	row, ok, err = st.Profile(ctx, id)
	if err != nil || !ok || row.Doc != EmptyDoc || row.Revision != 3 {
		t.Fatalf("after delete: %+v ok=%v err=%v, want the empty document at revision 3", row, ok, err)
	}
}

func TestProfilesAreApart(t *testing.T) {
	st := open(t)
	ctx := t.Context()
	jan, eva := account(t, st, "jan@example.com"), account(t, st, "eva@example.com")
	save(t, st, jan, `{"n":"jan"}`, 0, 1, true)
	// Eva's first save starts from nothing, whatever Jan stored.
	save(t, st, eva, `{"n":"stale"}`, 1, 0, false)
	save(t, st, eva, `{"n":"eva"}`, 0, 1, true)
	if _, err := st.DeleteProfile(ctx, eva, at); err != nil {
		t.Fatal(err)
	}
	row, ok, err := st.Profile(ctx, jan)
	if err != nil || !ok || row.Doc != `{"n":"jan"}` || row.Revision != 1 {
		t.Fatalf("jan: %+v ok=%v err=%v, want his own untouched", row, ok, err)
	}
}

func TestDeleteNothing(t *testing.T) {
	st := open(t)
	id := account(t, st, "jan@example.com")
	if rev, err := st.DeleteProfile(t.Context(), id, time.Now()); err != nil || rev != 0 {
		t.Fatalf("rev=%d err=%v, want 0 and no error", rev, err)
	}
	if _, ok, err := st.Profile(t.Context(), id); err != nil || ok {
		t.Fatalf("ok=%v err=%v, want still no profile", ok, err)
	}
}

func TestSaveRefusesAnOlderCopy(t *testing.T) {
	st := open(t)
	id := account(t, st, "jan@example.com")
	// Nothing stored: only a save that knows so goes in.
	save(t, st, id, `{"n":"stale"}`, 3, 0, false)
	save(t, st, id, `{"n":1}`, 0, 1, true)
	save(t, st, id, `{"n":2}`, 1, 2, true)
	// A copy loaded before the second save, and one that believes nothing is stored.
	save(t, st, id, `{"n":"stale"}`, 1, 0, false)
	save(t, st, id, `{"n":"stale"}`, 0, 0, false)
	row, _, err := st.Profile(t.Context(), id)
	if err != nil || row.Doc != `{"n":2}` || row.Revision != 2 {
		t.Fatalf("got %+v err=%v, want the second save untouched", row, err)
	}
	// Starting over does not start the count over: two saves later the row would be back at revision 2, and the
	// copy from before, still holding 2, would pass for current.
	if _, err := st.DeleteProfile(t.Context(), id, time.Now()); err != nil {
		t.Fatal(err)
	}
	save(t, st, id, `{"n":"new"}`, 3, 4, true)
	save(t, st, id, `{"n":"new"}`, 4, 5, true)
	save(t, st, id, `{"n":"stale"}`, 2, 0, false)
	save(t, st, id, `{"n":"stale"}`, 0, 0, false)
}

func TestCreateAccount(t *testing.T) {
	st := open(t)
	ctx := t.Context()
	id, ok, err := st.CreateAccount(ctx, NewAccount{Email: "jan@example.com", PasswordHash: "p1", RecoveryHash: "r1",
		Doc: `{"language":"de"}`}, at)
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	// The profile it brought is its first save.
	row, ok, err := st.Profile(ctx, id)
	if err != nil || !ok || row.Doc != `{"language":"de"}` || row.Revision != 1 {
		t.Fatalf("profile: %+v ok=%v err=%v", row, ok, err)
	}
	a, ok, err := st.AccountByEmail(ctx, "jan@example.com")
	if err != nil || !ok || a.ID != id || a.PasswordHash != "p1" || a.RecoveryHash != "r1" || a.SessionEpoch != 0 ||
		a.CreatedAt != "2026-12-09T09:00:00Z" {
		t.Fatalf("by email: %+v ok=%v err=%v", a, ok, err)
	}
	if b, ok, err := st.Account(ctx, id); err != nil || !ok || b != a {
		t.Fatalf("by id: %+v ok=%v err=%v", b, ok, err)
	}
	// The same email again: refused, and nothing of the second try is stored.
	_, ok, err = st.CreateAccount(ctx, NewAccount{Email: "jan@example.com", PasswordHash: "p2", RecoveryHash: "r2",
		Doc: `{"language":"fr"}`}, at)
	if err != nil || ok {
		t.Fatalf("taken: ok=%v err=%v, want refused", ok, err)
	}
	if a, _, _ := st.AccountByEmail(ctx, "jan@example.com"); a.PasswordHash != "p1" {
		t.Fatalf("the first account's password was replaced: %+v", a)
	}
	if _, ok, err := st.AccountByEmail(ctx, "nobody@example.com"); err != nil || ok {
		t.Fatalf("unknown: ok=%v err=%v", ok, err)
	}
}

func TestSetPassword(t *testing.T) {
	st := open(t)
	ctx := t.Context()
	id := account(t, st, "jan@example.com")
	// A changed password keeps the recovery hash and ends the sessions.
	epoch, ok, err := st.SetPassword(ctx, id, 0, "p2")
	if err != nil || !ok || epoch != 1 {
		t.Fatalf("change: epoch=%d ok=%v err=%v", epoch, ok, err)
	}
	if a, _, _ := st.Account(ctx, id); a.PasswordHash != "p2" || a.RecoveryHash != "r" || a.SessionEpoch != 1 {
		t.Fatalf("after change: %+v", a)
	}
	// One that started from before that change does nothing.
	if _, ok, err = st.SetPassword(ctx, id, 0, "p3"); err != nil || ok {
		t.Fatalf("stale: ok=%v err=%v, want refused", ok, err)
	}
	if a, _, _ := st.Account(ctx, id); a.PasswordHash != "p2" {
		t.Fatalf("a stale change went through: %+v", a)
	}
}

func TestRedeem(t *testing.T) {
	st := open(t)
	ctx := t.Context()
	id := account(t, st, "jan@example.com")
	// Sessions that ended meanwhile leave the code as good as it was.
	if ok, err := st.EndSessions(ctx, id, 0); err != nil || !ok {
		t.Fatalf("end sessions: ok=%v err=%v", ok, err)
	}
	epoch, ok, err := st.Redeem(ctx, id, "r", "p2", "r2")
	if err != nil || !ok || epoch != 2 {
		t.Fatalf("redeem: epoch=%d ok=%v err=%v", epoch, ok, err)
	}
	if a, _, _ := st.Account(ctx, id); a.PasswordHash != "p2" || a.RecoveryHash != "r2" {
		t.Fatalf("after: %+v", a)
	}
	// A code is spent once.
	if _, ok, err = st.Redeem(ctx, id, "r", "p3", "r3"); err != nil || ok {
		t.Fatalf("spent: ok=%v err=%v, want refused", ok, err)
	}
	// And one replaced in between is as spent.
	if ok, err := st.SetRecovery(ctx, id, 2, "r4"); err != nil || !ok {
		t.Fatalf("set recovery: ok=%v err=%v", ok, err)
	}
	if _, ok, err = st.Redeem(ctx, id, "r2", "p3", "r3"); err != nil || ok {
		t.Fatalf("replaced: ok=%v err=%v, want refused", ok, err)
	}
	if a, _, _ := st.Account(ctx, id); a.PasswordHash != "p2" || a.RecoveryHash != "r4" {
		t.Fatalf("a spent code went through: %+v", a)
	}
}

func TestSetRecovery(t *testing.T) {
	st := open(t)
	ctx := t.Context()
	id := account(t, st, "jan@example.com")
	if ok, err := st.SetRecovery(ctx, id, 0, "r2"); err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	// The code alone is new: password and sessions stand.
	if a, _, _ := st.Account(ctx, id); a.RecoveryHash != "r2" || a.PasswordHash != "p" || a.SessionEpoch != 0 {
		t.Fatalf("after: %+v", a)
	}
	// From a session the password change ended, or for an account that is gone: nothing.
	if ok, err := st.SetRecovery(ctx, id, 1, "r3"); err != nil || ok {
		t.Fatalf("stale: ok=%v err=%v, want refused", ok, err)
	}
	if ok, err := st.SetRecovery(ctx, id+7, 0, "r3"); err != nil || ok {
		t.Fatalf("no such account: ok=%v err=%v, want refused", ok, err)
	}
	if a, _, _ := st.Account(ctx, id); a.RecoveryHash != "r2" {
		t.Fatalf("a refused change went through: %+v", a)
	}
}

func TestEndSessions(t *testing.T) {
	st := open(t)
	ctx := t.Context()
	jan, eva := account(t, st, "jan@example.com"), account(t, st, "eva@example.com")
	if ok, err := st.EndSessions(ctx, jan, 0); err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	// The epoch alone moved, and only Jan's.
	if a, _, _ := st.Account(ctx, jan); a.SessionEpoch != 1 || a.PasswordHash != "p" || a.RecoveryHash != "r" {
		t.Fatalf("jan after: %+v", a)
	}
	if a, _, _ := st.Account(ctx, eva); a.SessionEpoch != 0 {
		t.Fatalf("eva after: %+v", a)
	}
	// A second browser asking from the epoch that just ended: they are ended already.
	if ok, err := st.EndSessions(ctx, jan, 0); err != nil || ok {
		t.Fatalf("stale: ok=%v err=%v, want refused", ok, err)
	}
	if a, _, _ := st.Account(ctx, jan); a.SessionEpoch != 1 {
		t.Fatalf("counted twice: %+v", a)
	}
}

func TestDeleteAccount(t *testing.T) {
	st := open(t)
	ctx := t.Context()
	jan, eva := account(t, st, "jan@example.com"), account(t, st, "eva@example.com")
	save(t, st, jan, `{"n":"jan"}`, 0, 1, true)
	save(t, st, eva, `{"n":"eva"}`, 0, 1, true)
	if err := st.DeleteAccount(ctx, jan); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.Account(ctx, jan); err != nil || ok {
		t.Fatalf("account: ok=%v err=%v, want gone", ok, err)
	}
	if _, ok, err := st.Profile(ctx, jan); err != nil || ok {
		t.Fatalf("profile: ok=%v err=%v, want gone with the account", ok, err)
	}
	if _, ok, _ := st.Profile(ctx, eva); !ok {
		t.Fatal("eva's profile went with jan's account")
	}
	// The email is free again, the id is not given out a second time.
	if again := account(t, st, "jan@example.com"); again == jan || again == eva {
		t.Fatalf("id %d was reused", again)
	}
}

func TestOpenKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	st, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	id := account(t, st, "jan@example.com")
	save(t, st, id, `{}`, 0, 1, true)
	_ = st.Close()
	st, err = Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if _, ok, err := st.Profile(t.Context(), id); err != nil || !ok {
		t.Fatalf("reopened: ok=%v err=%v, want the profile kept", ok, err)
	}
}

func TestOpenFailsOnUnusablePath(t *testing.T) {
	if _, err := Open(t.Context(), filepath.Join(t.TempDir(), "missing", "dir", FileName)); err == nil {
		t.Fatal("want an error for a directory that does not exist")
	}
}

func TestFailsOnClosedDatabase(t *testing.T) {
	st := open(t)
	_ = st.Close()
	ctx := t.Context()
	if _, _, err := st.SaveProfile(ctx, 1, `{}`, 0, time.Now()); err == nil {
		t.Error("save: want an error from a closed database")
	}
	if _, _, err := st.CreateAccount(ctx, NewAccount{Email: "jan@example.com"}, at); err == nil {
		t.Error("create: want an error from a closed database")
	}
	if _, _, err := st.SetPassword(ctx, 1, 0, "p"); err == nil {
		t.Error("set password: want an error from a closed database")
	}
	if _, _, err := st.Redeem(ctx, 1, "r", "p", "r2"); err == nil {
		t.Error("redeem: want an error from a closed database")
	}
	if _, err := st.SetRecovery(ctx, 1, 0, "r"); err == nil {
		t.Error("set recovery: want an error from a closed database")
	}
	if _, err := st.EndSessions(ctx, 1, 0); err == nil {
		t.Error("end sessions: want an error from a closed database")
	}
	if err := st.DeleteAccount(ctx, 1); err == nil {
		t.Error("delete: want an error from a closed database")
	}
}
