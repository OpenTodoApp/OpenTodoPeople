package server

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// demoClock is moved by the test while a sandbox's workers read it.
type demoClock struct{ at atomic.Pointer[time.Time] }

func (c *demoClock) now() time.Time { return *c.at.Load() }

func (c *demoClock) advance(d time.Duration) {
	at := c.now().Add(d)
	c.at.Store(&at)
}

func demoServer(t *testing.T) (*Server, *demoClock) {
	t.Helper()
	s := newServer(t, "http://localhost:8080", true)
	now := time.Now()
	clock := &demoClock{}
	clock.at.Store(&now)
	s.Now = clock.now
	return s, clock
}

func sandboxFolders(t *testing.T, s *Server) int {
	t.Helper()
	list, err := os.ReadDir(filepath.Join(s.Store.Dir(), demoFolder))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return len(list)
}

// A visitor sees nothing of another's, nor leaves anything in the demo (OpenSpec: accounts, "The demo gives each
// visitor a sandbox").
func TestDemoVisitorsAreApart(t *testing.T) {
	s, clock := demoServer(t)
	a, b := &browser{t: t, s: s}, &browser{t: t, s: s}
	a.must(200, "POST", "/api/v1/demo", nil)
	b.must(200, "POST", "/api/v1/demo", nil)
	people := a.must(200, "GET", "/api/v1/people", nil)["people"].([]any)
	if len(people) < 10 {
		t.Fatalf("the demo's people: %v", people)
	}
	id := a.add("/api/v1/people", map[string]any{"name": "Mine Alone"})
	a.must(200, "GET", "/api/v1/people/"+id, nil)
	if l := b.must(200, "GET", "/api/v1/people?q=alone", nil)["people"].([]any); len(l) != 0 {
		t.Fatalf("another visitor's person: %v", l)
	}
	if l, err := s.Store.People(t.Context()); err != nil || len(l) != 0 {
		t.Fatalf("left in the demo: %v %v", l, err)
	}
	if n := sandboxFolders(t, s); n != 2 {
		t.Fatalf("%d sandboxes", n)
	}

	// There is something to see: who to say hello to, dates, promises, a pair to tidy, and nothing to undo.
	today := a.must(200, "GET", "/api/v1/today", nil)
	for _, part := range []string{"hellos", "dates", "promises", "appointments"} {
		if count(today[part]) == 0 {
			t.Errorf("no %s in the demo's day: %v", part, today)
		}
	}
	if pairs := a.must(200, "GET", "/api/v1/tidy", nil)["pairs"]; count(pairs) == 0 {
		t.Error("nothing to tidy in the demo")
	}
	if h := a.must(200, "GET", "/api/v1/history", nil)["history"]; count(h) != 1 {
		t.Errorf("history %v", h)
	}

	// After a day it is gone, also from the disk.
	clock.advance(demoLasts)
	a.must(401, "GET", "/api/v1/people", nil)
	s.expireSandboxes()
	if n := sandboxFolders(t, s); n != 0 {
		t.Fatalf("%d sandboxes after a day", n)
	}
}

func TestDemoIsBounded(t *testing.T) {
	s, clock := demoServer(t)
	first := &browser{t: t, s: s}
	first.must(200, "POST", "/api/v1/demo", nil)
	for len(s.boxes.all) < demoMost { // the rest stand in: only how long they went unused counts
		s.boxes.all[fmt.Sprint(len(s.boxes.all))] = &sandbox{used: clock.now(), until: clock.now().Add(demoLasts)}
	}
	(&browser{t: t, s: s}).must(503, "POST", "/api/v1/demo", nil)
	clock.advance(demoIdle)
	for k, b := range s.boxes.all {
		if b.Server == nil {
			b.used = clock.now()
			s.boxes.all[k] = b
		}
	}
	(&browser{t: t, s: s}).must(200, "POST", "/api/v1/demo", nil)
	first.must(401, "GET", "/api/v1/people", nil)
	if n := sandboxFolders(t, s); n != 1 || len(s.boxes.all) != demoMost {
		t.Fatalf("%d folders, %d sandboxes", n, len(s.boxes.all))
	}
	for k, b := range s.boxes.all {
		if b.Server == nil {
			delete(s.boxes.all, k)
		}
	}
}

// What a stopped server left of its visitors goes when it starts again; the demo has nobody of its own.
func TestDemoStartsClean(t *testing.T) {
	s, _ := demoServer(t)
	left := filepath.Join(s.Store.Dir(), demoFolder, "left")
	if err := os.MkdirAll(left, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareDemo(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := sandboxFolders(t, s); n != 0 {
		t.Fatalf("%d left", n)
	}
}

// Search engines leave the demo out, a visitor's sandbox too, and never a server of one's own (OpenSpec: server, "The
// server says what it is").
func TestDemoIsNotIndexed(t *testing.T) {
	demo, _ := demoServer(t)
	made := do(demo, "POST", "/api/v1/demo", "http://localhost:8080")
	if made.Code >= 300 || len(made.Result().Cookies()) == 0 {
		t.Fatalf("sandbox: %d %s", made.Code, made.Body)
	}
	for _, path := range []string{"/", "/people", "/api/v1/status", "/nothing"} {
		if got := do(demo, "GET", path, "").Header().Get("X-Robots-Tag"); got != "noindex, nofollow" {
			t.Errorf("%s: %q", path, got)
		}
		r := httptest.NewRequest("GET", path, nil)
		r.AddCookie(made.Result().Cookies()[0])
		w := httptest.NewRecorder()
		demo.ServeHTTP(w, r)
		if got := w.Header().Get("X-Robots-Tag"); got != "noindex, nofollow" {
			t.Errorf("%s in a sandbox: %q", path, got)
		}
	}
	if got := do(newServer(t, "http://localhost:8080", false), "GET", "/", "").Header().Get("X-Robots-Tag"); got != "" {
		t.Errorf("without the demo: %q", got)
	}
}

// The demo speaks Italian to whoever reads it.
func TestDemoInItalian(t *testing.T) {
	s, clock := demoServer(t)
	b, err := s.newSandbox(t.Context(), "it")
	if err != nil {
		t.Fatal(err)
	}
	list, err := b.Store.Circles(t.Context())
	if err != nil || len(list) != 5 || list[0].Name != "Famiglia" {
		t.Fatalf("circles %v %v at %s", list, err, clock.now())
	}
}
