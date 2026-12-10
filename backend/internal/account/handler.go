package account

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/trick77/ship/kit/auth"
	"github.com/trick77/ship/kit/httpx"
	"github.com/trick77/ship/kit/ratelimit"

	"github.com/trick77/fyrabig/backend/internal/store"
)

// maxBody bounds a request: a registration carries a profile, a full one is under 2 kB.
const maxBody = 64 << 10

// sessionTTL is how long a sign-in lasts; nothing renews it.
const sessionTTL = 30 * 24 * time.Hour

// cookieName never carries the product's name, and is not the bare "session" either: cookies are not kept apart by
// port, and another app on localhost with that name would overwrite this one.
const cookieName = "retirement_session"

// Store is what the handlers need of the database (store.Store).
type Store interface {
	CreateAccount(ctx context.Context, a store.NewAccount, now time.Time) (id int64, ok bool, err error)
	Account(ctx context.Context, id int64) (store.AccountRow, bool, error)
	AccountByEmail(ctx context.Context, email string) (store.AccountRow, bool, error)
	SetPassword(ctx context.Context, id, from int64, passwordHash string) (epoch int64, ok bool, err error)
	Redeem(ctx context.Context, id int64, spent, passwordHash, recoveryHash string) (epoch int64, ok bool, err error)
	SetRecovery(ctx context.Context, id, from int64, recoveryHash string) (bool, error)
	EndSessions(ctx context.Context, id, from int64) (bool, error)
	DeleteAccount(ctx context.Context, id int64) error
}

// Options configures an API.
type Options struct {
	Store Store
	// Key signs the session cookies (LoadKey).
	Key []byte
	// Open says anyone may register; closed, only who has an account gets in.
	Open bool
	// Document validates the profile a registration brings and answers it as it is stored.
	Document func(raw json.RawMessage) (string, error)
	// TrustedProxies is the number of proxies in front of the server (httpx.ClientIP): the address a caller is
	// throttled by is read that many hops from the right of X-Forwarded-For.
	TrustedProxies int
	// Attempts spaces the tries at a password or recovery code, per caller and per account; Signups meters the
	// registrations of one caller. Nil means the production limits.
	Attempts *ratelimit.Throttle
	Signups  *ratelimit.Limiter
	// Hash hashes a password or recovery code with bcrypt, auth.HashPassword when nil. A test passes a cheap cost:
	// under the race detector one hash at the production cost takes most of a second.
	Hash func(secret string) (string, error)
	// Now is the clock, time.Now when nil.
	Now func() time.Time
}

// API serves registration and sign-in.
type API struct {
	o Options
	// secure is the cookie a browser gets under a name of the server's, plain the one for this machine itself: a
	// browser does not keep a Secure cookie from http://127.0.0.1, and under any other name the server is behind
	// TLS or must not be used at all.
	secure, plain *auth.Sessions
	// decoy is a hash no password has: checking against it makes an unknown email cost what a wrong password does.
	decoy string
}

// New returns the API; an unusable key is an error.
func New(o Options) (*API, error) {
	a := &API{o: o}
	for _, s := range []struct {
		to     **auth.Sessions
		secure bool
	}{{&a.secure, true}, {&a.plain, false}} {
		sess, err := auth.NewSessions(auth.SessionConfig{Name: cookieName, Key: o.Key, TTL: sessionTTL, Secure: s.secure})
		if err != nil {
			return nil, err
		}
		*s.to = sess
	}
	if a.o.Hash == nil {
		a.o.Hash = auth.HashPassword
	}
	decoy, err := a.o.Hash(NewCode())
	if err != nil {
		return nil, err
	}
	a.decoy = decoy
	if a.o.Attempts == nil {
		// One try a second, three waiting at most: a person never notices, a guesser gets 86 400 a day.
		a.o.Attempts = ratelimit.NewThrottle(time.Second, 3*time.Second)
	}
	if a.o.Signups == nil {
		// Five at once, then one every ten minutes: a household registers once.
		a.o.Signups = ratelimit.New(ratelimit.Options{Rate: 1.0 / 600, Burst: 5})
	}
	return a, nil
}

// Register mounts the routes on mux.
func (a *API) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/session", a.session)
	mux.HandleFunc("POST /api/session", a.signIn)
	mux.HandleFunc("DELETE /api/session", a.signOut)
	mux.HandleFunc("POST /api/account", a.register)
	mux.HandleFunc("POST /api/account/recover", a.recover)
	mux.Handle("DELETE /api/sessions", a.Require(http.HandlerFunc(a.signOutEverywhere)))
	mux.Handle("POST /api/account/password", a.Require(http.HandlerFunc(a.password)))
	mux.Handle("POST /api/account/code", a.Require(http.HandlerFunc(a.code)))
	mux.Handle("DELETE /api/account", a.Require(http.HandlerFunc(a.delete)))
}

// Session is what a browser learns about itself.
type Session struct {
	SignedIn bool   `json:"signedIn"`
	Email    string `json:"email,omitempty"`
	// Registration says new accounts are taken.
	Registration bool `json:"registration"`
}

// Recovery is the answer that shows a recovery code, the one time it is shown.
type Recovery struct {
	Recovery string `json:"recovery"`
}

type accountKey struct{}

// Require guards next: without a session of an account that still exists, at the epoch it is at, the answer is 401.
// The account's id is on the request context for next (ID).
func (a *API) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acc, ok, err := a.current(r)
		if err != nil {
			httpx.ServerError(w, r, err, "could not read the account")
			return
		}
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, "not signed in")
			return
		}
		ctx := context.WithValue(WithID(r.Context(), acc.ID), accountKey{}, acc)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// current is the account the request's session belongs to.
func (a *API) current(r *http.Request) (store.AccountRow, bool, error) {
	// Either reads both: what differs between them is how the cookie is set.
	claims, ok := a.plain.Read(r)
	if !ok {
		return store.AccountRow{}, false, nil
	}
	id, epoch, ok := parseSubject(claims.Subject)
	if !ok {
		return store.AccountRow{}, false, nil
	}
	acc, ok, err := a.o.Store.Account(r.Context(), id)
	if err != nil || !ok || acc.SessionEpoch != epoch {
		return store.AccountRow{}, false, err
	}
	return acc, true, nil
}

// sessions picks the cookie for a request. Behind a proxy the Host says nothing about how the browser came: one
// that forwards to 127.0.0.1 without passing the Host on would get everyone the cookie without Secure.
func (a *API) sessions(r *http.Request) *auth.Sessions {
	if a.o.TrustedProxies == 0 && LocalHost(r.Host) {
		return a.plain
	}
	return a.secure
}

func (a *API) issue(w http.ResponseWriter, r *http.Request, id, epoch int64) error {
	return a.sessions(r).Issue(w, auth.Claims{Subject: subject(id, epoch)})
}

func (a *API) session(w http.ResponseWriter, r *http.Request) {
	acc, ok, err := a.current(r)
	if err != nil {
		httpx.ServerError(w, r, err, "could not read the account")
		return
	}
	// The answer differs by cookie: no cache may hand one browser's to another.
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, Session{SignedIn: ok, Email: acc.Email, Registration: a.o.Open})
}

func (a *API) caller(r *http.Request) string {
	return ratelimit.Key(httpx.ClientIP(r, a.o.TrustedProxies))
}

// spaced waits for the caller's turn, and the turn of whatever is being guessed at, and answers 429 itself when the
// queue is too long. The second key keeps a guesser with many addresses from one account; none when target is
// empty.
func (a *API) spaced(w http.ResponseWriter, r *http.Request, target string) bool {
	keys := []string{"from " + a.caller(r)}
	if target != "" {
		keys = append(keys, target)
	}
	for _, key := range keys {
		if err := a.o.Attempts.Wait(r.Context(), key); err != nil {
			var te *ratelimit.ThrottledError
			if errors.As(err, &te) {
				httpx.TooManyRequests(w, te.RetryAfter)
			}
			// Otherwise the caller is gone: nobody to answer.
			return false
		}
	}
	return true
}

// matches checks secret against a bcrypt hash. Through kit's verifier, so nothing here handles bcrypt itself.
func matches(hash, secret string) bool {
	v, err := auth.BcryptVerifier("x", hash)
	return err == nil && v("x", secret)
}

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	if !a.o.Open {
		httpx.WriteError(w, http.StatusForbidden, "registration is closed")
		return
	}
	var in struct {
		Email    string          `json:"email"`
		Password string          `json:"password"`
		Profile  json.RawMessage `json:"profile"`
	}
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	email, err := Email(in.Email)
	if err == nil {
		err = Password(in.Password)
	}
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	doc := ""
	if len(in.Profile) > 0 && string(in.Profile) != "null" {
		if doc, err = a.o.Document(in.Profile); err != nil {
			// 422, not 400: email and password are fine, and a UI must not ask to check those.
			httpx.WriteError(w, http.StatusUnprocessableEntity, "profile: "+err.Error())
			return
		}
	}
	// Metered from here: what a typo costs is nothing, what costs is the hashing, an account, and learning
	// whether an address has one.
	if ok, wait := a.o.Signups.Take(a.caller(r), 1, 0); !ok {
		httpx.TooManyRequests(w, wait)
		return
	}
	hash, code, codeHash, err := a.secrets(in.Password)
	if err != nil {
		httpx.ServerError(w, r, err, "could not create the account")
		return
	}
	id, ok, err := a.o.Store.CreateAccount(r.Context(), store.NewAccount{
		Email: email, PasswordHash: hash, RecoveryHash: codeHash, Doc: doc,
	}, a.now())
	if err != nil {
		httpx.ServerError(w, r, err, "could not create the account")
		return
	}
	if !ok {
		// Without mail there is no way to keep this from a caller: the registrations are metered instead.
		httpx.WriteError(w, http.StatusConflict, "this email has an account")
		return
	}
	if err := a.issue(w, r, id, 0); err != nil {
		httpx.ServerError(w, r, err, "could not sign in")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, Recovery{Recovery: code})
}

// secrets hashes a new password and makes the recovery code that goes with it.
func (a *API) secrets(password string) (hash, code, codeHash string, err error) {
	if hash, err = a.o.Hash(password); err != nil {
		return "", "", "", err
	}
	code = NewCode()
	codeHash, err = a.o.Hash(canonical(code))
	return hash, code, codeHash, err
}

func (a *API) signIn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	acc, ok := a.known(w, r, in.Email, func(acc store.AccountRow) string { return acc.PasswordHash }, in.Password)
	if !ok {
		return
	}
	if err := a.issue(w, r, acc.ID, acc.SessionEpoch); err != nil {
		httpx.ServerError(w, r, err, "could not sign in")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, Session{SignedIn: true, Email: acc.Email, Registration: a.o.Open})
}

// known answers the account of email when secret fits the hash pick takes from it. It writes the refusal itself: 429
// for too many tries, and one 401 whatever was wrong, after the same work.
func (a *API) known(w http.ResponseWriter, r *http.Request, typed string, pick func(store.AccountRow) string,
	secret string) (store.AccountRow, bool) {
	// An address that could be no account still takes its turn and its hash check: no shortcut tells them apart.
	email, _ := Email(typed)
	// What is no address is no account: one key for all of those would queue strangers behind each other.
	target := ""
	if email != "" {
		target = "at " + email
	}
	if !a.spaced(w, r, target) {
		return store.AccountRow{}, false
	}
	acc, found, err := a.o.Store.AccountByEmail(r.Context(), email)
	if err != nil {
		httpx.ServerError(w, r, err, "could not read the account")
		return store.AccountRow{}, false
	}
	hash := a.decoy
	if found {
		hash = pick(acc)
	}
	if !matches(hash, secret) || !found {
		httpx.WriteError(w, http.StatusUnauthorized, "bad credentials")
		return store.AccountRow{}, false
	}
	return acc, true
}

func (a *API) signOut(w http.ResponseWriter, r *http.Request) {
	a.sessions(r).Clear(w)
	w.WriteHeader(http.StatusNoContent)
}

// signOutEverywhere ends every session of the account, this browser's too: for a cookie that may have been copied,
// which signing out here alone leaves valid until it expires. No password: it gives nothing away, and whoever holds
// a session can end it.
func (a *API) signOutEverywhere(w http.ResponseWriter, r *http.Request) {
	acc, _ := r.Context().Value(accountKey{}).(store.AccountRow)
	// Not ok: they ended in the same moment, which is what was asked for.
	if _, err := a.o.Store.EndSessions(r.Context(), acc.ID, acc.SessionEpoch); err != nil {
		httpx.ServerError(w, r, err, "could not sign out")
		return
	}
	a.sessions(r).Clear(w)
	w.WriteHeader(http.StatusNoContent)
}

// code issues a new recovery code for the password: for whoever did not note the first, or thinks someone read it.
// The code before it is spent.
func (a *API) code(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string `json:"password"`
	}
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	acc, ok := a.confirmed(w, r, in.Password)
	if !ok {
		return
	}
	code := NewCode()
	hash, err := a.o.Hash(canonical(code))
	if err != nil {
		httpx.ServerError(w, r, err, "could not issue a recovery code")
		return
	}
	ok, err = a.o.Store.SetRecovery(r.Context(), acc.ID, acc.SessionEpoch, hash)
	if err != nil {
		httpx.ServerError(w, r, err, "could not issue a recovery code")
		return
	}
	if !ok {
		// The password changed elsewhere in the same moment: this session ended with it.
		httpx.WriteError(w, http.StatusUnauthorized, "not signed in")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, Recovery{Recovery: code})
}

func (a *API) recover(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Code     string `json:"code"`
		Password string `json:"password"`
	}
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	if err := Password(in.Password); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	acc, ok := a.known(w, r, in.Email, func(acc store.AccountRow) string { return acc.RecoveryHash }, canonical(in.Code))
	if !ok {
		return
	}
	hash, code, codeHash, err := a.secrets(in.Password)
	if err != nil {
		httpx.ServerError(w, r, err, "could not set the password")
		return
	}
	// For the hash the code was checked against: one spent or replaced since then resets nothing.
	epoch, ok, err := a.o.Store.Redeem(r.Context(), acc.ID, acc.RecoveryHash, hash, codeHash)
	if err != nil {
		httpx.ServerError(w, r, err, "could not set the password")
		return
	}
	if !ok {
		// Sent twice at once, or a new code was asked for in the same moment.
		httpx.WriteError(w, http.StatusUnauthorized, "bad credentials")
		return
	}
	if err := a.issue(w, r, acc.ID, epoch); err != nil {
		httpx.ServerError(w, r, err, "could not sign in")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, Recovery{Recovery: code})
}

// confirmed checks the password a signed-in request repeats before it changes or deletes the account. A wrong one is
// 403, not 401: the session is fine, and a UI must not take it for signed out.
func (a *API) confirmed(w http.ResponseWriter, r *http.Request, password string) (store.AccountRow, bool) {
	acc, _ := r.Context().Value(accountKey{}).(store.AccountRow)
	// A turn of its own, not the sign-in's: whoever floods the sign-in with guesses at this address must not keep
	// the one who is signed in from changing the password.
	if !a.spaced(w, r, "of "+strconv.FormatInt(acc.ID, 10)) {
		return acc, false
	}
	if !matches(acc.PasswordHash, password) {
		httpx.WriteError(w, http.StatusForbidden, "wrong password")
		return acc, false
	}
	return acc, true
}

func (a *API) password(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Current  string `json:"current"`
		Password string `json:"password"`
	}
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	if err := Password(in.Password); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	acc, ok := a.confirmed(w, r, in.Current)
	if !ok {
		return
	}
	hash, err := a.o.Hash(in.Password)
	if err != nil {
		httpx.ServerError(w, r, err, "could not set the password")
		return
	}
	epoch, ok, err := a.o.Store.SetPassword(r.Context(), acc.ID, acc.SessionEpoch, hash)
	if err != nil {
		httpx.ServerError(w, r, err, "could not set the password")
		return
	}
	if !ok {
		// Changed elsewhere in the same moment: this session ended with it.
		httpx.WriteError(w, http.StatusUnauthorized, "not signed in")
		return
	}
	// Every other browser is signed out; this one goes on.
	if err := a.issue(w, r, acc.ID, epoch); err != nil {
		httpx.ServerError(w, r, err, "could not sign in")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) delete(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string `json:"password"`
	}
	if !httpx.DecodeJSON(w, r, &in, maxBody) {
		return
	}
	acc, ok := a.confirmed(w, r, in.Password)
	if !ok {
		return
	}
	if err := a.o.Store.DeleteAccount(r.Context(), acc.ID); err != nil {
		httpx.ServerError(w, r, err, "could not delete the account")
		return
	}
	a.sessions(r).Clear(w)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) now() time.Time {
	if a.o.Now != nil {
		return a.o.Now()
	}
	return time.Now()
}
