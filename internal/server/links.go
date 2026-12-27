package server

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/ical"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// Calendars and address books elsewhere, which are only read, and the addresses told of changes (OpenSpec: calendars,
// address-book, webhooks).

const (
	readerEvery = 30 * time.Minute
	bookEvery   = 6 * time.Hour
	hookEvery   = 5 * time.Minute
	digestEvery = time.Minute
	linksMost   = 10 // calendars, books and hooks, of each
	hookMost    = 100
	// hookTries is how many times in a row an address may fail before it is asked only once a day.
	hookTries = 10
)

func (s *Server) linkRoutes() {
	mine := signedIn.demoDenied().humansOnly() // what this server reaches, and what it tells, a person decides
	s.handle("GET /api/v1/calendars", signedIn, s.calendars)
	s.handle("POST /api/v1/calendars", mine, s.addCalendar)
	s.handle("DELETE /api/v1/calendars/{id}", mine, s.removeCalendar)
	s.handle("GET /api/v1/books", signedIn, s.books)
	s.handle("POST /api/v1/books", mine, s.addBook)
	s.handle("DELETE /api/v1/books/{id}", mine, s.removeBook)
	s.handle("GET /api/v1/books/{id}/cards", mine, s.bookCards)
	s.handle("PUT /api/v1/books/{id}/cards", mine, s.chooseCards)
	s.handle("POST /api/v1/links/read", signedIn.demoDenied(), s.readLinks)
	s.handle("GET /api/v1/hooks", signedIn.humansOnly(), s.hooks)
	s.handle("POST /api/v1/hooks", mine, s.addHook)
	s.handle("DELETE /api/v1/hooks/{id}", mine, s.removeHook)
	s.handle("POST /api/v1/hooks/{id}/test", mine, s.testHook)
}

var (
	errAddress = &failure{http.StatusBadRequest, "address", "Write a whole address, https://…, on a network this server may reach."}
	errMost    = &failure{http.StatusConflict, "enough", "There are ten already. Remove one first."}
)

// linkAddress reads the address of something elsewhere.
func (s *Server) linkAddress(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if rest, ok := strings.CutPrefix(raw, "webcal://"); ok {
		raw = "https://" + rest
	}
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 2048 || u.Host == "" || u.User != nil || outbound.CheckURL(u) != nil || s.Client.Check(u) != nil {
		return "", errAddress
	}
	return u.String(), nil
}

func (s *Server) calendars(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.Store.Calendars(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"calendars": list})
	return nil
}

func (s *Server) addCalendar(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	at, err := s.linkAddress(in.URL)
	if err != nil {
		return err
	}
	if list, err := s.Store.Calendars(r.Context()); err != nil {
		return err
	} else if len(list) >= linksMost {
		return errMost
	}
	data, err := s.fetchCalendar(r.Context(), at)
	if err != nil {
		return &failure{http.StatusBadRequest, "calendar", "This calendar could not be read " + shortError(err) + "."}
	}
	if in.Name = strings.TrimSpace(in.Name); in.Name == "" {
		in.Name = shorten(ical.Name(data), 80)
	}
	if in.Name == "" {
		u, _ := url.Parse(at)
		in.Name = u.Hostname()
	}
	id, err := s.Store.AddCalendar(r.Context(), in.Name, at)
	if err != nil {
		return err
	}
	if err := s.keepCalendar(r.Context(), id, data); err != nil {
		return err
	}
	return s.calendars(w, r, v)
}

func (s *Server) removeCalendar(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.RemoveCalendar(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

var errNoCalendar = errors.New("it is not a calendar")

func (s *Server) fetchCalendar(ctx context.Context, at string) ([]byte, error) {
	a, err := s.Client.Get(ctx, outbound.Request{URL: at, Accept: "text/calendar, */*;q=0.5", Limit: 20 << 20})
	if err != nil {
		return nil, err
	}
	if a.Status != http.StatusOK {
		return nil, fmt.Errorf("it answered %d", a.Status)
	}
	if !bytes.Contains(a.Body, []byte("BEGIN:VCALENDAR")) {
		return nil, errNoCalendar
	}
	return a.Body, nil
}

func (s *Server) keepCalendar(ctx context.Context, id string, data []byte) error {
	c, err := s.Store.Choices(ctx)
	if err != nil {
		return err
	}
	today := s.today(ctx)
	from, to := day.Add(today, -14), day.Add(today, 60)
	events, err := ical.Read(data, from, to, c.Zone())
	problem := ""
	if err != nil {
		problem = "it is not a calendar"
	} else if err := s.Store.SaveEvents(ctx, id, from, to, events, s.Now()); err != nil {
		return err
	}
	return s.Store.CalendarChecked(ctx, id, problem, s.Now())
}

// readLinks reads every calendar and address book now.
func (s *Server) readLinks(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	if err := s.readAllLinks(r.Context(), true); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) readAllLinks(ctx context.Context, now bool) error {
	s.linkMu.Lock()
	defer s.linkMu.Unlock()
	calendars, err := s.Store.Calendars(ctx)
	if err != nil {
		return err
	}
	for _, c := range calendars {
		if !now && s.Now().Sub(c.Checked) < readerEvery {
			continue
		}
		at, err := s.Store.LinkSecret("calendar/" + c.ID)
		if err != nil {
			return err
		}
		data, err := s.fetchCalendar(ctx, at)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if err := s.Store.CalendarChecked(ctx, c.ID, shortError(err), s.Now()); err != nil {
				return err
			}
			continue
		}
		if err := s.keepCalendar(ctx, c.ID, data); err != nil {
			return err
		}
	}
	books, err := s.Store.Books(ctx)
	if err != nil {
		return err
	}
	for _, b := range books {
		if !now && s.Now().Sub(b.Checked) < bookEvery {
			continue
		}
		if err := s.readBook(ctx, b); err != nil {
			return err
		}
	}
	return nil
}

// every runs a job now and then until ctx ends, and at once when woken.
func (s *Server) every(ctx context.Context, job string, wait time.Duration, wake <-chan struct{}, work func(context.Context) error) {
	if s.Demo {
		return
	}
	tick := time.NewTicker(wait)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, job, work); err != nil && ctx.Err() == nil {
			s.Log.Error("in the background", "job", job, "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-wake:
		}
	}
}

// reader reads calendars and address books.
func (s *Server) reader(ctx context.Context) {
	s.every(ctx, jobReader, readerEvery, nil, func(ctx context.Context) error { return s.readAllLinks(ctx, false) })
}

func (s *Server) hooks(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.Store.Hooks(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"hooks": list})
	return nil
}

func (s *Server) addHook(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		URL string `json:"url"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	at, err := s.linkAddress(in.URL)
	if err != nil {
		return err
	}
	if list, err := s.Store.Hooks(r.Context()); err != nil {
		return err
	} else if len(list) >= linksMost {
		return errMost
	}
	id, key, err := s.Store.AddHook(r.Context(), at, s.Now())
	if err != nil {
		return err
	}
	// The key signs what is told; like a token it is shown once.
	s.answer(w, http.StatusCreated, map[string]any{"id": id, "key": key})
	return nil
}

func (s *Server) removeHook(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.RemoveHook(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) testHook(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	list, err := s.Store.Hooks(r.Context())
	if err != nil {
		return err
	}
	for _, h := range list {
		if h.ID != r.PathValue("id") {
			continue
		}
		problem, err := s.tellHook(r.Context(), h, nil)
		if err != nil {
			return err
		}
		s.answer(w, http.StatusOK, map[string]any{"ok": problem == "", "problem": problem})
		return nil
	}
	return errNotFound
}

// tellHook sends one address the changes, signed as OpenTodo's webhooks are; nil is a test. It says what went wrong there.
func (s *Server) tellHook(ctx context.Context, h store.Hook, lines []store.Line) (string, error) {
	key, err := s.Store.LinkSecret("hook/" + h.ID)
	if err != nil {
		return "", err
	}
	event := "changes"
	if lines == nil {
		event = "test"
	}
	// A line names what changed and the ids of whom, never what is written of them: whoever has the address asks the API.
	body, err := json.Marshal(map[string]any{"event": event, "at": s.Now().UTC(), "changes": nonNil(lines)})
	if err != nil {
		return "", err
	}
	stamp := strconv.FormatInt(s.Now().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(stamp + "."))
	mac.Write(body)
	sending, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	a, err := s.Client.Send(sending, http.MethodPost, h.URL, http.Header{"Content-Type": {"application/json"}, "X-People-Event": {event},
		"X-People-Timestamp": {stamp}, "X-People-Signature": {"sha256=" + hex.EncodeToString(mac.Sum(nil))}}, body, 64<<10)
	switch {
	case ctx.Err() != nil:
		return "", ctx.Err()
	case err != nil:
		return shortError(err), nil
	case a.Status < 200 || a.Status > 299:
		return fmt.Sprintf("it answered %d", a.Status), nil
	}
	return "", nil
}

// teller tells the webhooks of every change.
func (s *Server) teller(ctx context.Context) {
	s.every(ctx, jobHooks, hookEvery, s.hookWake, func(ctx context.Context) error {
		list, err := s.Store.Hooks(ctx)
		if err != nil {
			return err
		}
		for _, h := range list {
			if h.Failures >= hookTries && s.Now().Sub(h.Told) < 24*time.Hour {
				continue
			}
			lines, err := s.Store.ChangesSince(ctx, h.Last, hookMost)
			if err != nil {
				return err
			}
			if len(lines) == 0 {
				continue
			}
			last := lines[len(lines)-1].ID
			for i := range lines {
				lines[i].Label = "" // a name
			}
			problem, err := s.tellHook(ctx, h, lines)
			if err != nil {
				return err
			}
			if err := s.Store.HookTold(ctx, h.ID, last, problem, s.Now()); err != nil {
				return err
			}
		}
		return nil
	})
}
