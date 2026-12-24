package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // the zone data for zurich, whatever the machine has installed

	"github.com/trick77/ship/kit/httpx"

	"github.com/trick77/fyrabig/backend/internal/account"
	"github.com/trick77/fyrabig/backend/internal/ahv"
	"github.com/trick77/fyrabig/backend/internal/deadlines"
	"github.com/trick77/fyrabig/backend/internal/pension"
	"github.com/trick77/fyrabig/backend/internal/store"
	"github.com/trick77/fyrabig/backend/internal/tax"
)

// maxBody bounds a profile: a full one is under 2 kB.
const maxBody = 64 << 10

// Store is what the handlers need of the database (store.Store).
type Store interface {
	Profile(ctx context.Context, account int64) (store.ProfileRow, bool, error)
	SaveProfile(ctx context.Context, account int64, doc string, from int64, now time.Time) (rev int64, ok bool, err error)
	DeleteProfile(ctx context.Context, account int64, now time.Time) (rev int64, err error)
}

// API serves the profile of the account that is signed in.
type API struct {
	Store Store
	// Now stamps a save; nil means time.Now.
	Now func() time.Time
}

// Register mounts the profile's routes on mux, each behind guard: the sign-in, which puts the account on the request
// (account.API.Require). There is no profile without an account.
func (a *API) Register(mux *http.ServeMux, guard func(http.Handler) http.Handler) {
	for pattern, h := range map[string]http.HandlerFunc{
		"GET /api/profile":    a.get,
		"PUT /api/profile":    a.put,
		"DELETE /api/profile": a.delete,
		"GET /api/pension":    a.pension,
		"GET /api/ahv":        a.ahv,
		"GET /api/deadlines":  a.deadlines,
		"GET /api/taxes":      a.taxes,
		// Behind the sign-in like the rest, though it is the same list for everyone: nothing here is public.
		"GET /api/municipalities": municipalities,
	} {
		mux.Handle(pattern, guard(h))
	}
}

// errNoAccount is a route mounted without its guard: a programmer error, answered as a 500 rather than with
// somebody's profile.
var errNoAccount = errors.New("no account on the request")

// Comparison is the pension comparison of the stored profile, with the revision it was worked out from: the client
// can tell an answer that is older than what it shows.
type Comparison struct {
	Revision int64 `json:"revision"`
	pension.Result
}

// pension answers pension or capital for the figures the profile holds; empty as long as there are none.
func (a *API) pension(w http.ResponseWriter, r *http.Request) {
	p, err := a.load(r.Context())
	if err != nil {
		httpx.ServerError(w, r, err, "could not read the profile")
		return
	}
	c := Comparison{Revision: p.Revision}
	if p.Pension != nil {
		in := *p.Pension
		// Figures entered for a partner stay in the document when the household becomes one person; they are not
		// part of that household's comparison.
		if h := p.Answers.Household; h == "" || h == "single" {
			in.Partner = nil
		}
		c.Result = pension.Compare(in)
	}
	httpx.WriteJSON(w, http.StatusOK, c)
}

// Forecast is the AHV pensions of the stored profile, with the revision it was worked out from.
type Forecast struct {
	Revision int64 `json:"revision"`
	ahv.Result
	// Fund is what the pension funds pay a year in the mix the household chose under pension or capital; nil until
	// everyone's statement is entered.
	Fund *int64 `json:"fund,omitempty"`
	// Total is the household's AHV pensions and Fund together, a year; nil unless both are there.
	Total *int64 `json:"total,omitempty"`
}

// ahv answers the AHV pensions drawn earlier or later. Whoever's date of birth or sex the conversation has not asked
// yet is left out.
func (a *API) ahv(w http.ResponseWriter, r *http.Request) {
	p, err := a.load(r.Context())
	if err != nil {
		httpx.ServerError(w, r, err, "could not read the profile")
		return
	}
	in := ahv.Inputs{}
	if p.AHV != nil {
		in = *p.AHV
	}
	ans := p.Answers
	alone := ans.Household == "" || ans.Household == "single"
	var partner *ahv.Subject
	if !alone {
		partner = subject(ans.PartnerBirth, ans.PartnerSex, in.Partner)
	}
	joint := ans.Household == "married" || ans.Household == "registered"
	f := Forecast{
		Revision: p.Revision,
		Result:   ahv.Compare(subject(ans.Birth, ans.Sex, in.Me), partner, joint, a.now().Year()),
	}
	if p.Pension != nil {
		funds := *p.Pension
		if alone {
			funds.Partner = nil
		}
		c := pension.Compare(funds)
		people := []*pension.PersonResult{c.Me}
		if !alone {
			people = append(people, c.Partner)
		}
		// Everyone's or none: a sum that leaves one statement out would read as the household's.
		if !slices.Contains(people, nil) {
			var fund int64
			for _, person := range people {
				// The mix is the middle one of the three variants.
				fund += person.Variants[1].Pension
			}
			f.Fund = &fund
		}
	}
	if f.Household != nil && f.Fund != nil {
		total := f.Household.Yearly + *f.Fund
		f.Total = &total
	}
	httpx.WriteJSON(w, http.StatusOK, f)
}

// zurich is the time zone the deadlines are read in: the household's, wherever the server runs. The zone data is
// compiled in (time/tzdata), the image has none.
var zurich = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Zurich")
	if err != nil {
		panic(err)
	}
	return loc
}()

// Deadlines is what the people of the stored profile have to do by when, with the revision it was read from.
type Deadlines struct {
	Revision int64 `json:"revision"`
	// Today is the month the list was read in (YYYY-MM): what lies before it is marked as past.
	Today   string            `json:"today"`
	Me      *deadlines.Person `json:"me,omitempty"`
	Partner *deadlines.Person `json:"partner,omitempty"`
}

// deadlines answers each person's dates. Whoever's date of birth or sex the conversation has not asked yet is left
// out.
func (a *API) deadlines(w http.ResponseWriter, r *http.Request) {
	p, err := a.load(r.Context())
	if err != nil {
		httpx.ServerError(w, r, err, "could not read the profile")
		return
	}
	in := ahv.Inputs{}
	if p.AHV != nil {
		in = *p.AHV
	}
	ans := p.Answers
	// The month turns when it does for the household, not for the server's clock.
	now := a.now().In(zurich)
	joint := ans.Household == "married" || ans.Household == "registered"
	person := func(birth, sex string, entered *ahv.Person, has func(*Groups) []string) *deadlines.Person {
		ticked := func(g *Groups, code string) bool { return g != nil && slices.Contains(has(g), code) }
		return deadlines.List(&deadlines.Subject{
			Subject:  *subject(birth, sex, entered),
			Fund:     ticked(ans.Inventory, "pk"),
			Pillar3a: ticked(ans.Inventory, "3a"),
			Vested:   ticked(ans.Inventory, "fz"),
			// Its figure entered on the AHV page, the forecast is at hand, ticked or not.
			Forecast: ticked(ans.Docs, "ahv_forecast") || entered != nil && entered.Pension > 0,
		}, joint, now)
	}
	d := Deadlines{
		Revision: p.Revision,
		Today:    now.Format("2006-01"),
		Me:       person(ans.Birth, ans.Sex, in.Me, func(g *Groups) []string { return g.Me }),
	}
	if ans.Household != "" && ans.Household != "single" {
		d.Partner = person(ans.PartnerBirth, ans.PartnerSex, in.Partner, func(g *Groups) []string { return g.Partner })
	}
	httpx.WriteJSON(w, http.StatusOK, d)
}

// Taxes is the tax on the capital withdrawals of the stored profile, with the revision it was worked out from.
type Taxes struct {
	Revision int64 `json:"revision"`
	tax.Result
}

// taxes answers what drawing the entered assets as capital costs in tax, in the household's years and all at once.
func (a *API) taxes(w http.ResponseWriter, r *http.Request) {
	p, err := a.load(r.Context())
	if err != nil {
		httpx.ServerError(w, r, err, "could not read the profile")
		return
	}
	in := tax.Inputs{}
	if p.Tax != nil {
		in = *p.Tax
	}
	ans := p.Answers
	h := ans.Household
	people := map[string]tax.Person{}
	for owner, who := range map[string][2]string{tax.Me: {ans.Birth, ans.Sex}, tax.Partner: {ans.PartnerBirth, ans.PartnerSex}} {
		if person, ok := personOf(who[0], who[1]); ok {
			people[owner] = person
		}
	}
	httpx.WriteJSON(w, http.StatusOK, Taxes{Revision: p.Revision, Result: tax.Compare(in, tax.Household{
		Canton: ans.Canton,
		Couple: h != "" && h != "single",
		Joint:  h == "married" || h == "registered",
		People: people,
	})})
}

// personOf is someone's year of birth and sex as package tax takes them; not ok while the birth is unanswered.
func personOf(birth, sex string) (tax.Person, bool) {
	d, err := time.Parse(time.DateOnly, birth)
	if err != nil {
		return tax.Person{}, false
	}
	return tax.Person{Born: d.Year(), Sex: sex}, true
}

// Directory is the municipalities of one canton, with the day the official directory was read.
type Directory struct {
	AsOf           string             `json:"asOf"`
	Municipalities []tax.Municipality `json:"municipalities"`
}

// municipalities answers the official directory's entries for ?canton=, by BFS number; none for a canton there is
// none.
func municipalities(w http.ResponseWriter, r *http.Request) {
	list := tax.Municipalities(r.URL.Query().Get("canton"))
	if list == nil {
		list = []tax.Municipality{}
	}
	httpx.WriteJSON(w, http.StatusOK, Directory{AsOf: tax.MunicipalitiesAsOf(), Municipalities: list})
}

// subject is a person for the AHV calculation. Without a date of birth or sex it comes back unknown rather than
// nil: the person is part of the household all the same.
func subject(birth, sex string, in *ahv.Person) *ahv.Subject {
	s := &ahv.Subject{Female: sex == Female}
	if in != nil {
		s.Person = *in
	}
	if d, err := time.Parse(time.DateOnly, birth); err == nil && sex != "" {
		s.Birth = d
	}
	return s
}

// get answers the stored profile, or an empty one when nothing was saved yet: a fresh installation is not an error.
func (a *API) get(w http.ResponseWriter, r *http.Request) {
	p, err := a.load(r.Context())
	if err != nil {
		httpx.ServerError(w, r, err, "could not read the profile")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (a *API) load(ctx context.Context) (Profile, error) {
	var p Profile
	id, ok := account.ID(ctx)
	if !ok {
		return p, errNoAccount
	}
	row, ok, err := a.Store.Profile(ctx, id)
	if err != nil || !ok {
		return p, err
	}
	if err := json.Unmarshal([]byte(row.Doc), &p); err != nil {
		return p, docError(err)
	}
	p.Revision = row.Revision
	return p, nil
}

// docError says where a stored document is broken without quoting it: the error ends up in the log, and
// encoding/json's own names the value, which is an amount or an answer of the household.
func docError(err error) error {
	var (
		wrongType *json.UnmarshalTypeError
		syntax    *json.SyntaxError
	)
	switch {
	case errors.As(err, &wrongType):
		return fmt.Errorf("stored profile: %s is no %s", wrongType.Field, wrongType.Type)
	case errors.As(err, &syntax):
		return fmt.Errorf("stored profile: malformed JSON at byte %d", syntax.Offset)
	}
	return errors.New("stored profile: unreadable")
}

// Parse reads a profile as a client sends it and reports what is wrong with it.
func Parse(raw json.RawMessage) (Profile, error) {
	// Strict: a field this version does not know is a client out of step with the server, not something to drop
	// silently from the household's data.
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var p Profile
	// null decodes into anything without an error, and would be stored as an empty profile.
	if err := dec.Decode(&p); err != nil || !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
		return p, errors.New("malformed profile")
	}
	p.Normalize()
	if err := p.Validate(); err != nil {
		return p, errors.New(strings.ReplaceAll(err.Error(), "\n", "; "))
	}
	return p, nil
}

// document is the profile as the store holds it. The revision is the row's own column; the document does not repeat
// it.
func (p Profile) document() (string, error) {
	p.Revision = 0
	doc, err := json.Marshal(p)
	return string(doc), err
}

// Document answers the profile a registration brings as it is stored. It comes from a browser that had no account
// yet and so no revision to name: whatever it says there is dropped.
func Document(raw json.RawMessage) (string, error) {
	p, err := Parse(raw)
	if err != nil {
		return "", err
	}
	return p.document()
}

// put replaces the profile with the request's and answers it as stored. The request names the revision it was made
// from; when the stored one has moved on, the answer is 409 with the stored profile, for the client to show.
func (a *API) put(w http.ResponseWriter, r *http.Request) {
	var raw json.RawMessage
	if !httpx.DecodeJSON(w, r, &raw, maxBody) {
		return
	}
	p, err := Parse(raw)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, ok := account.ID(r.Context())
	if !ok {
		httpx.ServerError(w, r, errNoAccount, "could not save the profile")
		return
	}
	from := p.Revision
	doc, err := p.document()
	if err != nil {
		httpx.ServerError(w, r, err, "could not save the profile")
		return
	}
	rev, ok, err := a.Store.SaveProfile(r.Context(), id, doc, from, a.now())
	if err != nil {
		httpx.ServerError(w, r, err, "could not save the profile")
		return
	}
	if !ok {
		stored, err := a.load(r.Context())
		if err != nil {
			httpx.ServerError(w, r, err, "could not read the profile")
			return
		}
		httpx.WriteJSON(w, http.StatusConflict, stored)
		return
	}
	p.Revision = rev
	httpx.WriteJSON(w, http.StatusOK, p)
}

// delete starts over and answers the empty profile, at the revision the next save has to name: the count goes on
// (store.DeleteProfile).
func (a *API) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := account.ID(r.Context())
	if !ok {
		httpx.ServerError(w, r, errNoAccount, "could not delete the profile")
		return
	}
	rev, err := a.Store.DeleteProfile(r.Context(), id, a.now())
	if err != nil {
		httpx.ServerError(w, r, err, "could not delete the profile")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, Profile{Revision: rev})
}

func (a *API) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}
