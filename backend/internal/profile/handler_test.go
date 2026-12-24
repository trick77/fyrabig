package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/trick77/ship/kit/logging"

	"github.com/trick77/fyrabig/backend/internal/account"
	"github.com/trick77/fyrabig/backend/internal/ahv"
	"github.com/trick77/fyrabig/backend/internal/deadlines"
	"github.com/trick77/fyrabig/backend/internal/store"
)

// owner is the account every request of these tests is signed in as: the first one a fresh store gives out.
const owner int64 = 1

// signedIn stands in for the sign-in: it puts owner on the request, as account.API.Require does.
func signedIn(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(account.WithID(r.Context(), owner)))
	})
}

// seed registers owner in a fresh store.
func seed(t *testing.T, st *store.Store) {
	t.Helper()
	id, ok, err := st.CreateAccount(t.Context(), store.NewAccount{Email: "jan@example.com", PasswordHash: "p",
		RecoveryHash: "r"}, time.Now())
	if err != nil || !ok || id != owner {
		t.Fatalf("account: id=%d ok=%v err=%v", id, ok, err)
	}
}

func rig(t *testing.T) (http.Handler, *store.Store) {
	t.Helper()
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), store.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	seed(t, st)
	mux := http.NewServeMux()
	api := &API{Store: st, Now: func() time.Time { return time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC) }}
	api.Register(mux, signedIn)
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
	row, ok, err := st.Profile(t.Context(), owner)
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
	if _, ok, _ := st.Profile(t.Context(), owner); ok {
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

func (b broken) Profile(context.Context, int64) (store.ProfileRow, bool, error) {
	if b.doc != "" {
		return store.ProfileRow{Doc: b.doc}, true, nil
	}
	return store.ProfileRow{}, false, errors.New("disk gone")
}
func (broken) SaveProfile(context.Context, int64, string, int64, time.Time) (int64, bool, error) {
	return 0, false, errors.New("disk gone")
}
func (broken) DeleteProfile(context.Context, int64, time.Time) (int64, error) {
	return 0, errors.New("disk gone")
}

// moved refuses every save as made from an older copy, and cannot say what is stored either.
type moved struct{ broken }

func (moved) SaveProfile(context.Context, int64, string, int64, time.Time) (int64, bool, error) {
	return 0, false, nil
}

func TestWithoutTheGuardNothingIsServed(t *testing.T) {
	_, st := rig(t)
	mux := http.NewServeMux()
	// Mounted bare, by mistake: no route may fall back to somebody's profile.
	(&API{Store: st}).Register(mux, func(h http.Handler) http.Handler { return h })
	for _, c := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/profile", ""},
		{http.MethodPut, "/api/profile", `{"language":"de"}`},
		{http.MethodDelete, "/api/profile", ""},
		{http.MethodGet, "/api/pension", ""},
		{http.MethodGet, "/api/ahv", ""},
		{http.MethodGet, "/api/deadlines", ""},
		{http.MethodGet, "/api/taxes", ""},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))
		if w.Code != http.StatusInternalServerError {
			t.Errorf("%s %s: status=%d, want 500", c.method, c.path, w.Code)
		}
	}
	if _, ok, _ := st.Profile(t.Context(), owner); ok {
		t.Error("a request without an account wrote a profile")
	}
}

func TestBehindTheSignIn(t *testing.T) {
	_, st := rig(t)
	accounts, err := account.New(account.Options{
		Store: st, Key: []byte("0123456789abcdef0123456789abcdef"), Open: true, Document: Document,
	})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	accounts.Register(mux)
	(&API{Store: st}).Register(mux, accounts.Require)
	do := func(cookie *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	for _, c := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/profile", ""},
		{http.MethodPut, "/api/profile", `{"language":"de"}`},
		{http.MethodDelete, "/api/profile", ""},
		{http.MethodGet, "/api/pension", ""},
		{http.MethodGet, "/api/ahv", ""},
		{http.MethodGet, "/api/deadlines", ""},
		{http.MethodGet, "/api/taxes", ""},
		{http.MethodGet, "/api/municipalities?canton=ZH", ""},
	} {
		if w := do(nil, c.method, c.path, c.body); w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without a session: status=%d, want 401", c.method, c.path, w.Code)
		}
	}

	// Two households: each registers with its conversation and reads back its own, never the other's.
	register := func(email, name string) *http.Cookie {
		t.Helper()
		w := do(nil, http.MethodPost, "/api/account", fmt.Sprintf(
			`{"email":%q,"password":"correct horse","profile":{"language":"de","started":true,"answers":{"name":%q}}}`,
			email, name))
		if w.Code != http.StatusCreated || len(w.Result().Cookies()) != 1 {
			t.Fatalf("register %s: status=%d body=%s", email, w.Code, w.Body)
		}
		return w.Result().Cookies()[0]
	}
	ida, eva := register("ida@example.com", "Ida"), register("eva@example.com", "Eva")
	for cookie, name := range map[*http.Cookie]string{ida: "Ida", eva: "Eva"} {
		w := do(cookie, http.MethodGet, "/api/profile", "")
		var p Profile
		if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil || w.Code != http.StatusOK || p.Answers.Name != name || p.Revision != 1 {
			t.Errorf("%s: status=%d body=%s err=%v", name, w.Code, w.Body, err)
		}
	}
	if w := do(ida, http.MethodDelete, "/api/profile", ""); w.Code >= 300 {
		t.Fatalf("ida starts over: status=%d body=%s", w.Code, w.Body)
	}
	if w := do(eva, http.MethodGet, "/api/profile", ""); !strings.Contains(w.Body.String(), `"name":"Eva"`) {
		t.Errorf("eva after ida started over: %s", w.Body)
	}
}

func TestDocument(t *testing.T) {
	// What a registration brings: validated like a save, the revision it claims dropped.
	doc, err := Document(json.RawMessage(`{"revision":7,"language":"fr","started":true,"answers":{"name":" Jan "}}`))
	if err != nil || strings.Contains(doc, "revision\":7") || !strings.Contains(doc, `"name":"Jan"`) {
		t.Errorf("doc=%s err=%v", doc, err)
	}
	for _, bad := range []string{`null`, `[]`, `{"language":"xx"}`, `{"unknown":1}`} {
		if _, err := Document(json.RawMessage(bad)); err == nil {
			t.Errorf("%s: want an error", bad)
		}
	}
}

func TestConflictWithUnreadableStoreIs500(t *testing.T) {
	mux := http.NewServeMux()
	(&API{Store: moved{}}).Register(mux, signedIn)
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

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestTaxes(t *testing.T) {
	h, _ := rig(t)
	// Nothing entered: no variants, and what the result would be worked out with.
	if got := strings.TrimSpace(get(h, "/api/taxes").Body.String()); got != `{"revision":0,"cantonal":false,"municipal":false,"church":false,"editions":{"federal":2027}}` {
		t.Fatalf("body=%s", got)
	}
	assets := `"assets":[{"id":1,"owner":"me","kind":"pk","amount":500000,"year":2030},
		{"id":2,"owner":"partner","kind":"3a","label":" at the bank ","amount":500000,"year":2030}]`
	// The household decides who is taxed as one; the figures are package tax's (its tests work them out).
	for household, want := range map[string]struct {
		amount, federal int64
	}{
		"married":    {1_000_000, 23_000},
		"registered": {1_000_000, 23_000},
		"unmarried":  {1_000_000, 2 * 10_489},
		"single":     {500_000, 10_489},
	} {
		var p Profile
		if err := json.Unmarshal(call(h, http.MethodGet, "").Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf(`{"revision":%d,"answers":{"household":%q,"canton":"ZH"},
			"tax":{"municipality":261,"confession":"reformed","partnerConfession":"none",%s}}`, p.Revision, household, assets)
		w := call(h, http.MethodPut, body)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"label":"at the bank"`) {
			t.Fatalf("%s: put: status=%d body=%s", household, w.Code, w.Body)
		}
		var res Taxes
		if err := json.Unmarshal(get(h, "/api/taxes").Body.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if res.Revision != p.Revision+1 || !res.Cantonal || !res.Municipal || res.Plan == nil || res.Together == nil {
			t.Fatalf("%s: %+v", household, res)
		}
		if res.Plan.Amount != want.amount || res.Plan.Federal != want.federal || res.Plan.Municipality == 0 || res.Plan.Church == 0 {
			t.Errorf("%s: plan %+v, want %+v", household, res.Plan, want)
		}
	}
}

// Ticino converts a benefit into a pension by the age and sex of whoever draws: the answers of the conversation.
func TestTaxesTakeAgeAndSexAlong(t *testing.T) {
	h, _ := rig(t)
	tax := `"tax":{"municipality":5192,"confession":"none","assets":[{"id":1,"owner":"me","kind":"pk","amount":450000,"year":2026}]}`
	canton := func(answers string) (int64, bool) {
		t.Helper()
		var p Profile
		if err := json.Unmarshal(call(h, http.MethodGet, "").Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
		if w := call(h, http.MethodPut, fmt.Sprintf(`{"revision":%d,"answers":{%s},%s}`, p.Revision, answers, tax)); w.Code != http.StatusOK {
			t.Fatalf("put: status=%d body=%s", w.Code, w.Body)
		}
		var res Taxes
		if err := json.Unmarshal(get(h, "/api/taxes").Body.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if res.Plan == nil {
			t.Fatalf("no plan: %+v", res)
		}
		return res.Plan.Canton, res.NeedsBirth
	}
	// package tax works the figures out: a man of 60 owes 9 440 in 2026, a woman of the same age less.
	man, _ := canton(`"household":"single","canton":"TI","birth":"1966-05-01","sex":"male"`)
	woman, _ := canton(`"household":"single","canton":"TI","birth":"1966-05-01","sex":"female"`)
	if man != 9_440 || woman >= man {
		t.Errorf("man %d, woman %d", man, woman)
	}
	if got, needs := canton(`"household":"single","canton":"TI","birth":"1966-05-01"`); got != 0 || !needs {
		t.Errorf("no sex: canton %d, needs birth %v", got, needs)
	}
}

func TestMunicipalities(t *testing.T) {
	h, _ := rig(t)
	var d Directory
	if err := json.Unmarshal(get(h, "/api/municipalities?canton=ZH").Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d.AsOf != "2026-01-01" || len(d.Municipalities) != 160 || d.Municipalities[0].Name != "Aeugst am Albis" {
		t.Errorf("Zurich: as of %s, %d municipalities", d.AsOf, len(d.Municipalities))
	}
	// A canton there is none, or none asked for: an empty list, not null.
	for _, query := range []string{"?canton=XX", ""} {
		if got := get(h, "/api/municipalities"+query).Body.String(); !strings.Contains(got, `"municipalities":[]`) {
			t.Errorf("%q: %s", query, got)
		}
	}
}

func TestTaxesStoreFailureIs500(t *testing.T) {
	mux := http.NewServeMux()
	(&API{Store: broken{}}).Register(mux, signedIn)
	if w := get(mux, "/api/taxes"); w.Code != http.StatusInternalServerError {
		t.Errorf("status=%d, want 500", w.Code)
	}
}

func TestPensionStoreFailureIs500(t *testing.T) {
	mux := http.NewServeMux()
	(&API{Store: broken{}}).Register(mux, signedIn)
	if w := getPension(mux); w.Code != http.StatusInternalServerError {
		t.Errorf("status=%d, want 500", w.Code)
	}
}

func getAHV(t *testing.T, h http.Handler) Forecast {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/ahv", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("ahv: status=%d body=%s", w.Code, w.Body)
	}
	var f Forecast
	if err := json.Unmarshal(w.Body.Bytes(), &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// save stores body on top of whatever is there.
func save(t *testing.T, h http.Handler, body string) {
	t.Helper()
	var p Profile
	if err := json.Unmarshal(call(h, http.MethodGet, "").Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	body = fmt.Sprintf(`{"revision":%d,%s`, p.Revision, strings.TrimPrefix(strings.TrimSpace(body), "{"))
	if w := call(h, http.MethodPut, body); w.Code != http.StatusOK {
		t.Fatalf("put: status=%d body=%s", w.Code, w.Body)
	}
}

func TestAHV(t *testing.T) {
	h, _ := rig(t)
	if f := getAHV(t, h); f.Me != nil || f.Household != nil || f.Fund != nil || f.Year != 2026 || f.Maximum != 2520 {
		t.Fatalf("fresh installation: %+v", f)
	}

	// Known who, nothing entered: the reference age only.
	save(t, h, `{"answers":{"birth":"1966-03-15","sex":"male","household":"single"}}`)
	f := getAHV(t, h)
	if f.Revision != 1 || f.Me == nil || f.Me.From != "2031-04" || f.Me.Variants != nil || f.Household != nil {
		t.Fatalf("no pension yet: %+v", f)
	}

	save(t, h, `{"answers":{"birth":"1966-03-15","sex":"male","household":"single"},
		"ahv":{"me":{"pension":2000,"early":24,"late":60,"choice":"late"}},
		"pension":{"share":50,"return":0,"me":{"age":65,"capital":500000,"pension":30000}}}`)
	f = getAHV(t, h)
	if len(f.Me.Variants) != 3 || f.Me.Variants[0].Monthly != 1728 {
		t.Fatalf("variants: %+v", f.Me.Variants)
	}
	// Deferred five years: 2630 a month, 13 times a year; half the fund's pension stays in the mix.
	if f.Household == nil || f.Household.Yearly != 34190 || f.Fund == nil || *f.Fund != 15_000 {
		t.Fatalf("household %+v fund %v", f.Household, f.Fund)
	}
	if f.Total == nil || *f.Total != 49_190 {
		t.Errorf("total %v, want 49190", f.Total)
	}
}

func TestAHVOfAHousehold(t *testing.T) {
	entries := `"ahv":{"me":{"pension":2520,"early":24,"late":60},"partner":{"pension":2520,"early":24,"late":60}},
		"pension":{"share":50,"return":0,"me":{"age":65,"capital":500000,"pension":30000},
		"partner":{"age":64,"capital":200000,"pension":11000}}`
	cases := []struct {
		household string
		partner   bool
		monthly   int64
		fund      int64
	}{
		{"married", true, 3780, 20_500},
		{"registered", true, 3780, 20_500},
		{"unmarried", true, 5040, 20_500},
		// A former partner's entries stay in the document and count for nothing.
		{"single", false, 2520, 15_000},
	}
	for _, c := range cases {
		h, _ := rig(t)
		save(t, h, fmt.Sprintf(`{"answers":{"birth":"1966-03-15","sex":"male","household":%q,
			"partnerBirth":"1970-07-01","partnerSex":"female"},%s}`, c.household, entries))
		f := getAHV(t, h)
		if (f.Partner != nil) != c.partner || f.Household == nil || f.Household.Monthly != c.monthly {
			t.Errorf("%s: partner %v household %+v", c.household, f.Partner, f.Household)
		}
		if f.Fund == nil || *f.Fund != c.fund {
			t.Errorf("%s: fund %v, want %d", c.household, f.Fund, c.fund)
		}
	}
}

func TestAHVLeavesAHalfEnteredFundOut(t *testing.T) {
	h, _ := rig(t)
	// The partner's statement lacks its pension: no fund figure rather than one person's.
	save(t, h, `{"answers":{"birth":"1966-03-15","sex":"male","household":"married",
		"partnerBirth":"1970-07-01","partnerSex":"female"},
		"ahv":{"me":{"pension":2000,"early":24,"late":60},"partner":{"pension":1800,"early":24,"late":60}},
		"pension":{"share":50,"return":0,"me":{"age":65,"capital":500000,"pension":30000},
		"partner":{"age":64,"capital":200000,"pension":0}}}`)
	f := getAHV(t, h)
	if f.Household == nil || f.Fund != nil || f.Total != nil {
		t.Errorf("household %+v fund %v total %v", f.Household, f.Fund, f.Total)
	}
}

func TestAHVWaitsForThePartner(t *testing.T) {
	h, _ := rig(t)
	// The partner's sex is not asked yet: no reference age for her, and no sum for the couple.
	save(t, h, `{"answers":{"birth":"1966-03-15","sex":"male","household":"married","partnerBirth":"1970-07-01"},
		"ahv":{"me":{"pension":2000,"early":24,"late":60},"partner":{"pension":1800,"early":24,"late":60}}}`)
	f := getAHV(t, h)
	if f.Me == nil || len(f.Me.Variants) != 3 || f.Partner != nil || f.Household != nil {
		t.Errorf("got %+v", f)
	}
}

func getDeadlines(t *testing.T, h http.Handler) Deadlines {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/deadlines", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("deadlines: status=%d body=%s", w.Code, w.Body)
	}
	var d Deadlines
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

// dated answers the month of the entry with that code, "" when the list has none.
func dated(p *deadlines.Person, code string) string {
	for _, e := range p.Dates {
		if e.Code == code {
			return e.Month
		}
	}
	return ""
}

func TestDeadlines(t *testing.T) {
	h, _ := rig(t)
	if d := getDeadlines(t, h); d.Me != nil || d.Partner != nil || d.Today != "2026-12" {
		t.Fatalf("fresh installation: %+v", d)
	}

	// Alone, everything is ticked under me; the fund's earliest month is over.
	save(t, h, `{"answers":{"birth":"1966-03-15","sex":"male","household":"single",
		"inventory":{"me":["pk","3a"]},"docs":{"me":["ahv_forecast"]}},
		"ahv":{"me":{"pension":2000,"early":15,"late":60,"choice":"early"}}}`)
	d := getDeadlines(t, h)
	if d.Revision != 1 || d.Partner != nil || d.Me == nil || d.Me.Draw != ahv.Early {
		t.Fatalf("alone: %+v", d)
	}
	if got := dated(d.Me, deadlines.AHVApply); got != "2029-12" {
		t.Errorf("apply by %q, want 2029-12", got)
	}
	if got := dated(d.Me, deadlines.Pillar3aEarliest); got != "2026-03" {
		t.Errorf("3a from %q, want 2026-03", got)
	}
	if first := d.Me.Dates[0]; first.Code != deadlines.FundEarliest || first.State != deadlines.Since {
		t.Errorf("first entry %+v, want the fund's earliest month, open since", first)
	}
	if !reflect.DeepEqual(d.Me.Open, []string{deadlines.FundCapital}) {
		t.Errorf("open %v", d.Me.Open)
	}
}

func TestDeadlinesKnowTheForecastByItsFigure(t *testing.T) {
	h, _ := rig(t)
	// Not ticked among the documents, but its pension is entered on the AHV page: nothing to order.
	save(t, h, `{"answers":{"birth":"1966-03-15","sex":"male","household":"single","docs":{"me":[]}},
		"ahv":{"me":{"pension":2000,"early":24,"late":60}}}`)
	if d := getDeadlines(t, h); len(d.Me.Open) != 0 {
		t.Errorf("open %v, want nothing", d.Me.Open)
	}
	save(t, h, `{"answers":{"birth":"1966-03-15","sex":"male","household":"single","docs":{"me":[]}},
		"ahv":{"me":{"pension":0,"early":24,"late":60}}}`)
	if d := getDeadlines(t, h); !reflect.DeepEqual(d.Me.Open, []string{deadlines.AHVForecast}) {
		t.Errorf("open %v, want the forecast", d.Me.Open)
	}
}

func TestDeadlinesTurnTheMonthInSwissTime(t *testing.T) {
	st, err := store.Open(t.Context(), filepath.Join(t.TempDir(), store.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	seed(t, st)
	mux := http.NewServeMux()
	// Half past midnight on 1 January in Switzerland, still December for a server on UTC.
	api := &API{Store: st, Now: func() time.Time { return time.Date(2029, 12, 31, 23, 30, 0, 0, time.UTC) }}
	api.Register(mux, signedIn)
	save(t, mux, `{"answers":{"birth":"1966-03-15","sex":"male","household":"single"},
		"ahv":{"me":{"pension":2000,"early":15,"late":60,"choice":"early"}}}`)
	d := getDeadlines(t, mux)
	if d.Today != "2030-01" {
		t.Errorf("today %q, want 2030-01", d.Today)
	}
	for _, e := range d.Me.Dates {
		if e.Code == deadlines.AHVApply && e.State != deadlines.Over {
			t.Errorf("the last day to register was 31 December: %+v", e)
		}
	}
}

func TestDeadlinesOfACouple(t *testing.T) {
	h, _ := rig(t)
	// Each one's own ticks count: he has a fund and the forecast, she vested benefits and no forecast.
	save(t, h, `{"answers":{"birth":"1966-03-15","sex":"male","household":"married",
		"partnerBirth":"1970-07-01","partnerSex":"female",
		"inventory":{"me":["pk"],"partner":["fz"],"shared":["home"]},
		"docs":{"me":["ahv_forecast"],"partner":[],"shared":[]}},
		"ahv":{"partner":{"pension":0,"early":24,"late":24,"choice":"late"}}}`)
	d := getDeadlines(t, h)
	if d.Me == nil || d.Partner == nil {
		t.Fatalf("got %+v", d)
	}
	if !reflect.DeepEqual(d.Me.Open, []string{deadlines.FundCapital, deadlines.FundConsent}) {
		t.Errorf("me: open %v", d.Me.Open)
	}
	if !reflect.DeepEqual(d.Partner.Open, []string{deadlines.AHVForecast, deadlines.VestedConsent}) {
		t.Errorf("partner: open %v", d.Partner.Open)
	}
	// 65 in July 2035, deferred by two years.
	if d.Partner.Draw != ahv.Late || dated(d.Partner, deadlines.AHVStart) != "2037-08" {
		t.Errorf("partner: %+v", d.Partner)
	}
	if dated(d.Me, deadlines.VestedDue) != "" || dated(d.Partner, deadlines.FundEarliest) != "" {
		t.Errorf("the other one's assets are listed: me %+v partner %+v", d.Me.Dates, d.Partner.Dates)
	}
}

func TestDeadlinesWithoutAPartner(t *testing.T) {
	h, _ := rig(t)
	// Unmarried: no consent. A partner whose sex is not asked yet has no list.
	save(t, h, `{"answers":{"birth":"1966-03-15","sex":"male","household":"unmarried","partnerBirth":"1970-07-01",
		"inventory":{"me":["pk"],"partner":["pk"]}}}`)
	d := getDeadlines(t, h)
	if d.Partner != nil || !reflect.DeepEqual(d.Me.Open, []string{deadlines.AHVForecast, deadlines.FundCapital}) {
		t.Errorf("got partner %+v, me open %v", d.Partner, d.Me.Open)
	}
	// Alone again: the former partner's answers stay in the document and count for nothing.
	save(t, h, `{"answers":{"birth":"1966-03-15","sex":"male","household":"single","partnerBirth":"1970-07-01",
		"partnerSex":"female"}}`)
	if d := getDeadlines(t, h); d.Partner != nil {
		t.Errorf("alone, yet a partner: %+v", d.Partner)
	}
}

func TestDeadlinesStoreFailureIs500(t *testing.T) {
	mux := http.NewServeMux()
	(&API{Store: broken{}}).Register(mux, signedIn)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/deadlines", nil))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status=%d, want 500", w.Code)
	}
}

func TestAHVStoreFailureIs500(t *testing.T) {
	mux := http.NewServeMux()
	(&API{Store: broken{}}).Register(mux, signedIn)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/ahv", nil))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status=%d, want 500", w.Code)
	}
}

// The log gets the place of the damage, never the household's figures or names.
func TestBrokenDocumentIsLoggedWithoutItsValues(t *testing.T) {
	for name, tc := range map[string]struct{ doc, secret, want string }{
		"fraction": {`{"pension":{"me":{"capital":654321.5}}}`, "654321", "pension.me.capital is no int64"},
		"text":     {`{"started":"Muster"}`, "Muster", "started is no bool"},
		"cut":      {`{"answers":{"name":"Muster`, "Muster", "malformed JSON at byte"},
		"garbled":  {`Muster`, "M", "malformed JSON at byte 1"},
	} {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			prev := slog.Default()
			t.Cleanup(func() { slog.SetDefault(prev) })
			if _, err := logging.Setup(logging.Options{Format: logging.ECS, Service: "test", Writer: &buf}); err != nil {
				t.Fatal(err)
			}
			mux := http.NewServeMux()
			(&API{Store: broken{doc: tc.doc}}).Register(mux, signedIn)
			w := call(mux, http.MethodGet, "")
			if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "stored profile") {
				t.Errorf("status=%d body=%s, want a 500 without the cause", w.Code, w.Body)
			}
			var line map[string]any
			if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
				t.Fatalf("%v: %s", err, buf.String())
			}
			msg, _ := line["error.message"].(string)
			if line["message"] != "request failed" || !strings.Contains(msg, tc.want) || strings.Contains(msg, tc.secret) {
				t.Errorf("line=%s, want %q and no %q", buf.String(), tc.want, tc.secret)
			}
		})
	}
	// Anything else encoding/json may report is not quoted either.
	if err := docError(errors.New("bad value 654321")); strings.Contains(err.Error(), "654321") {
		t.Errorf("err=%v quotes the value", err)
	}
}

func TestStoreFailureIs500(t *testing.T) {
	for name, b := range map[string]broken{"failing": {}, "corrupt": {doc: "not json"}} {
		mux := http.NewServeMux()
		(&API{Store: b}).Register(mux, signedIn)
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
