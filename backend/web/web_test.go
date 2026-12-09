package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestServe(t *testing.T) {
	h := serve(fstest.MapFS{
		"index.html":          {Data: []byte(`<!doctype html><script type="module" src="/assets/index-abc.js"></script>`)},
		"assets/index-abc.js": {Data: []byte("export {}")},
	})
	for path, want := range map[string]int{
		"/":                    http.StatusOK,
		"/stand":               http.StatusOK,
		"/assets/index-abc.js": http.StatusOK,
		"/assets/gone.js":      http.StatusNotFound,
		"/api/x":               http.StatusNotFound,
	} {
		if w := get(h, path); w.Code != want {
			t.Errorf("%s: status=%d, want %d", path, w.Code, want)
		}
	}
}

func TestServeUnbuilt(t *testing.T) {
	h := serve(fstest.MapFS{".gitkeep": {}})
	if w := get(h, "/"); w.Code != http.StatusServiceUnavailable {
		t.Errorf("unbuilt /: status=%d, want 503", w.Code)
	}
}

func TestHandler(t *testing.T) {
	h, err := Handler()
	if err != nil {
		t.Fatal(err)
	}
	// Built: the shell; unbuilt: the placeholder.
	if w := get(h, "/"); w.Code != http.StatusOK && w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d", w.Code)
	}
}
