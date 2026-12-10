package account

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/trick77/ship/kit/ratelimit"
	"golang.org/x/crypto/bcrypt"

	"github.com/trick77/fyrabig/backend/internal/store"
)

const (
	janMail = "jan@example.com"
	janPass = "correct horse"
)

// browser is one browser: it keeps the session cookie between requests, as the fetch of the UI does.
type browser struct {
	t      *testing.T
	h      http.Handler
	host   string
	cookie *http.Cookie
}

func (b *browser) do(method, path, body string) *httptest.ResponseRecorder {
	b.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if b.host != "" {
		r.Host = b.host
	}
	if b.cookie != nil {
		r.AddCookie(b.cookie)
	}
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	for _, c := range w.Result().Cookies() {
		if c.Name != cookieName {
			b.t.Fatalf("unexpected cookie %q", c.Name)
		}
		b.cookie = c
		if c.MaxAge < 0 {
			b.cookie = nil
		}
	}
	return w
}

// session asks who the browser is signed in as.
func (b *browser) session() Session {
	b.t.Helper()
	w := b.do(http.MethodGet, "/api/session", "")
	var s Session
	if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil || w.Code != http.StatusOK {
		b.t.Fatalf("session: status=%d body=%s err=%v", w.Code, w.Body, err)
	}
	return s
}

// recovery reads the code an answer shows.
func recovery(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var rec Recovery
	if err := json.Unmarshal(w.Body.Bytes(), &rec); err != nil || rec.Recovery == "" {
		t.Fatalf("status=%d body=%s err=%v, want a recovery code", w.Code, w.Body, err)
	}
	return rec.Recovery
}

type rig struct {
	t     *testing.T
	h     http.Handler
	store *store.Store
}

// guarded is what stands behind the sign-in in these tests: it answers the account it was let through as.
const guarded = "/api/whoami"

func newRig(t *testing.T, change func(*Options)) *rig {
	t.Helper()
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), store.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	o := Options{
		Store: st,
		Key:   []byte("0123456789abcdef0123456789abcdef"),
		Open:  true,
		Document: func(raw json.RawMessage) (string, error) {
			if !json.Valid(raw) || strings.Contains(string(raw), "bad") {
				return "", errors.New("malformed profile")
			}
			return string(raw), nil
		},
		// No spacing to speak of, no cap: what these tests are about is not the throttle.
		Attempts: ratelimit.NewThrottle(time.Nanosecond, time.Minute),
		Signups:  ratelimit.New(ratelimit.Options{Rate: 1000, Burst: 1000}),
		Hash: func(secret string) (string, error) {
			h, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.MinCost)
			return string(h), err
		},
		Now: func() time.Time { return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC) },
	}
	if change != nil {
		change(&o)
	}
	api, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	api.Register(mux)
	mux.Handle("GET "+guarded, api.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := ID(r.Context())
		_, _ = fmt.Fprint(w, id)
	})))
	return &rig{t: t, h: mux, store: st}
}

func (g *rig) browser() *browser { return &browser{t: g.t, h: g.h} }

// registered is a browser that just opened Jan's account, and the recovery code it was shown.
func (g *rig) registered() (*browser, string) {
	g.t.Helper()
	b := g.browser()
	w := b.do(http.MethodPost, "/api/account", creds(janMail, janPass, `{"language":"de"}`))
	if w.Code != http.StatusCreated {
		g.t.Fatalf("register: status=%d body=%s", w.Code, w.Body)
	}
	return b, recovery(g.t, w)
}

func creds(email, password, profile string) string {
	if profile == "" {
		profile = "null"
	}
	return fmt.Sprintf(`{"email":%q,"password":%q,"profile":%s}`, email, password, profile)
}

func signIn(b *browser, email, password string) *httptest.ResponseRecorder {
	return b.do(http.MethodPost, "/api/session", fmt.Sprintf(`{"email":%q,"password":%q}`, email, password))
}

var codeShape = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{5}(-[0-9A-HJKMNP-TV-Z]{5}){3}$`)

func TestRegister(t *testing.T) {
	g := newRig(t, nil)
	fresh := g.browser()
	if s := fresh.session(); s.SignedIn || s.Email != "" || !s.Registration {
		t.Fatalf("before: %+v", s)
	}
	b, code := g.registered()
	if !codeShape.MatchString(code) {
		t.Errorf("code %q, want four groups of five", code)
	}
	if s := b.session(); !s.SignedIn || s.Email != janMail {
		t.Errorf("after: %+v, want signed in as jan", s)
	}
	// httptest's requests are for example.com: a name of the server's, so the cookie is for TLS only.
	if c := b.cookie; c == nil || !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Errorf("cookie %+v, want Secure, HttpOnly, Lax", c)
	}
	acc, ok, err := g.store.AccountByEmail(t.Context(), janMail)
	if err != nil || !ok || acc.CreatedAt != "2026-12-10T09:00:00Z" {
		t.Fatalf("stored: %+v ok=%v err=%v", acc, ok, err)
	}
	// Neither secret is stored as it was sent.
	if strings.Contains(acc.PasswordHash, janPass) || strings.Contains(acc.RecoveryHash, code) ||
		!strings.HasPrefix(acc.PasswordHash, "$2") || !strings.HasPrefix(acc.RecoveryHash, "$2") {
		t.Errorf("hashes: %+v", acc)
	}
	row, ok, err := g.store.Profile(t.Context(), acc.ID)
	if err != nil || !ok || row.Doc != `{"language":"de"}` || row.Revision != 1 {
		t.Errorf("profile: %+v ok=%v err=%v, want the one the registration brought", row, ok, err)
	}
	if w := b.do(http.MethodGet, guarded, ""); w.Code != http.StatusOK || w.Body.String() != fmt.Sprint(acc.ID) {
		t.Errorf("guarded: status=%d body=%s", w.Code, w.Body)
	}
	if w := fresh.do(http.MethodGet, guarded, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("guarded without a session: status=%d, want 401", w.Code)
	}
}

func TestRegisterOnThisMachine(t *testing.T) {
	g := newRig(t, nil)
	b := g.browser()
	b.host = "127.0.0.1:8080"
	if w := b.do(http.MethodPost, "/api/account", creds(janMail, janPass, "")); w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body)
	}
	// Plain HTTP on loopback: a Secure cookie would not come back.
	if b.cookie == nil || b.cookie.Secure {
		t.Errorf("cookie %+v, want one without Secure", b.cookie)
	}
	if s := b.session(); !s.SignedIn {
		t.Error("not signed in after registering")
	}
	// No profile brought, none stored.
	acc, _, _ := g.store.AccountByEmail(t.Context(), janMail)
	if _, ok, _ := g.store.Profile(t.Context(), acc.ID); ok {
		t.Error("a profile was stored for a registration without one")
	}
}

func TestRegisterRefuses(t *testing.T) {
	g := newRig(t, nil)
	g.registered()
	b := g.browser()
	for name, c := range map[string]struct {
		body   string
		status int
	}{
		"no address":       {creds("jan", janPass, ""), http.StatusBadRequest},
		"no domain":        {creds("jan@localhost", janPass, ""), http.StatusBadRequest},
		"with a name":      {creds("Jan <eva@example.com>", janPass, ""), http.StatusBadRequest},
		"short password":   {creds("eva@example.com", "too short", ""), http.StatusBadRequest},
		"long password":    {creds("eva@example.com", strings.Repeat("x", 73), ""), http.StatusBadRequest},
		"bad profile":      {creds("eva@example.com", janPass, `{"bad":1}`), http.StatusUnprocessableEntity},
		"not json":         {`{"email":`, http.StatusBadRequest},
		"taken":            {creds(janMail, "another password", ""), http.StatusConflict},
		"taken, respelled": {creds("  JAN@Example.COM ", "another password", ""), http.StatusConflict},
	} {
		w := b.do(http.MethodPost, "/api/account", c.body)
		if w.Code != c.status {
			t.Errorf("%s: status=%d body=%s, want %d", name, w.Code, w.Body, c.status)
		}
		if b.cookie != nil {
			t.Fatalf("%s: a refused registration signed in", name)
		}
	}
	if _, ok, _ := g.store.AccountByEmail(t.Context(), "eva@example.com"); ok {
		t.Error("a refused registration left an account")
	}
	// The first account is as it was.
	if w := signIn(g.browser(), janMail, janPass); w.Code != http.StatusOK {
		t.Errorf("jan after the refusals: status=%d", w.Code)
	}
}

func TestRegistrationClosed(t *testing.T) {
	g := newRig(t, func(o *Options) { o.Open = false })
	b := g.browser()
	if s := b.session(); s.Registration {
		t.Errorf("session %+v, want registration closed", s)
	}
	if w := b.do(http.MethodPost, "/api/account", creds(janMail, janPass, "")); w.Code != http.StatusForbidden {
		t.Errorf("status=%d, want 403", w.Code)
	}
	if _, ok, _ := g.store.AccountByEmail(t.Context(), janMail); ok {
		t.Error("an account was opened all the same")
	}
}

func TestRegistrationsAreMetered(t *testing.T) {
	g := newRig(t, func(o *Options) {
		// Two at once, and no more within the test: the clock stands still.
		o.Signups = ratelimit.New(ratelimit.Options{Rate: 0.001, Burst: 2, Now: o.Now})
	})
	b := g.browser()
	for i, want := range []int{
		http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusTooManyRequests,
	} {
		email := fmt.Sprintf("n%d@example.com", i)
		switch i {
		case 1:
			// A typo costs nothing.
			email = "nobody"
		case 2:
			// Asking whether an address has an account does.
			email = "n0@example.com"
		}
		w := b.do(http.MethodPost, "/api/account", creds(email, janPass, ""))
		if w.Code != want {
			t.Fatalf("registration %d: status=%d, want %d", i, w.Code, want)
		}
		if want == http.StatusTooManyRequests && w.Header().Get("Retry-After") == "" {
			t.Error("429 without Retry-After")
		}
	}
}

func TestSignIn(t *testing.T) {
	g := newRig(t, nil)
	g.registered()
	b := g.browser()
	// Whatever is wrong, the answer is the same.
	wrong := signIn(b, janMail, "not the password")
	unknown := signIn(b, "nobody@example.com", janPass)
	malformed := signIn(b, "nobody", janPass)
	for name, w := range map[string]*httptest.ResponseRecorder{"wrong": wrong, "unknown": unknown, "malformed": malformed} {
		if w.Code != http.StatusUnauthorized || w.Body.String() != wrong.Body.String() {
			t.Errorf("%s: status=%d body=%s, want the one 401", name, w.Code, w.Body)
		}
	}
	if b.cookie != nil || b.session().SignedIn {
		t.Fatal("a refused sign-in signed in")
	}
	// The address as someone types it.
	w := signIn(b, " Jan@Example.com", janPass)
	var s Session
	if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil || w.Code != http.StatusOK || !s.SignedIn || s.Email != janMail {
		t.Fatalf("status=%d body=%s", w.Code, w.Body)
	}
	if !b.session().SignedIn {
		t.Error("not signed in after signing in")
	}
	if w := b.do(http.MethodDelete, "/api/session", ""); w.Code != http.StatusNoContent || b.cookie != nil {
		t.Errorf("sign out: status=%d cookie=%v", w.Code, b.cookie)
	}
	if b.session().SignedIn {
		t.Error("still signed in after signing out")
	}
	if w := b.do(http.MethodPost, "/api/session", `{`); w.Code != http.StatusBadRequest {
		t.Errorf("not json: status=%d", w.Code)
	}
}

func TestSignInIsSpaced(t *testing.T) {
	g := newRig(t, func(o *Options) {
		// One try, and the next not before the test is over; nobody queues.
		o.Attempts = ratelimit.NewThrottle(time.Hour, 0)
	})
	b := g.browser()
	if w := signIn(b, janMail, "a first guess"); w.Code != http.StatusUnauthorized {
		t.Fatalf("first try: status=%d, want 401", w.Code)
	}
	// From the same address, at any account.
	w := signIn(b, "eva@example.com", "a second guess")
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Errorf("second try: status=%d Retry-After=%q, want 429", w.Code, w.Header().Get("Retry-After"))
	}
	// From another address, at the same account.
	r := httptest.NewRequest(http.MethodPost, "/api/session", strings.NewReader(`{"email":"jan@example.com","password":"x"}`))
	r.RemoteAddr = "203.0.113.9:4000"
	rec := httptest.NewRecorder()
	g.h.ServeHTTP(rec, r)
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("another address, the same account: status=%d, want 429", rec.Code)
	}
	// And at another account: its own turn.
	r = httptest.NewRequest(http.MethodPost, "/api/session", strings.NewReader(`{"email":"ida@example.com","password":"x"}`))
	r.RemoteAddr = "203.0.113.10:4000"
	rec = httptest.NewRecorder()
	g.h.ServeHTTP(rec, r)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("another address, another account: status=%d, want 401", rec.Code)
	}
}

func TestGuessesDoNotKeepTheOwnerFromTheAccount(t *testing.T) {
	g := newRig(t, func(o *Options) { o.Attempts = ratelimit.NewThrottle(time.Hour, 0) })
	b, _ := g.registered()
	// Someone else guesses at Jan's address: the sign-in's turn for it is taken for the hour.
	for i, want := range []int{http.StatusUnauthorized, http.StatusTooManyRequests} {
		r := httptest.NewRequest(http.MethodPost, "/api/session", strings.NewReader(`{"email":"jan@example.com","password":"x"}`))
		r.RemoteAddr = fmt.Sprintf("203.0.113.%d:4000", i+1)
		w := httptest.NewRecorder()
		g.h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("guess %d: status=%d, want %d", i, w.Code, want)
		}
	}
	// Jan, signed in, has a turn of his own.
	w := b.do(http.MethodPost, "/api/account/password", `{"current":"correct horse","password":"battery staple"}`)
	if w.Code != http.StatusNoContent {
		t.Errorf("change while the sign-in is flooded: status=%d body=%s, want 204", w.Code, w.Body)
	}
}

func TestBehindAProxyTheCookieIsSecure(t *testing.T) {
	g := newRig(t, func(o *Options) { o.TrustedProxies = 1 })
	b := g.browser()
	// A proxy that forwards to loopback without passing the Host on.
	b.host = "127.0.0.1:8080"
	if w := b.do(http.MethodPost, "/api/account", creds(janMail, janPass, "")); w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body)
	}
	if b.cookie == nil || !b.cookie.Secure {
		t.Errorf("cookie %+v, want Secure", b.cookie)
	}
}

func TestSessionsEnd(t *testing.T) {
	g := newRig(t, nil)
	b, _ := g.registered()
	good := *b.cookie

	// A cookie someone made up, or changed.
	for name, value := range map[string]string{
		"made up":  "eyJjbGFpbXMiOnsic3ViIjoiMS4wIn0sImV4cCI6OTk5OTk5OTk5OX0.c2lnbmF0dXJl",
		"cut":      good.Value[:len(good.Value)-2],
		"no parts": "session",
	} {
		forged := g.browser()
		forged.cookie = &http.Cookie{Name: cookieName, Value: value}
		if w := forged.do(http.MethodGet, guarded, ""); w.Code != http.StatusUnauthorized {
			t.Errorf("%s: status=%d, want 401", name, w.Code)
		}
	}

	// A second browser, signed in before the password changes.
	other := g.browser()
	if w := signIn(other, janMail, janPass); w.Code != http.StatusOK {
		t.Fatalf("second browser: status=%d", w.Code)
	}
	w := b.do(http.MethodPost, "/api/account/password", `{"current":"correct horse","password":"battery staple"}`)
	if w.Code != http.StatusNoContent {
		t.Fatalf("change: status=%d body=%s", w.Code, w.Body)
	}
	// The one that changed it goes on, on a new cookie; the other is out, and so is the old cookie.
	if b.cookie.Value == good.Value || b.do(http.MethodGet, guarded, "").Code != http.StatusOK {
		t.Error("the browser that changed the password was signed out")
	}
	if w := other.do(http.MethodGet, guarded, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("the other browser: status=%d, want 401", w.Code)
	}
	if other.session().SignedIn {
		t.Error("the other browser still reads as signed in")
	}
	stale := g.browser()
	stale.cookie = &good
	if w := stale.do(http.MethodGet, guarded, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("the cookie from before: status=%d, want 401", w.Code)
	}
	if w := signIn(g.browser(), janMail, janPass); w.Code != http.StatusUnauthorized {
		t.Errorf("the old password: status=%d, want 401", w.Code)
	}
	if w := signIn(g.browser(), janMail, "battery staple"); w.Code != http.StatusOK {
		t.Errorf("the new password: status=%d, want 200", w.Code)
	}
}

func TestPasswordRefuses(t *testing.T) {
	g := newRig(t, nil)
	b, _ := g.registered()
	before := b.cookie.Value
	for name, c := range map[string]struct {
		body   string
		status int
	}{
		// 403, not 401: the session is fine.
		"wrong current": {`{"current":"not the password","password":"battery staple"}`, http.StatusForbidden},
		"too short":     {`{"current":"correct horse","password":"short"}`, http.StatusBadRequest},
		"not json":      {`{`, http.StatusBadRequest},
	} {
		if w := b.do(http.MethodPost, "/api/account/password", c.body); w.Code != c.status {
			t.Errorf("%s: status=%d body=%s, want %d", name, w.Code, w.Body, c.status)
		}
	}
	if b.cookie.Value != before || signIn(g.browser(), janMail, janPass).Code != http.StatusOK {
		t.Error("a refused change changed something")
	}
	if w := g.browser().do(http.MethodPost, "/api/account/password", `{"current":"correct horse","password":"battery staple"}`); w.Code != http.StatusUnauthorized {
		t.Errorf("not signed in: status=%d, want 401", w.Code)
	}
}

func TestRecover(t *testing.T) {
	g := newRig(t, nil)
	old, code := g.registered()
	b := g.browser()
	body := func(email, code, password string) string {
		return fmt.Sprintf(`{"email":%q,"code":%q,"password":%q}`, email, code, password)
	}
	for name, c := range map[string]struct {
		body   string
		status int
	}{
		"wrong code":    {body(janMail, "00000-00000-00000-00000", "battery staple"), http.StatusUnauthorized},
		"no code":       {body(janMail, "", "battery staple"), http.StatusUnauthorized},
		"the password":  {body(janMail, janPass, "battery staple"), http.StatusUnauthorized},
		"unknown email": {body("nobody@example.com", code, "battery staple"), http.StatusUnauthorized},
		"weak password": {body(janMail, code, "short"), http.StatusBadRequest},
		"not json":      {`{`, http.StatusBadRequest},
	} {
		if w := b.do(http.MethodPost, "/api/account/recover", c.body); w.Code != c.status || b.cookie != nil {
			t.Errorf("%s: status=%d body=%s cookie=%v, want %d and no session", name, w.Code, w.Body, b.cookie, c.status)
		}
	}
	// As someone types it off paper: lower case, spaces, an O for the zero it looks like.
	typed := strings.ReplaceAll(strings.ToLower(strings.ReplaceAll(code, "-", " ")), "0", "o")
	w := b.do(http.MethodPost, "/api/account/recover", body(janMail, " "+typed+" ", "battery staple"))
	if w.Code != http.StatusOK {
		t.Fatalf("recover: status=%d body=%s", w.Code, w.Body)
	}
	next := recovery(t, w)
	if next == code || !codeShape.MatchString(next) {
		t.Errorf("new code %q, old %q", next, code)
	}
	if !b.session().SignedIn {
		t.Error("not signed in after recovering")
	}
	// Whoever was signed in before is out, the old password and the old code are spent.
	if w := old.do(http.MethodGet, guarded, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("the session from before: status=%d, want 401", w.Code)
	}
	if w := signIn(g.browser(), janMail, janPass); w.Code != http.StatusUnauthorized {
		t.Errorf("the old password: status=%d, want 401", w.Code)
	}
	if w := g.browser().do(http.MethodPost, "/api/account/recover", body(janMail, code, "third password")); w.Code != http.StatusUnauthorized {
		t.Errorf("the old code: status=%d, want 401", w.Code)
	}
	if w := g.browser().do(http.MethodPost, "/api/account/recover", body(janMail, next, "third password")); w.Code != http.StatusOK {
		t.Errorf("the new code: status=%d, want 200", w.Code)
	}
}

func TestANewCodeForThePassword(t *testing.T) {
	g := newRig(t, nil)
	b, old := g.registered()
	body := func(email, code string) string {
		return fmt.Sprintf(`{"email":%q,"code":%q,"password":"battery staple"}`, email, code)
	}
	for name, c := range map[string]struct {
		caller *browser
		body   string
		status int
	}{
		"wrong password": {b, `{"password":"not the password"}`, http.StatusForbidden},
		"not json":       {b, `{`, http.StatusBadRequest},
		"not signed in":  {g.browser(), `{"password":"correct horse"}`, http.StatusUnauthorized},
	} {
		if w := c.caller.do(http.MethodPost, "/api/account/code", c.body); w.Code != c.status {
			t.Errorf("%s: status=%d body=%s, want %d", name, w.Code, w.Body, c.status)
		}
	}
	w := b.do(http.MethodPost, "/api/account/code", `{"password":"correct horse"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body)
	}
	fresh := recovery(t, w)
	if fresh == old || !codeShape.MatchString(fresh) {
		t.Errorf("new code %q, old %q", fresh, old)
	}
	// The session goes on, the password stands, the code before is spent.
	if w := b.do(http.MethodGet, guarded, ""); w.Code != http.StatusOK {
		t.Errorf("the session that asked: status=%d, want 200", w.Code)
	}
	if w := g.browser().do(http.MethodPost, "/api/account/recover", body(janMail, old)); w.Code != http.StatusUnauthorized {
		t.Errorf("the old code: status=%d, want 401", w.Code)
	}
	if w := signIn(g.browser(), janMail, janPass); w.Code != http.StatusOK {
		t.Errorf("the password: status=%d, want 200", w.Code)
	}
	if w := g.browser().do(http.MethodPost, "/api/account/recover", body(janMail, fresh)); w.Code != http.StatusOK {
		t.Errorf("the new code: status=%d, want 200", w.Code)
	}
}

// meanwhile is the store with something else happening to the account between a handler's check and its write.
type meanwhile struct {
	*store.Store
	first func()
}

func (m meanwhile) Redeem(ctx context.Context, id int64, spent, passwordHash, recoveryHash string) (int64, bool, error) {
	m.first()
	return m.Store.Redeem(ctx, id, spent, passwordHash, recoveryHash)
}

func (m meanwhile) SetRecovery(ctx context.Context, id, from int64, recoveryHash string) (bool, error) {
	m.first()
	return m.Store.SetRecovery(ctx, id, from, recoveryHash)
}

func TestWhatHappensBetweenCheckAndWrite(t *testing.T) {
	const reset = `{"email":"jan@example.com","code":%q,"password":"battery staple"}`
	for name, c := range map[string]struct {
		// What gets in between, on the account as it was read.
		first        func(t *testing.T, st *store.Store, acc store.AccountRow)
		path         string
		status       int
		passwordStay bool
	}{
		// The code was replaced because someone read it: it resets nothing any more.
		"a reset with a code replaced meanwhile": {
			func(t *testing.T, st *store.Store, acc store.AccountRow) {
				if ok, err := st.SetRecovery(t.Context(), acc.ID, acc.SessionEpoch, "another"); err != nil || !ok {
					t.Fatalf("set recovery: ok=%v err=%v", ok, err)
				}
			}, "/api/account/recover", http.StatusUnauthorized, true,
		},
		// Signing out everywhere spends no code.
		"a reset while the sessions end": {
			func(t *testing.T, st *store.Store, acc store.AccountRow) {
				if ok, err := st.EndSessions(t.Context(), acc.ID, acc.SessionEpoch); err != nil || !ok {
					t.Fatalf("end sessions: ok=%v err=%v", ok, err)
				}
			}, "/api/account/recover", http.StatusOK, false,
		},
		// The session that asks for a code ended: it gets none.
		"a new code while the sessions end": {
			func(t *testing.T, st *store.Store, acc store.AccountRow) {
				if ok, err := st.EndSessions(t.Context(), acc.ID, acc.SessionEpoch); err != nil || !ok {
					t.Fatalf("end sessions: ok=%v err=%v", ok, err)
				}
			}, "/api/account/code", http.StatusUnauthorized, true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			var st *store.Store
			g := newRig(t, func(o *Options) {
				st = o.Store.(*store.Store)
				o.Store = meanwhile{st, func() {
					acc, _, _ := st.AccountByEmail(t.Context(), janMail)
					c.first(t, st, acc)
				}}
			})
			b, code := g.registered()
			before, _, _ := st.AccountByEmail(t.Context(), janMail)
			body := `{"password":"correct horse"}`
			if c.path == "/api/account/recover" {
				body = fmt.Sprintf(reset, code)
			}
			if w := b.do(http.MethodPost, c.path, body); w.Code != c.status {
				t.Fatalf("status=%d body=%s, want %d", w.Code, w.Body, c.status)
			}
			after, _, _ := st.AccountByEmail(t.Context(), janMail)
			if stayed := after.PasswordHash == before.PasswordHash; stayed != c.passwordStay {
				t.Errorf("password stayed: %v, want %v", stayed, c.passwordStay)
			}
			if c.status != http.StatusOK && after.RecoveryHash == "" {
				t.Errorf("recovery hash lost: %+v", after)
			}
		})
	}
}

func TestSignOutEverywhere(t *testing.T) {
	g := newRig(t, nil)
	b, _ := g.registered()
	other := g.browser()
	if w := signIn(other, janMail, janPass); w.Code != http.StatusOK {
		t.Fatalf("second browser: status=%d", w.Code)
	}
	kept := *b.cookie
	if w := g.browser().do(http.MethodDelete, "/api/sessions", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("not signed in: status=%d, want 401", w.Code)
	}
	if w := b.do(http.MethodDelete, "/api/sessions", ""); w.Code != http.StatusNoContent || b.cookie != nil {
		t.Fatalf("status=%d cookie=%v, want 204 and the cookie cleared", w.Code, b.cookie)
	}
	// Every session is over: the other browser's, and a copy of the cookie this one held.
	if w := other.do(http.MethodGet, guarded, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("the other browser: status=%d, want 401", w.Code)
	}
	copied := g.browser()
	copied.cookie = &kept
	if w := copied.do(http.MethodGet, guarded, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("a copy of the cookie: status=%d, want 401", w.Code)
	}
	// Asked again from a session that just ended: nothing to end, and no way in.
	if w := copied.do(http.MethodDelete, "/api/sessions", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("asked again: status=%d, want 401", w.Code)
	}
	// The account is as it was.
	if w := signIn(g.browser(), janMail, janPass); w.Code != http.StatusOK {
		t.Errorf("sign in afterwards: status=%d, want 200", w.Code)
	}
}

func TestDelete(t *testing.T) {
	g := newRig(t, nil)
	b, _ := g.registered()
	acc, _, _ := g.store.AccountByEmail(t.Context(), janMail)
	if w := b.do(http.MethodDelete, "/api/account", `{"password":"not the password"}`); w.Code != http.StatusForbidden {
		t.Fatalf("wrong password: status=%d, want 403", w.Code)
	}
	if w := b.do(http.MethodDelete, "/api/account", `{`); w.Code != http.StatusBadRequest {
		t.Fatalf("not json: status=%d, want 400", w.Code)
	}
	if w := g.browser().do(http.MethodDelete, "/api/account", `{"password":"correct horse"}`); w.Code != http.StatusUnauthorized {
		t.Fatalf("not signed in: status=%d, want 401", w.Code)
	}
	if _, ok, _ := g.store.Account(t.Context(), acc.ID); !ok {
		t.Fatal("a refused deletion deleted the account")
	}
	kept := *b.cookie
	if w := b.do(http.MethodDelete, "/api/account", `{"password":"correct horse"}`); w.Code != http.StatusNoContent || b.cookie != nil {
		t.Fatalf("delete: status=%d cookie=%v", w.Code, b.cookie)
	}
	if _, ok, _ := g.store.Profile(t.Context(), acc.ID); ok {
		t.Error("the profile outlived the account")
	}
	// The cookie a browser kept fits no account any more, not even the next one registered.
	if w := signIn(g.browser(), janMail, janPass); w.Code != http.StatusUnauthorized {
		t.Errorf("sign in after deletion: status=%d, want 401", w.Code)
	}
	g.registered()
	ghost := g.browser()
	ghost.cookie = &kept
	if w := ghost.do(http.MethodGet, guarded, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("the deleted account's cookie: status=%d, want 401", w.Code)
	}
}

// failing is a store that lost its disk, after serving what it was given to know.
type failing struct {
	acc store.AccountRow
}

var errDisk = errors.New("disk gone")

func (f failing) CreateAccount(context.Context, store.NewAccount, time.Time) (int64, bool, error) {
	return 0, false, errDisk
}
func (f failing) Account(context.Context, int64) (store.AccountRow, bool, error) {
	if f.acc.ID != 0 {
		return f.acc, true, nil
	}
	return store.AccountRow{}, false, errDisk
}
func (f failing) AccountByEmail(context.Context, string) (store.AccountRow, bool, error) {
	if f.acc.ID != 0 {
		return f.acc, true, nil
	}
	return store.AccountRow{}, false, errDisk
}
func (f failing) SetPassword(context.Context, int64, int64, string) (int64, bool, error) {
	return 0, false, errDisk
}
func (f failing) Redeem(context.Context, int64, string, string, string) (int64, bool, error) {
	return 0, false, errDisk
}
func (f failing) SetRecovery(context.Context, int64, int64, string) (bool, error) {
	return false, errDisk
}
func (f failing) EndSessions(context.Context, int64, int64) (bool, error) { return false, errDisk }
func (f failing) DeleteAccount(context.Context, int64) error              { return errDisk }

func TestStoreFailureIs500(t *testing.T) {
	// A real account to take the hashes and the cookie from.
	g := newRig(t, nil)
	b, code := g.registered()
	acc, _, _ := g.store.AccountByEmail(t.Context(), janMail)

	for name, c := range map[string]struct {
		st           failing
		signedIn     bool
		method, path string
		body         string
	}{
		"session":  {failing{}, true, http.MethodGet, "/api/session", ""},
		"guard":    {failing{}, true, http.MethodGet, guarded, ""},
		"register": {failing{}, false, http.MethodPost, "/api/account", creds("eva@example.com", janPass, "")},
		"sign in":  {failing{}, false, http.MethodPost, "/api/session", `{"email":"jan@example.com","password":"correct horse"}`},
		"recover": {failing{acc}, false, http.MethodPost, "/api/account/recover",
			fmt.Sprintf(`{"email":"jan@example.com","code":%q,"password":"battery staple"}`, code)},
		"password": {failing{acc}, true, http.MethodPost, "/api/account/password",
			`{"current":"correct horse","password":"battery staple"}`},
		"delete":              {failing{acc}, true, http.MethodDelete, "/api/account", `{"password":"correct horse"}`},
		"code":                {failing{acc}, true, http.MethodPost, "/api/account/code", `{"password":"correct horse"}`},
		"sign out everywhere": {failing{acc}, true, http.MethodDelete, "/api/sessions", ""},
	} {
		broken := newRig(t, func(o *Options) { o.Store = c.st })
		caller := broken.browser()
		if c.signedIn {
			caller.cookie = b.cookie
		}
		if w := caller.do(c.method, c.path, c.body); w.Code != http.StatusInternalServerError {
			t.Errorf("%s: status=%d body=%s, want 500", name, w.Code, w.Body)
		}
	}
}

func TestNewRefusesAShortKey(t *testing.T) {
	if _, err := New(Options{Key: []byte("short")}); err == nil {
		t.Error("want an error for a key under 32 bytes")
	}
}

func TestProductionLimits(t *testing.T) {
	// The limits New fills in let a household through.
	g := newRig(t, func(o *Options) { o.Attempts, o.Signups, o.Hash = nil, nil, nil })
	b, _ := g.registered()
	if w := b.do(http.MethodDelete, "/api/session", ""); w.Code != http.StatusNoContent {
		t.Fatalf("sign out: status=%d", w.Code)
	}
	if w := signIn(b, janMail, janPass); w.Code != http.StatusOK {
		t.Errorf("sign in: status=%d", w.Code)
	}
}

func TestACallerWhoLeftIsNotAnswered(t *testing.T) {
	g := newRig(t, nil)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	r := httptest.NewRequest(http.MethodPost, "/api/session", strings.NewReader(`{"email":"jan@example.com","password":"x"}`)).WithContext(ctx)
	w := httptest.NewRecorder()
	g.h.ServeHTTP(w, r)
	if w.Body.Len() != 0 {
		t.Errorf("body=%s, want nothing written for a caller who is gone", w.Body)
	}
}
