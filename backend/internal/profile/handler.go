package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/trick77/ship/kit/httpx"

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
