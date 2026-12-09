package app

import (
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"

	"github.com/trick77/ship/kit/httpx"
)

// Routes are the handlers Build mounts; nil ones are left out (tests).
type Routes struct {
	// UI serves the single-page app on every path outside /api (web.Handler).
	UI http.Handler
	// API mounts the JSON routes under /api/.
	API func(mux *http.ServeMux)
	// Hosts are the names the server answers to besides the loopback ones (Config.Hosts).
	Hosts []string
	// Ready are the readiness checks.
	Ready []httpx.Check
}

// Build returns the root handler.
func Build(rt Routes) http.Handler {
	mux := http.NewServeMux()
	// /healthz and /readyz answer only a direct local caller (the binary's own -healthcheck).
	httpx.Health(mux, slog.Default(), rt.Ready...)
	if rt.API != nil {
		api := http.NewServeMux()
		rt.API(api)
		// The UI's own same-origin writes pass; a page elsewhere cannot write the household's profile through the
		// visitor's browser.
		mux.Handle("/api/", httpx.CrossOrigin(api))
	}
	if rt.UI != nil {
		// Not "GET /": the mux refuses that pattern next to the method-less "/api/".
		mux.Handle("/", readOnly(rt.UI))
	}
	// SecurityHeaders sits outside Recover, so a panic's 500 keeps its headers.
	return httpx.Chain(mux,
		httpx.AccessLog(slog.Default(), httpx.AccessLogOptions{}),
		httpx.SecurityHeadersWith(httpx.SecurityOptions{HTMLOnly: true,
			NoIndex: func(p string) bool { return strings.HasPrefix(p, "/api/") }}),
		httpx.Recover(slog.Default()),
		knownHost(rt.Hosts),
	)
}

// knownHost refuses a request whose Host is neither a loopback name nor one of hosts. Without a sign-in the same-
// origin rule is all that keeps another site's script from the profile, and DNS rebinding gets around it: a page on
// a foreign name that then resolves to this machine is same-origin with it. Such a request still carries the foreign
// name in Host.
func knownHost(hosts []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			name := r.Host
			if h, _, err := net.SplitHostPort(name); err == nil {
				name = h
			}
			// "localhost." is localhost: a browser sends the fully qualified form as typed.
			name = strings.TrimSuffix(strings.ToLower(strings.Trim(name, "[]")), ".")
			ip := net.ParseIP(name)
			local := name == "localhost" || (ip != nil && ip.IsLoopback())
			if !local && !slices.ContainsFunc(hosts, func(h string) bool { return strings.EqualFold(h, name) }) {
				httpx.WriteError(w, http.StatusMisdirectedRequest, "unknown host; set BACKEND_HOSTS")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// readOnly answers anything but GET and HEAD with 405.
func readOnly(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		h.ServeHTTP(w, r)
	})
}
