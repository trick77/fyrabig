package app

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/trick77/ship/kit/logging"
)

func vars(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoadConfig(t *testing.T) {
	cfg, err := LoadConfig(vars(nil))
	if err != nil {
		t.Fatal(err)
	}
	// Loopback: a bare run has no sign-in and must not answer the network.
	if cfg.Addr != "127.0.0.1:8080" || cfg.DataDir != "data" || cfg.LogLevel != "info" || len(cfg.Hosts) != 0 {
		t.Errorf("defaults: %+v", cfg)
	}
	cfg, err = LoadConfig(vars(map[string]string{"BACKEND_ADDR": ":9000", "BACKEND_DATA_DIR": "/data",
		"BACKEND_LOG_LEVEL": "debug", "BACKEND_HOSTS": "nas.example.com, plan.example.com"}))
	if err != nil || cfg.Addr != ":9000" || cfg.DataDir != "/data" || cfg.LogLevel != "debug" ||
		len(cfg.Hosts) != 2 || cfg.Hosts[1] != "plan.example.com" {
		t.Errorf("set: %+v err=%v", cfg, err)
	}
	if _, err := LoadConfig(vars(map[string]string{"BACKEND_LOG_LEVEL": "loud"})); err == nil ||
		!strings.Contains(err.Error(), "BACKEND_LOG_LEVEL") {
		t.Errorf("err=%v, want the variable named", err)
	}
}

func TestLoadConfigAccounts(t *testing.T) {
	cfg, err := LoadConfig(vars(nil))
	if err != nil || !cfg.Registration || cfg.TrustedProxies != 0 {
		t.Errorf("defaults: %+v err=%v, want registration open and no proxy trusted", cfg, err)
	}
	cfg, err = LoadConfig(vars(map[string]string{"BACKEND_REGISTRATION": "closed", "BACKEND_TRUSTED_PROXIES": "1"}))
	if err != nil || cfg.Registration || cfg.TrustedProxies != 1 {
		t.Errorf("set: %+v err=%v", cfg, err)
	}
	for name, value := range map[string]string{"BACKEND_REGISTRATION": "off", "BACKEND_TRUSTED_PROXIES": "-1"} {
		if _, err := LoadConfig(vars(map[string]string{name: value})); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s=%s: err=%v, want the variable named", name, value, err)
		}
	}
}

func echo(s string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, s) })
}

func do(h http.Handler, method, path string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestBuild(t *testing.T) {
	h := Build(Routes{
		// httptest's requests are for example.com.
		Hosts: []string{"example.com"},
		UI:    echo("ui"),
		API: func(mux *http.ServeMux) {
			mux.Handle("GET /api/profile", echo("read"))
			mux.Handle("PUT /api/profile", echo("written"))
		},
	})
	for _, tc := range []struct {
		method, path string
		hdr          map[string]string
		status       int
		body         string
	}{
		{"GET", "/", nil, http.StatusOK, "ui"},
		{"GET", "/stand", nil, http.StatusOK, "ui"},
		{"GET", "/api/profile", nil, http.StatusOK, "read"},
		{"PUT", "/api/profile", nil, http.StatusOK, "written"},
		{"PUT", "/api/profile", map[string]string{"Sec-Fetch-Site": "same-origin"}, http.StatusOK, "written"},
		// Another site's page writing through the visitor's browser.
		{"PUT", "/api/profile", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden, ""},
		// Never the shell for an API path nobody serves.
		{"GET", "/api/nope", nil, http.StatusNotFound, ""},
		{"POST", "/", nil, http.StatusMethodNotAllowed, ""},
	} {
		w := do(h, tc.method, tc.path, tc.hdr)
		if w.Code != tc.status || (tc.body != "" && w.Body.String() != tc.body) {
			t.Errorf("%s %s %v: status=%d body=%q, want %d %q", tc.method, tc.path, tc.hdr, w.Code, w.Body, tc.status,
				tc.body)
		}
	}
	if w := do(h, "GET", "/api/profile", nil); w.Header().Get("X-Robots-Tag") == "" ||
		w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("headers on the API: %v", w.Header())
	}
}

// The access line names the caller, one address, not the proxy in front nor what the caller claims to be; and never
// the query.
func TestAccessLogNamesTheCaller(t *testing.T) {
	for _, tc := range []struct {
		proxies int
		want    string
	}{{0, "192.0.2.1"}, {1, "203.0.113.7"}} {
		var buf bytes.Buffer
		prev := slog.Default()
		t.Cleanup(func() { slog.SetDefault(prev) })
		if _, err := logging.Setup(logging.Options{Level: "debug", Format: logging.ECS, Service: "test",
			Writer: &buf}); err != nil {
			t.Fatal(err)
		}
		h := Build(Routes{UI: echo("ui"), Hosts: []string{"example.com"}, TrustedProxies: tc.proxies})
		w := do(h, "GET", "/?name=Muster", map[string]string{"X-Forwarded-For": "198.51.100.9, 203.0.113.7"})
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d", w.Code)
		}
		var line map[string]any
		if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
			t.Fatalf("%v: %s", err, buf.String())
		}
		if line["message"] != "http_request" || line["client.ip"] != tc.want || strings.Contains(buf.String(), "Muster") {
			t.Errorf("%d proxies: %s, want client.ip %s and no query", tc.proxies, buf.String(), tc.want)
		}
	}
}

func TestBuildWithoutHandlers(t *testing.T) {
	h := Build(Routes{Hosts: []string{"example.com"}})
	if w := do(h, "GET", "/", nil); w.Code != http.StatusNotFound {
		t.Errorf("status=%d, want 404", w.Code)
	}
}

// A page on a foreign name that resolves to this machine is same-origin with it; only the Host header tells.
func TestBuildRefusesUnknownHosts(t *testing.T) {
	h := Build(Routes{UI: echo("ui"), Hosts: []string{"NAS.example.com"},
		API: func(mux *http.ServeMux) { mux.Handle("GET /api/profile", echo("read")) }})
	for host, want := range map[string]int{
		"localhost":            http.StatusOK,
		"localhost:8080":       http.StatusOK,
		"127.0.0.1:8080":       http.StatusOK,
		"127.0.0.5":            http.StatusOK,
		"[::1]:8080":           http.StatusOK,
		"nas.example.com:8080": http.StatusOK,
		"Nas.Example.com":      http.StatusOK,
		"localhost.:8080":      http.StatusOK,
		"nas.example.com.":     http.StatusOK,
		"evil.example.:8080":   http.StatusMisdirectedRequest,
		"evil.example:8080":    http.StatusMisdirectedRequest,
		"192.168.1.20:8080":    http.StatusMisdirectedRequest,
		"localhost.evil.test":  http.StatusMisdirectedRequest,
		"":                     http.StatusMisdirectedRequest,
	} {
		for _, path := range []string{"/", "/api/profile"} {
			r := httptest.NewRequest("GET", path, nil)
			r.Host = host
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != want {
				t.Errorf("Host %q %s: status=%d, want %d", host, path, w.Code, want)
			}
		}
	}
}
