package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // the zone data for zurich, whatever the machine has installed

	"github.com/trick77/ship/kit/httpx"

	"github.com/trick77/fyrabig/backend/internal/ahv"
	"github.com/trick77/fyrabig/backend/internal/deadlines"
	"github.com/trick77/fyrabig/backend/internal/pension"
	"github.com/trick77/fyrabig/backend/internal/store"
)

// maxBody bounds a profile: a full one is under 2 kB.
const maxBody = 64 << 10

// Store is what the handlers need of the database (store.Store).
type Store interface {
	Profile(ctx context.Context) (store.ProfileRow, bool, error)
	SaveProfile(ctx context.Context, doc string, from int64, now time.Time) (rev int64, ok bool, err error)
	DeleteProfile(ctx context.Context, now time.Time) (rev int64, err error)
}

// API serves the profile.
type API struct {
	Store Store
	// Now stamps a save; nil means time.Now.
	Now func() time.Time
}

// Register mounts the profile's routes on mux.
func (a *API) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/profile", a.get)
	mux.HandleFunc("PUT /api/profile", a.put)
	mux.HandleFunc("DELETE /api/profile", a.delete)
	mux.HandleFunc("GET /api/pension", a.pension)
	mux.HandleFunc("GET /api/ahv", a.ahv)
	mux.HandleFunc("GET /api/deadlines", a.deadlines)
}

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
	row, ok, err := a.Store.Profile(ctx)
	if err != nil || !ok {
		return p, err
	}
	if err := json.Unmarshal([]byte(row.Doc), &p); err != nil {
		return p, err
	}
	p.Revision = row.Revision
	return p, nil
}

// put replaces the profile with the request's and answers it as stored. The request names the revision it was made
// from; when the stored one has moved on, the answer is 409 with the stored profile, for the client to show.
func (a *API) put(w http.ResponseWriter, r *http.Request) {
	var raw json.RawMessage
	if !httpx.DecodeJSON(w, r, &raw, maxBody) {
		return
	}
	// Strict: a field this version does not know is a client out of step with the server, not something to drop
	// silently from the household's data.
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var p Profile
	// null decodes into anything without an error, and would be stored as an empty profile.
	if err := dec.Decode(&p); err != nil || !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
		httpx.WriteError(w, http.StatusBadRequest, "malformed profile")
		return
	}
	p.Normalize()
	if err := p.Validate(); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, strings.ReplaceAll(err.Error(), "\n", "; "))
		return
	}
	from := p.Revision
	// The revision is the row's own column; the document does not repeat it.
	p.Revision = 0
	doc, err := json.Marshal(p)
	if err != nil {
		httpx.ServerError(w, r, err, "could not save the profile")
		return
	}
	rev, ok, err := a.Store.SaveProfile(r.Context(), string(doc), from, a.now())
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
	rev, err := a.Store.DeleteProfile(r.Context(), a.now())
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
