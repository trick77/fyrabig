package profile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	if got := strings.TrimSpace(w.Body.String()); got != `{"revision":0,"language":"","started":false,"completed":false,"answers":{}}` {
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
	if err != nil || !ok || row.UpdatedAt != "2026-12-09T08:00:00Z" || row.Revision != 1 {
		t.Fatalf("stored: %+v ok=%v err=%v", row, ok, err)
	}
	if !strings.Contains(w.Body.String(), `"revision":1`) || strings.Contains(row.Doc, "revision\":1") {
		t.Fatalf("answer=%s doc=%s, want the new revision answered and kept out of the document", w.Body, row.Doc)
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
		"null":           {`null`, http.StatusBadRequest},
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
	const empty = `{"revision":2,"language":"","started":false,"completed":false,"answers":{}}`
	w := call(h, http.MethodDelete, "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != empty {
		t.Fatalf("delete: status=%d body=%s, want the empty profile at the next revision", w.Code, w.Body)
	}
	if w := call(h, http.MethodGet, ""); strings.TrimSpace(w.Body.String()) != empty {
		t.Fatalf("after delete: %s, want the same", w.Body)
	}
	// The browser that started over goes on from there; one with a copy from before is refused.
	if w := call(h, http.MethodPut, `{"revision":2,"started":true}`); w.Code != http.StatusOK {
		t.Errorf("save after delete: status=%d %s", w.Code, w.Body)
	}
	if w := call(h, http.MethodPut, `{"revision":1,"started":true,"answers":{"name":"Jan"}}`); w.Code != http.StatusConflict {
		t.Errorf("stale save after delete: status=%d, want 409", w.Code)
	}
}

func TestDeleteNothing(t *testing.T) {
	h, _ := rig(t)
	if w := call(h, http.MethodDelete, ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"revision":0`) {
		t.Fatalf("status=%d body=%s, want the empty profile at revision 0", w.Code, w.Body)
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
func (broken) SaveProfile(context.Context, string, int64, time.Time) (int64, bool, error) {
	return 0, false, errors.New("disk gone")
}
func (broken) DeleteProfile(context.Context, time.Time) (int64, error) {
	return 0, errors.New("disk gone")
}

// moved refuses every save as made from an older copy, and cannot say what is stored either.
type moved struct{ broken }

func (moved) SaveProfile(context.Context, string, int64, time.Time) (int64, bool, error) {
	return 0, false, nil
}

func TestConflictWithUnreadableStoreIs500(t *testing.T) {
	mux := http.NewServeMux()
	(&API{Store: moved{}}).Register(mux)
	if w := call(mux, http.MethodPut, `{"language":"de"}`); w.Code != http.StatusInternalServerError {
		t.Errorf("status=%d, want 500", w.Code)
	}
}

func TestPutFromAnOlderCopyIsRefused(t *testing.T) {
	h, _ := rig(t)
	if w := call(h, http.MethodPut, `{"revision":0,"started":true,"answers":{"name":"Jan"}}`); w.Code != http.StatusOK {
		t.Fatalf("first save: status=%d %s", w.Code, w.Body)
	}
	if w := call(h, http.MethodPut, `{"revision":1,"started":true,"answers":{"name":"Jan","canton":"BE"}}`); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `"revision":2`) {
		t.Fatalf("second save: status=%d %s", w.Code, w.Body)
	}
	// The other browser still holds revision 1 and only wants to switch the language.
	w := call(h, http.MethodPut, `{"revision":1,"language":"fr","started":true,"answers":{"name":"Jan"}}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("stale save: status=%d %s, want 409", w.Code, w.Body)
	}
	var stored Profile
	if err := json.Unmarshal(w.Body.Bytes(), &stored); err != nil {
		t.Fatal(err)
	}
	if stored.Revision != 2 || stored.Answers.Canton != "BE" || stored.Language != "" {
		t.Errorf("409 carries %+v, want the stored profile", stored)
	}
	if w := call(h, http.MethodGet, ""); !strings.Contains(w.Body.String(), `"canton":"BE"`) {
		t.Errorf("after the refusal: %s, want the newer answers kept", w.Body)
	}
	if w := call(h, http.MethodPut, `{"revision":-1}`); w.Code != http.StatusBadRequest {
		t.Errorf("negative revision: status=%d, want 400", w.Code)
	}
}

func getPension(h http.Handler) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/pension", nil))
	return w
}

func TestPension(t *testing.T) {
	h, _ := rig(t)
	if got := strings.TrimSpace(getPension(h).Body.String()); got != `{"revision":0}` {
		t.Fatalf("body=%s, want nothing compared on a fresh installation", got)
	}
	w := call(h, http.MethodPut, `{"pension":{"share":50,"return":0,"me":{"age":65,"capital":500000,"pension":30000}}}`)
	if w.Code != http.StatusOK {
		t.Fatalf("put: status=%d body=%s", w.Code, w.Body)
	}
	var c Comparison
	if err := json.Unmarshal(getPension(h).Body.Bytes(), &c); err != nil {
		t.Fatal(err)
	}
	if c.Revision != 1 || c.Me == nil || c.Partner != nil || c.Me.Rate != 600 || len(c.Me.Variants) != 3 {
		t.Fatalf("got %+v, want one person compared at revision 1", c)
	}
	if v := c.Me.Variants[1]; v.Pension != 15_000 || v.Capital != 250_000 || v.Lasts != 81 {
		t.Errorf("mix = %+v", v)
	}
}

func TestPensionOfACoupleOnly(t *testing.T) {
	h, _ := rig(t)
	figures := `"pension":{"share":50,"return":0,"me":{"age":65,"capital":500000,"pension":30000},
		"partner":{"age":64,"capital":200000,"pension":11000}}`
	for household, partner := range map[string]bool{"married": true, "unmarried": true, "single": false} {
		w := call(h, http.MethodGet, "")
		var p Profile
		if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf(`{"revision":%d,"answers":{"household":%q},%s}`, p.Revision, household, figures)
		if w := call(h, http.MethodPut, body); w.Code != http.StatusOK {
			t.Fatalf("%s: put: status=%d body=%s", household, w.Code, w.Body)
		}
		var c Comparison
		if err := json.Unmarshal(getPension(h).Body.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		if (c.Partner != nil) != partner || (c.Household != nil) != partner || c.Me == nil {
			t.Errorf("%s: got %+v, want partner compared: %v", household, c, partner)
		}
	}
}

func TestPensionStoreFailureIs500(t *testing.T) {
	mux := http.NewServeMux()
	(&API{Store: broken{}}).Register(mux)
	if w := getPension(mux); w.Code != http.StatusInternalServerError {
		t.Errorf("status=%d, want 500", w.Code)
	}
}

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
