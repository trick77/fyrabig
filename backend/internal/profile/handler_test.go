package profile

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/trick77/fyrabig/backend/internal/store"
)

func rig(t *testing.T) (http.Handler, *store.Store) {
	t.Helper()
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), store.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	mux := http.NewServeMux()
	api := &API{Store: st, Now: func() time.Time { return time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC) }}
	api.Register(mux)
	return mux, st
}

func call(h http.Handler, method, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, "/api/profile", strings.NewReader(body)))
	return w
}

func TestGetEmpty(t *testing.T) {
	h, _ := rig(t)
	w := call(h, http.MethodGet, "")
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
	if got := strings.TrimSpace(w.Body.String()); got != `{"language":"","started":false,"completed":false,"answers":{}}` {
		t.Fatalf("body=%s, want the empty profile", got)
	}
}

func TestPutThenGet(t *testing.T) {
	h, st := rig(t)
	in := `{"language":"fr","started":true,"completed":false,"answers":{"name":" Jan ","birth":"1968-03-12",
		"household":"single","inventory":{"me":["pk","home"]},"concerns":[]}}`
	w := call(h, http.MethodPut, in)
	if w.Code != http.StatusOK {
		t.Fatalf("put: status=%d body=%s", w.Code, w.Body)
	}
	row, ok, err := st.Profile(t.Context())
	if err != nil || !ok || row.UpdatedAt != "2026-12-09T08:00:00Z" {
		t.Fatalf("stored: %+v ok=%v err=%v", row, ok, err)
	}
	w = call(h, http.MethodGet, "")
	var p Profile
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.Language != "fr" || !p.Started || p.Answers.Name != "Jan" || p.Answers.Household != "single" {
		t.Errorf("got %+v", p)
	}
	if p.Answers.Inventory == nil || len(p.Answers.Inventory.Me) != 2 {
		t.Errorf("inventory=%+v, want both ticks", p.Answers.Inventory)
	}
	// An empty list is an answer, a missing one is not: both survive the round trip.
	if p.Answers.Concerns == nil || len(*p.Answers.Concerns) != 0 {
		t.Errorf("concerns=%v, want an empty list", p.Answers.Concerns)
	}
	if p.Answers.Docs != nil {
		t.Errorf("docs=%+v, want unanswered", p.Answers.Docs)
	}
}

func TestPutRefuses(t *testing.T) {
	h, st := rig(t)
	for name, tc := range map[string]struct {
		body string
		want int
	}{
		"not json":       {`{`, http.StatusBadRequest},
		"empty":          {``, http.StatusBadRequest},
		"unknown field":  {`{"language":"de","answers":{"salary":120000}}`, http.StatusBadRequest},
		"wrong type":     {`{"answers":{"concerns":"form"}}`, http.StatusBadRequest},
		"unknown value":  {`{"answers":{"canton":"XX"}}`, http.StatusBadRequest},
		"too large body": {`{"answers":{"name":"` + strings.Repeat("a", maxBody) + `"}}`, http.StatusRequestEntityTooLarge},
	} {
		if w := call(h, http.MethodPut, tc.body); w.Code != tc.want {
			t.Errorf("%s: status=%d, want %d (%s)", name, w.Code, tc.want, w.Body)
		}
	}
	if _, ok, _ := st.Profile(t.Context()); ok {
		t.Error("a refused profile was stored")
	}
	w := call(h, http.MethodPut, `{"language":"xx","answers":{"canton":"XX"}}`)
	if !strings.Contains(w.Body.String(), "language") || !strings.Contains(w.Body.String(), "answers.canton") {
		t.Errorf("body=%s, want every faulty field named", w.Body)
	}
}

func TestDelete(t *testing.T) {
	h, _ := rig(t)
	call(h, http.MethodPut, `{"language":"de","started":true,"answers":{"name":"Jan"}}`)
	if w := call(h, http.MethodDelete, ""); w.Code != http.StatusNoContent {
		t.Fatalf("delete: status=%d", w.Code)
	}
	if w := call(h, http.MethodGet, ""); !strings.Contains(w.Body.String(), `"started":false`) {
		t.Fatalf("after delete: %s, want the empty profile", w.Body)
	}
}

// broken fails every call, or serves a document that is not a profile.
type broken struct{ doc string }

func (b broken) Profile(context.Context) (store.ProfileRow, bool, error) {
	if b.doc != "" {
		return store.ProfileRow{Doc: b.doc}, true, nil
	}
	return store.ProfileRow{}, false, errors.New("disk gone")
}
func (broken) SaveProfile(context.Context, string, time.Time) error { return errors.New("disk gone") }
func (broken) DeleteProfile(context.Context) error                  { return errors.New("disk gone") }

func TestStoreFailureIs500(t *testing.T) {
	for name, b := range map[string]broken{"failing": {}, "corrupt": {doc: "not json"}} {
		mux := http.NewServeMux()
		(&API{Store: b}).Register(mux)
		for _, m := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
			if name == "corrupt" && m != http.MethodGet {
				continue
			}
			w := call(mux, m, `{"language":"de"}`)
			if w.Code != http.StatusInternalServerError {
				t.Errorf("%s %s: status=%d, want 500", name, m, w.Code)
			}
			if strings.Contains(w.Body.String(), "disk gone") {
				t.Errorf("%s %s: the store's error reached the client: %s", name, m, w.Body)
			}
		}
	}
}
