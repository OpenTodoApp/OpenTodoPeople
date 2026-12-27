package server

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// The public demo (OpenSpec: accounts, "The demo gives each visitor a sandbox"). This is made for one person, so a visitor
// does not get an account beside the others': they get a whole OpenTodo People of their own, a Server on a database with
// made-up people, for a day. Nobody signs in to the demo's own server.
const (
	// demoLasts is how long a visitor's sandbox lives, demoMost how many there are at once, and demoIdle how long one
	// must go unused before it can make room for a new visitor.
	demoLasts = 24 * time.Hour
	demoMost  = 40
	demoIdle  = 20 * time.Minute
	// demoFolder holds the copies, in the data folder; it is emptied when the server starts.
	demoFolder = "demo"
)

var errDemoFull = &failure{http.StatusServiceUnavailable, "demo_full", "Many people are trying the demo right now. Try again in a few minutes."}

// sandbox is one visitor's server.
type sandbox struct {
	*Server
	dir   string
	until time.Time
	used  time.Time // guarded by sandboxes.mu
	// open is held for reading by each request, and for writing to close it.
	open   sync.RWMutex
	closed bool
}

// sandboxes are the visitors' servers, by the secret of the visitor's cookie.
type sandboxes struct {
	mu  sync.Mutex
	all map[string]*sandbox
	// making lets one be made at a time: each copies the database.
	making sync.Mutex
}

// PrepareDemo makes what visitors get a copy of: an account nobody can sign in to. It must be called before the demo serves.
func (s *Server) PrepareDemo(ctx context.Context) error {
	if err := os.RemoveAll(filepath.Join(s.Store.Dir(), demoFolder)); err != nil {
		return err
	}
	if _, err := s.Store.SetOwner(ctx, "visitor@demo.invalid", "Visitor", "", s.Now()); err != nil && !errors.Is(err, store.ErrTaken) {
		return err
	}
	return nil
}

// demo gives a visitor of the public demo a sandbox and signs them in to it.
func (s *Server) demo(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if !s.Demo {
		return errNotFound
	}
	if err := s.slow(r); err != nil {
		return err
	}
	language := "en"
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "it") || r.URL.Query().Get("lang") == "it" {
		language = "it"
	}
	b, err := s.newSandbox(r.Context(), language)
	if err != nil {
		return err
	}
	owner, err := b.Store.Owner(r.Context())
	if err != nil {
		return errors.Join(err, b.close())
	}
	secret, err := b.Store.StartSession(r.Context(), device(r), s.Now())
	if err != nil {
		return errors.Join(err, b.close())
	}
	s.boxes.mu.Lock()
	if s.boxes.all == nil {
		s.boxes.all = map[string]*sandbox{}
	}
	s.boxes.all[secret] = b
	s.boxes.mu.Unlock()
	s.setCookie(w, r, secret, demoLasts)
	me, err := b.personOf(r.Context(), owner)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"me": me})
	return nil
}

func (s *Server) newSandbox(ctx context.Context, language string) (*sandbox, error) {
	s.boxes.making.Lock()
	defer s.boxes.making.Unlock()
	if !s.roomForSandbox() {
		return nil, errDemoFull
	}
	dir := filepath.Join(s.Store.Dir(), demoFolder, store.NewID())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := s.Store.Snapshot(ctx, filepath.Join(dir, store.File)); err != nil {
		return nil, errors.Join(err, os.RemoveAll(dir))
	}
	st, err := store.Open(ctx, dir)
	if err != nil {
		return nil, errors.Join(err, os.RemoveAll(dir))
	}
	if err := samplePeople(ctx, st, language, s.Now()); err != nil {
		return nil, errors.Join(err, st.Close(), os.RemoveAll(dir))
	}
	c := s.Config
	c.Store = st
	now := s.Now()
	b := &sandbox{Server: New(c), dir: dir, until: now.Add(demoLasts), used: now}
	return b, nil
}

// roomForSandbox says whether one more fits, closing the one unused for longest when they are too many.
func (s *Server) roomForSandbox() bool {
	s.boxes.mu.Lock()
	var oldest string
	for secret, b := range s.boxes.all {
		if oldest == "" || b.used.Before(s.boxes.all[oldest].used) {
			oldest = secret
		}
	}
	if len(s.boxes.all) < demoMost {
		s.boxes.mu.Unlock()
		return true
	}
	b := s.boxes.all[oldest]
	if s.Now().Sub(b.used) < demoIdle {
		s.boxes.mu.Unlock()
		return false
	}
	delete(s.boxes.all, oldest)
	s.boxes.mu.Unlock()
	s.closeSandbox(b)
	return true
}

// visitorServes answers a request of a demo visitor from their own sandbox, and says whether it did. Asking for a new
// sandbox is always the demo's own to answer.
func (s *Server) visitorServes(w http.ResponseWriter, r *http.Request) bool {
	if !s.Demo || r.URL.Path == "/api/v1/demo" {
		return false
	}
	c, err := r.Cookie(s.cookieName(r))
	if err != nil {
		return false
	}
	now := s.Now()
	s.boxes.mu.Lock()
	b := s.boxes.all[c.Value]
	if b != nil && now.Before(b.until) {
		b.used = now
	} else {
		b = nil
	}
	s.boxes.mu.Unlock()
	if b == nil {
		return false
	}
	b.open.RLock()
	defer b.open.RUnlock()
	if b.closed {
		return false
	}
	b.ServeHTTP(w, r)
	return true
}

// expireSandboxes closes those whose day is over.
func (s *Server) expireSandboxes() {
	now := s.Now()
	s.closeWhere(func(b *sandbox) bool { return !now.Before(b.until) })
}

func (s *Server) closeSandboxes() { s.closeWhere(func(*sandbox) bool { return true }) }

func (s *Server) closeWhere(over func(*sandbox) bool) {
	var gone []*sandbox
	s.boxes.mu.Lock()
	for secret, b := range s.boxes.all {
		if over(b) {
			gone = append(gone, b)
			delete(s.boxes.all, secret)
		}
	}
	s.boxes.mu.Unlock()
	for _, b := range gone {
		s.closeSandbox(b)
	}
}

func (s *Server) closeSandbox(b *sandbox) {
	if err := b.close(); err != nil {
		s.Log.Error("closing a demo sandbox", "error", err)
	}
}

// close ends a sandbox once its requests are answered, and removes what was in it.
func (b *sandbox) close() error {
	b.open.Lock()
	defer b.open.Unlock()
	b.closed = true
	return errors.Join(b.Store.Close(), os.RemoveAll(b.dir))
}
