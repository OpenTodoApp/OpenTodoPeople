// Package server answers the browsers, the CLI, MCP clients, contacts apps and the API.
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/backup"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/observe"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/oidc"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// Config is what a Server needs.
type Config struct {
	// PublicURL is the address people open; nil takes the address each request came to.
	PublicURL *url.URL
	// Demo says that this is the public demo: a banner, and what could be abused is off.
	Demo    bool
	Version string
	// SetupCode lets the owner make their account; it is in the log.
	SetupCode string
	Store     *store.Store
	Client    *outbound.Client
	// Backups makes and lists the archives of the data folder; nil keeps none (the demo, or OTPE_BACKUPS=0).
	Backups *backup.Backups
	// ModelHTTP reaches the AI provider the owner configured (outbound.ForModel).
	ModelHTTP *http.Client
	App       fs.FS
	Log       *slog.Logger
	// Observe counts and times the server's work; one is made when it is nil.
	Observe *observe.Observer
	// SSO is the owner's OpenID Connect provider; nil without one. It needs PublicURL, where the provider sends people back.
	SSO *oidc.Provider
	// MetricsToken, when set, reads /metrics and nothing else.
	MetricsToken string
	// Now is the clock; nothing else here asks for the time.
	Now func() time.Time
}

// Server is the http.Handler of the app.
type Server struct {
	Config
	mux    *http.ServeMux
	routes []route
	limit  limiter
	// aiLimit counts uses of the AI, which are paid for.
	aiLimit limiter
	// feedLimit counts who asks for the calendar of dates (feed.go).
	feedLimit limiter
	// answersIn is within how long a request that prefers so is answered, and minute the minute the wait for the model is
	// counted in; tests shorten both.
	answersIn, minute time.Duration
	// patient are the requests answered apart from their connection (patient.go).
	patient patientWorks
	// otdWake starts a pass of the OpenTodo linker now; linkMu keeps two passes over anything linked from running together.
	otdWake chan struct{}
	linkMu  sync.Mutex
	// hookWake tells the addresses that want to know that something changed.
	hookWake chan struct{}
	// backupMu keeps the daily backup and one asked for from running together.
	backupMu sync.Mutex
	// once are the notes saved last, by the name the app gave them (today.go).
	once onceSaved
	// boxes are the sandboxes of the demo's visitors (demo.go).
	boxes sandboxes
	// openAPIAnonymous and openAPISigned are the API description as served, built at the first request.
	openAPIAnonymous, openAPISigned openAPIServed
}

type route struct {
	pattern string
	policy  policy
	handler handler
}

// policy says who may call a route. The zero value is not a policy, so that one cannot be forgotten.
// Every route is signed in unless public names why it is not (OpenTodo's rule, internal/httpapi/policy.go there).
type policy struct {
	kind, reason string
	// notInDemo closes the route on the public demo; humans closes it to tokens.
	notInDemo, humans bool
	// secret is a token of its own that also opens the route, and only that.
	secret string
}

var signedIn = policy{kind: "signed in"}

// contactsApp opens a route to a phone's contacts app, with an app password and nothing else: neither the app's cookie
// nor a token.
var contactsApp = policy{kind: "app password"}

// demoDenied closes a route on the public demo, where it could be abused.
func (p policy) demoDenied() policy { p.notInDemo = true; return p }

// humansOnly closes a route to tokens: the account, keys and tokens are changed in the app, by a person.
func (p policy) humansOnly() policy { p.humans = true; return p }

// orSecret also opens a route to whoever sends this bearer token; an empty one opens it to no one else.
func (p policy) orSecret(token string) policy { p.secret = token; return p }

// public opens a route to anyone. The reason is for the reader.
func public(reason string) policy { return policy{kind: "public", reason: reason} }

// visitor is who asks; nil on a public route without a sign-in.
type visitor struct {
	session []byte
	// token says that a token signed the request in: a script, the CLI or an agent, not the app.
	token bool
	// name is that token's, or the app password's; readOnly that it changes nothing.
	name     string
	readOnly bool
}

type handler func(w http.ResponseWriter, r *http.Request, v *visitor) error

const (
	maxBody    = 256 << 10
	maxImport  = 40 << 20 // a file of contacts, with their photos
	maxPhoto   = 12 << 20
	maxArchive = 300 << 20 // an export of People with its photos
)

// New makes the server.
func New(c Config) *Server {
	if c.Observe == nil {
		c.Observe = observe.New(c.Now, nil)
	}
	s := &Server{Config: c, mux: http.NewServeMux(), answersIn: answersIn, minute: time.Minute, limit: limiter{every: time.Minute, most: 10},
		aiLimit: limiter{every: time.Minute, most: 20}, feedLimit: limiter{every: time.Minute, most: 60}, otdWake: make(chan struct{}, 1), hookWake: make(chan struct{}, 1)}
	s.handle("GET /healthz", public("the container's health check"), s.health)
	s.observeRoutes()
	s.handle("GET /api/v1/status", public("the app asks what this server is and who is signed in before anything else"), s.status)
	s.handle("GET /api/v1/openapi.json", public("the API's description: it describes routes, not anyone's data"), s.openAPI)
	s.handle("/api/", signedIn, func(http.ResponseWriter, *http.Request, *visitor) error { return errNotFound })
	s.handle("/", public("the app's files hold no data"), s.app)
	s.accountRoutes()
	s.oidcRoutes()
	s.profileRoutes()
	s.peopleRoutes()
	s.momentRoutes()
	s.todayRoutes()
	s.settingsRoutes()
	s.tidyRoutes()
	s.fileRoutes()
	s.feedRoutes()
	s.davRoutes()
	s.linkRoutes()
	s.matterRoutes()
	s.opentodoRoutes()
	s.readingRoutes()
	s.aiRoutes()
	s.pushRoutes()
	s.appearanceRoutes()
	s.backupRoutes()
	s.mcpRoutes()
	return s
}

func (s *Server) handle(pattern string, p policy, h handler) {
	if p.kind == "" || (p.kind == "public" && p.reason == "") {
		panic("route without a policy: " + pattern)
	}
	s.routes = append(s.routes, route{pattern, p, h})
	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		if p.secret != "" && sentToken(r, p.secret) {
			if err := h(w, r, nil); err != nil {
				s.fail(w, r, err)
			}
			return
		}
		who := s.visitor
		if p.kind == contactsApp.kind {
			who = s.appVisitor
		}
		v, err := who(r)
		if err == nil {
			err = s.run(p, h, w, r, v)
		}
		if err != nil {
			s.fail(w, r, err)
		}
	})
}

// run checks who may call a route, and calls it. MCP tools come through here too (mcp.go).
func (s *Server) run(p policy, h handler, w http.ResponseWriter, r *http.Request, v *visitor) error {
	switch {
	case p.notInDemo && s.Demo:
		return errDemo
	case v == nil && p.kind != "public":
		return errSignedOut
	case p.humans && v != nil && v.token:
		return errHumans
	case v != nil && v.readOnly && !reads(r):
		return errReadOnly
	}
	if v != nil {
		// Who asks goes with the request: the store hides what is private from everyone but the app, and writes in the
		// history who changed what.
		r = r.WithContext(store.As(r.Context(), store.Actor{Name: v.name, Outside: v.session == nil}))
	}
	return h(w, r, v)
}

// reads says whether a request changes nothing. Of an MCP request the tool says it (mcp.go).
func reads(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, "PROPFIND", "REPORT":
		return true
	}
	switch r.Pattern {
	case "POST /mcp", "POST /api/v1/ask", "POST /api/v1/capture", "POST /api/v1/people/{id}/brief", "POST /api/v1/people/{id}/draft":
		return true
	}
	return false
}

// policyCSP lets the app load only what is its own.
const policyCSP = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data: blob:; " +
	"connect-src 'self'; manifest-src 'self'; worker-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// ServeHTTP puts what every answer has in common around the routes.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.Demo { // made-up people are nothing to find in a search engine
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	}
	if s.visitorServes(w, r) {
		return
	}
	w, r, done := s.watch(w, r)
	defer done()
	h := w.Header()
	h.Set("Content-Security-Policy", policyCSP)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	if s.secure(r) { // browsers ignore both over http
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Strict-Transport-Security", "max-age=31536000")
	}
	if strings.HasPrefix(r.URL.Path, "/api/") || forContacts(r) {
		h.Set("Cache-Control", "no-store")
	}
	defer func() {
		if p := recover(); p != nil {
			if p == http.ErrAbortHandler {
				panic(p)
			}
			s.fail(w, r, errors.New("panic")) // the value may hold data
		}
	}()
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		// A browser sends the cookie by itself, so a change must come from this app's page. A token is sent only by
		// the program that holds it, and a request with one ignores the cookie (visitor), so it needs no Origin.
		// Nor does what contacts apps call, which never looks at the cookie (contactsApp).
		_, bearer := bearerToken(r)
		if !bearer && r.URL.Path == "/mcp" {
			// Only a token signs in there. Clients ask once without one, to learn how to: a 401 says so, and the cookie
			// is not looked at.
			s.fail(w, r, errNoToken)
			return
		}
		if !bearer && !forContacts(r) && !s.ownOrigin(r) {
			s.fail(w, r, errOrigin)
			return
		}
		limit := int64(maxBody)
		switch {
		case r.URL.Path == "/api/v1/me/picture":
			limit = maxPicture
		case strings.HasPrefix(r.URL.Path, "/api/v1/people/") && strings.HasSuffix(r.URL.Path, "/photo"),
			strings.HasPrefix(r.URL.Path, "/api/v1/moments/") && strings.HasSuffix(r.URL.Path, "/photos"):
			limit = maxPhoto
		case r.URL.Path == "/api/v1/import":
			limit = maxImport
			if !s.Demo { // an archive with every photo, over a slow line
				limit = maxArchive
			}
		case forContacts(r):
			limit = maxPhoto
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
	}
	s.mux.ServeHTTP(w, r)
}

func origin(u *url.URL) string { return u.Scheme + "://" + u.Host }

// ownOrigin says whether a request comes from this app's own page: one at the public address or, when none is set, one
// at the very host the request was sent to, so that a home server works at its IP address, its name and its domain.
func (s *Server) ownOrigin(r *http.Request) bool {
	from := r.Header.Get("Origin")
	if s.PublicURL != nil {
		return from == origin(s.PublicURL)
	}
	return r.Host != "" && (strings.EqualFold(from, "http://"+r.Host) || strings.EqualFold(from, "https://"+r.Host))
}

// secure says whether people reach the app over https: as the public address says or, when none is set, as the proxy on
// a private network in front of the server does.
func (s *Server) secure(r *http.Request) bool {
	if s.PublicURL != nil {
		return s.PublicURL.Scheme == "https"
	}
	return fromPrivate(r) && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// address is where links from elsewhere point, without a "/" at the end: the public address or, when none is set, the
// one the owner last signed in at.
func (s *Server) address(ctx context.Context) string {
	if s.PublicURL != nil {
		return origin(s.PublicURL)
	}
	if at, err := s.Store.Setting(ctx, "address"); err == nil {
		return string(at)
	}
	return "http://localhost:8080"
}

// failure is an error for a person: a short code for the app and a plain sentence.
type failure struct {
	status        int
	Code, Message string
}

func (f *failure) Error() string { return f.Code }

var (
	errSignedOut = &failure{http.StatusUnauthorized, "signed_out", "Sign in first."}
	errDemo      = &failure{http.StatusForbidden, "demo", "This is switched off on the public demo."}
	errUnclear   = &failure{http.StatusBadRequest, "unclear", "The request could not be read."}
	errSlowDown  = &failure{http.StatusTooManyRequests, "slow_down", "Too many attempts. Wait a minute."}
	errNotFound  = &failure{http.StatusNotFound, "not_found", "There is no such thing here."}
	errOrigin    = &failure{http.StatusForbidden, "wrong_address", "Open the app at its own address, or set OTPE_PUBLIC_URL to this one."}
	errTooLarge  = &failure{http.StatusRequestEntityTooLarge, "too_large", "That is too much at once."}
	errInternal  = &failure{http.StatusInternalServerError, "internal", "Something went wrong. Try again."}
	errReadOnly  = &failure{http.StatusForbidden, "read_only", "This token only reads. Make another in Settings to change things."}
	errMoved     = &failure{http.StatusConflict, "moved", "Something was changed after that, so it cannot be undone without losing it."}
	errUndone    = &failure{http.StatusConflict, "undone", "This was undone already."}
	errDown      = &failure{http.StatusServiceUnavailable, "unavailable", "The server cannot read its data right now."}
)

// known is an error as a person can be told it; nil when it is not one of those.
func known(err error) *failure {
	var f *failure
	var large *http.MaxBytesError
	var bad store.Invalid
	switch {
	case errors.As(err, &f):
		return f
	case errors.As(err, &bad):
		return &failure{http.StatusBadRequest, "invalid", sentence(bad.Error())}
	case errors.Is(err, store.ErrNotFound):
		return errNotFound
	case errors.Is(err, store.ErrMoved):
		return errMoved
	case errors.Is(err, store.ErrUndone):
		return errUndone
	case errors.As(err, &large):
		return errTooLarge
	}
	return nil
}

// fail answers with a known failure, or logs any other error and says only that something went wrong.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	f := known(err)
	if f == nil {
		if errors.Is(err, context.Canceled) {
			return // nobody is listening
		}
		f = errInternal
		s.Log.Error("request failed", "method", r.Method, "route", r.Pattern, "error", err)
	}
	if f == errAppPassword {
		w.Header().Set("WWW-Authenticate", `Basic realm="OpenTodo People", charset="UTF-8"`)
	}
	s.answer(w, f.status, map[string]any{"error": map[string]string{"code": f.Code, "message": f.Message}})
}

// sentence makes a sentence of what the store says.
func sentence(s string) string {
	return strings.TrimSuffix(sentenceStart(s), ".") + "."
}

func (s *Server) answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		s.Log.Debug("answer not sent", "error", err)
	}
}

// read decodes the request's body into what, refusing fields it does not know.
func read(r *http.Request, what any) error { return decode(r.Body, what) }

func readAll(raw []byte, what any) error { return decode(bytes.NewReader(raw), what) }

func decode(from io.Reader, what any) error {
	d := json.NewDecoder(from)
	d.DisallowUnknownFields()
	err := d.Decode(what)
	var large *http.MaxBytesError
	if err != nil && !errors.As(err, &large) {
		return errUnclear
	}
	return err
}

// pathID is the number in a route's {id}.
func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, errNotFound
	}
	return id, nil
}

// number reads a number of a request's address, within limits; without one it is what is said.
func number(r *http.Request, name string, without, least, most int) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return without, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < least || n > most {
		return 0, &failure{http.StatusBadRequest, "number", fmt.Sprintf("%s is a number from %d to %d.", sentenceStart(name), least, most)}
	}
	return n, nil
}

func sentenceStart(s string) string { r := []rune(s); r[0] = unicode.ToUpper(r[0]); return string(r) }

// today is the day it is for the owner.
func (s *Server) today(ctx context.Context) string {
	c, err := s.Store.Choices(ctx)
	if err != nil {
		if ctx.Err() == nil {
			s.Log.Error("reading the time zone", "error", err)
		}
		return day.Of(s.Now())
	}
	return day.Of(s.Now().In(c.Zone()))
}

// changed answers a change that was made, whose number undoes it, and tells what follows changes.
func (s *Server) changed(w http.ResponseWriter, status int, change int64, more map[string]any) error {
	if more == nil {
		more = map[string]any{}
	}
	more["change"] = change
	s.wakeLinks()
	s.answer(w, status, more)
	return nil
}

// wakeLinks says to those told of changes that there is one.
func (s *Server) wakeLinks() {
	for _, c := range []chan struct{}{s.otdWake, s.hookWake} {
		select {
		case c <- struct{}{}:
		default: // it will look anyway
		}
	}
}

func (s *Server) health(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.Ping(r.Context()); err != nil {
		s.Log.Error("health", "error", err)
		return errDown
	}
	s.answer(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

// app serves the built files. Those in assets/ carry their content in their name and can be kept for ever.
func (s *Server) app(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return errNotFound
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	// The app's own addresses are its page: /share is where the phone's share menu sends a text (the manifest's share
	// target), /theme where a theme link opens.
	switch top, _, _ := strings.Cut(name, "/"); top {
	case "", "people", "circles", "orbit", "places", "promises", "search", "diary", "tidy", "close", "add", "share", "settings", "theme":
		name = "index.html"
	}
	info, err := fs.Stat(s.App, name)
	if err != nil || info.IsDir() || strings.HasPrefix(path.Base(name), ".") {
		return errNotFound
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	if name == "index.html" { // ServeFileFS would redirect index.html to the folder
		page, err := fs.ReadFile(s.App, name)
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, err = w.Write(page) // #nosec G705 -- the page built into the binary, never what was asked
		return err
	}
	http.ServeFileFS(w, r, s.App, name) // #nosec G703 -- a cleaned name inside the files built into the binary
	return nil
}
