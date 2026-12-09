package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/trick77/ship/kit/httpx"

	"github.com/trick77/fyrabig/backend/internal/store"
)

// maxBody bounds a profile: a full one is under 2 kB.
const maxBody = 64 << 10

// Store is what the handlers need of the database (store.Store).
type Store interface {
	Profile(ctx context.Context) (store.ProfileRow, bool, error)
	SaveProfile(ctx context.Context, doc string, from int64, now time.Time) (rev int64, ok bool, err error)
	DeleteProfile(ctx context.Context) error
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
	if err := dec.Decode(&p); err != nil {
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
	now := time.Now
	if a.Now != nil {
		now = a.Now
	}
	rev, ok, err := a.Store.SaveProfile(r.Context(), string(doc), from, now())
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

// delete starts over: the profile is gone, the next get answers an empty one.
func (a *API) delete(w http.ResponseWriter, r *http.Request) {
	if err := a.Store.DeleteProfile(r.Context()); err != nil {
		httpx.ServerError(w, r, err, "could not delete the profile")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
