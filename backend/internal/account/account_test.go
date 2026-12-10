package account

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmail(t *testing.T) {
	for typed, want := range map[string]string{
		"jan@example.com":        "jan@example.com",
		"  Jan@Example.COM\n":    "jan@example.com",
		"jan.meier+x@mail.ch":    "jan.meier+x@mail.ch",
		"":                       "",
		"jan":                    "",
		"jan@":                   "",
		"jan@localhost":          "",
		"jan@example.com, x@y.z": "",
		"Jan <jan@example.com>":  "",
		strings.Repeat("a", 250) + "@example.com": "",
	} {
		got, err := Email(typed)
		if got != want || (want == "") != errors.Is(err, ErrEmail) {
			t.Errorf("Email(%q) = %q, %v; want %q", typed, got, err, want)
		}
	}
}

func TestPassword(t *testing.T) {
	for p, ok := range map[string]bool{
		"correct horse":         true,
		"0123456789":            true,
		"012345678":             false,
		"":                      false,
		strings.Repeat("x", 72): true,
		strings.Repeat("x", 73): false,
		// Ten characters, counted as someone types them, not as bytes.
		"äöüäöüäöüä":            true,
		"äöüäö":                 false,
		strings.Repeat("ä", 37): false,
	} {
		if err := Password(p); (err == nil) != ok {
			t.Errorf("Password(%q) = %v, want ok=%v", p, err, ok)
		}
	}
}

func TestNewCode(t *testing.T) {
	seen := map[string]bool{}
	for range 50 {
		c := NewCode()
		if len(c) != 23 || len(canonical(c)) != codeLength || seen[c] {
			t.Fatalf("code %q: length or repeat", c)
		}
		for i, r := range c {
			if dash := i%6 == 5; dash != (r == '-') || (!dash && !strings.ContainsRune(codeAlphabet, r)) {
				t.Fatalf("code %q: character %d", c, i)
			}
		}
		seen[c] = true
	}
}

func TestCanonical(t *testing.T) {
	for typed, want := range map[string]string{
		"7K2QD-0A1BC":    "7K2QD0A1BC",
		" 7k2qd oaibc\n": "7K2QD0A1BC",
		"7K2QD–OALBC":    "7K2QD0A1BC",
		"u-u":            "",
		"":               "",
	} {
		if got := canonical(typed); got != want {
			t.Errorf("canonical(%q) = %q, want %q", typed, got, want)
		}
	}
}

func TestLoadKey(t *testing.T) {
	dir := t.TempDir()
	key, err := LoadKey(dir)
	if err != nil || len(key) != 32 {
		t.Fatalf("first start: %d bytes, err=%v", len(key), err)
	}
	info, err := os.Stat(filepath.Join(dir, keyFile))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("key file: %v err=%v, want 0600", info, err)
	}
	// Nothing left beside it of how it was written.
	if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
		t.Errorf("data directory: %v err=%v, want the key alone", files, err)
	}
	// The next start signs with the same key: the sessions outlive it.
	again, err := LoadKey(dir)
	if err != nil || !bytes.Equal(key, again) {
		t.Errorf("second start: err=%v, want the same key", err)
	}
	other, err := LoadKey(t.TempDir())
	if err != nil || bytes.Equal(key, other) {
		t.Errorf("another directory: err=%v, want a key of its own", err)
	}
}

func TestWriteNew(t *testing.T) {
	// The way the key is written where the filesystem has no hard links.
	path := filepath.Join(t.TempDir(), keyFile)
	if err := writeNew(path, []byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(path, []byte("second")); !errors.Is(err, os.ErrExist) {
		t.Errorf("err=%v, want the file that is there to stand", err)
	}
	got, err := os.ReadFile(path)
	info, _ := os.Stat(path)
	if err != nil || string(got) != "first" || info.Mode().Perm() != 0o600 {
		t.Errorf("file: %q %v err=%v", got, info.Mode(), err)
	}
}

func TestLoadKeyRefuses(t *testing.T) {
	short := t.TempDir()
	if err := os.WriteFile(filepath.Join(short, keyFile), []byte("cut off"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadKey(short); err == nil || !strings.Contains(err.Error(), keyFile) {
		t.Errorf("short key: err=%v, want the file named", err)
	}
	if _, err := LoadKey(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("no data directory: want an error")
	}
	// A directory where the file should be: readable as neither a key nor a missing file.
	taken := t.TempDir()
	if err := os.Mkdir(filepath.Join(taken, keyFile), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadKey(taken); err == nil {
		t.Error("a directory in the key's place: want an error")
	}
}

func TestLocalHost(t *testing.T) {
	for host, want := range map[string]bool{
		"localhost":              true,
		"localhost:8080":         true,
		"LOCALHOST.:8080":        true,
		"127.0.0.1":              true,
		"127.0.0.1:8080":         true,
		"127.8.9.1":              true,
		"[::1]:8080":             true,
		"[::1]":                  true,
		"example.com":            false,
		"localhost.evil.example": false,
		"192.168.1.10:8080":      false,
		"":                       false,
	} {
		if got := LocalHost(host); got != want {
			t.Errorf("LocalHost(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestSubject(t *testing.T) {
	id, epoch, ok := parseSubject(subject(42, 7))
	if !ok || id != 42 || epoch != 7 {
		t.Errorf("round trip: %d %d %v", id, epoch, ok)
	}
	for _, s := range []string{"", "42", "42.", ".7", "a.b", "42.7.1", "jan@example.com"} {
		if _, _, ok := parseSubject(s); ok {
			t.Errorf("parseSubject(%q) accepted", s)
		}
	}
	if _, ok := ID(t.Context()); ok {
		t.Error("an account on a context nobody signed in on")
	}
	if id, ok := ID(WithID(t.Context(), 42)); !ok || id != 42 {
		t.Errorf("ID = %d, %v", id, ok)
	}
}
