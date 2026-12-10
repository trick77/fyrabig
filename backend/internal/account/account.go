// Package account is who may sign in: registration after the entry conversation, sign-in with email and password, and
// a recovery code in place of a reset by mail. No mail is ever sent: the email is a sign-in name nobody verified.
//
// An account is one partner of a household. The other partner has no sign-in of their own.
//
// Sessions are kit/auth's signed cookie, which holds no state on the server. What ends one before it expires is the
// account's epoch, which travels in the cookie: a changed password raises it.
package account

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"net/mail"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/trick77/ship/kit/auth"
)

// Limits on what a registration sends.
const (
	// maxEmail is the longest address a mailbox can have (RFC 5321).
	maxEmail = 254
	// minPassword is in characters. No rules on what they are: length is what makes a password hard to guess.
	minPassword = 10
	// maxPassword is in bytes: bcrypt reads no more, and two passwords alike that far would be the same one.
	maxPassword = 72
)

// Errors of a refused registration or password change.
var (
	ErrEmail    = errors.New("not an email address")
	ErrPassword = errors.New("password must have 10 characters or more, and at most 72 bytes")
)

// Email answers the sign-in name for what was typed: trimmed and lower-cased, so the same address is one account
// however it is written.
func Email(typed string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(typed))
	if s == "" || len(s) > maxEmail {
		return "", ErrEmail
	}
	a, err := mail.ParseAddress(s)
	// ParseAddress takes "Jan <jan@example.com>" too; a sign-in name is the bare address.
	if err != nil || a.Address != s {
		return "", ErrEmail
	}
	// "jan@localhost" parses, and is somebody's typo.
	if _, domain, _ := strings.Cut(s, "@"); !strings.Contains(domain, ".") {
		return "", ErrEmail
	}
	return s, nil
}

// Password checks a new password.
func Password(p string) error {
	if utf8.RuneCountInString(p) < minPassword || len(p) > maxPassword {
		return ErrPassword
	}
	return nil
}

// codeAlphabet is Crockford's base 32: no I, L, O or U, so a code read off paper has no letter to mistake for a
// digit.
const codeAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// codeLength is the characters of a recovery code: 20 of 5 bits each, 100 bits.
const codeLength = 20

// NewCode is a fresh recovery code, in groups of five as it is shown: "7K2QD-...".
func NewCode() string {
	b := make([]byte, codeLength)
	if _, err := rand.Read(b); err != nil {
		panic(err) // a broken entropy source must not hand out a guessable code
	}
	var sb strings.Builder
	for i, v := range b {
		if i > 0 && i%5 == 0 {
			sb.WriteByte('-')
		}
		// 256 is a multiple of 32: the low five bits are uniform.
		sb.WriteByte(codeAlphabet[v&31])
	}
	return sb.String()
}

// canonical is a recovery code as it is hashed: without the dashes and spaces it is shown and typed with, in upper
// case, and with the letters the alphabet leaves out read as the digits they look like.
func canonical(code string) string {
	var sb strings.Builder
	for _, r := range strings.ToUpper(code) {
		switch {
		case r == 'O':
			sb.WriteByte('0')
		case r == 'I' || r == 'L':
			sb.WriteByte('1')
		case strings.ContainsRune(codeAlphabet, r):
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// keyFile is the session key's file in the data directory.
const keyFile = "session.key"

// LoadKey returns the key the session cookies are signed with, creating it on the first start: nothing to configure,
// and the sessions outlive a restart. Whoever deletes the file signs everyone out.
func LoadKey(dir string) ([]byte, error) {
	path := filepath.Join(dir, keyFile)
	key, err := os.ReadFile(path) //nolint:gosec // the data directory is the operator's
	if err == nil {
		if len(key) < 32 {
			return nil, errors.New(path + ": shorter than 32 bytes; delete it to have a new one made")
		}
		return key, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	// Written beside it and linked into place: a start cut short must not leave half a key that stops every later
	// one. CreateTemp makes the file 0600.
	tmp, err := os.CreateTemp(dir, keyFile+".*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	key = auth.RandomKey()
	if _, err := tmp.Write(key); err != nil {
		_ = tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	// Link fails when the file is there: two processes starting at once must not each sign with a key of their own.
	err = os.Link(tmp.Name(), path)
	if errors.Is(err, os.ErrExist) {
		return LoadKey(dir)
	}
	if err != nil {
		// A filesystem without hard links (a network share, exFAT): written in place then.
		return key, writeNew(path, key)
	}
	return key, nil
}

// writeNew creates path with data and fails when it is there. A write cut short leaves no file behind.
func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // the data directory is the operator's
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}

// LocalHost reports whether a request's Host names this machine itself: localhost or a loopback address, with or
// without a port. "localhost." is localhost: a browser sends the fully qualified form as typed.
func LocalHost(host string) bool {
	name := host
	if h, _, err := net.SplitHostPort(name); err == nil {
		name = h
	}
	name = Hostname(name)
	ip := net.ParseIP(name)
	return name == "localhost" || (ip != nil && ip.IsLoopback())
}

// Hostname is a Host without brackets, trailing dot or upper case.
func Hostname(name string) string {
	return strings.TrimSuffix(strings.ToLower(strings.Trim(name, "[]")), ".")
}

type ctxKey struct{}

// WithID returns ctx carrying the signed-in account's id; Require sets it for the handlers it guards.
func WithID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// ID is the signed-in account Require put on ctx.
func ID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(ctxKey{}).(int64)
	return id, ok
}

// subject is what a session cookie carries: the account and the epoch it was issued at.
func subject(id, epoch int64) string {
	return strconv.FormatInt(id, 10) + "." + strconv.FormatInt(epoch, 10)
}

func parseSubject(s string) (id, epoch int64, ok bool) {
	a, b, found := strings.Cut(s, ".")
	if !found {
		return 0, 0, false
	}
	id, err1 := strconv.ParseInt(a, 10, 64)
	epoch, err2 := strconv.ParseInt(b, 10, 64)
	return id, epoch, err1 == nil && err2 == nil
}
