package app

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func vars(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoadConfig(t *testing.T) {
	cfg, err := LoadConfig(vars(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8080" || cfg.DataDir != "data" || cfg.LogLevel != "info" {
		t.Errorf("defaults: %+v", cfg)
	}
	cfg, err = LoadConfig(vars(map[string]string{"BACKEND_ADDR": "127.0.0.1:9000", "BACKEND_DATA_DIR": "/data",
		"BACKEND_LOG_LEVEL": "debug"}))
	if err != nil || cfg.Addr != "127.0.0.1:9000" || cfg.DataDir != "/data" || cfg.LogLevel != "debug" {
		t.Errorf("set: %+v err=%v", cfg, err)
	}
	if _, err := LoadConfig(vars(map[string]string{"BACKEND_LOG_LEVEL": "loud"})); err == nil ||
		!strings.Contains(err.Error(), "BACKEND_LOG_LEVEL") {
		t.Errorf("err=%v, want the variable named", err)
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
		UI: echo("ui"),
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

func TestBuildWithoutHandlers(t *testing.T) {
	h := Build(Routes{})
	if w := do(h, "GET", "/", nil); w.Code != http.StatusNotFound {
		t.Errorf("status=%d, want 404", w.Code)
	}
}
