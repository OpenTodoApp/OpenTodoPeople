package server

import (
	"context"
	"crypto/subtle"
	"net/http"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/ical"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// Everyone's dates as a calendar at a secret address, for the calendar the owner uses (OpenSpec: dates). What is private
// is never in it.
func (s *Server) feedRoutes() {
	s.handle("GET /api/v1/feed", signedIn.humansOnly(), s.feed)
	s.handle("POST /api/v1/feed", signedIn.demoDenied().humansOnly(), s.makeFeed)
	s.handle("DELETE /api/v1/feed", signedIn.humansOnly(), s.stopFeed)
	s.handle("GET /feeds/{secret}/dates.ics", public("a calendar app cannot sign in: the address holds a secret, and it has dates and names, never what is private"), s.datesFeed)
}

const feedSecret = "feed/dates"

func (s *Server) feedURL(ctx context.Context) (string, error) {
	secret, err := s.Store.LinkSecret(feedSecret)
	if err != nil || secret == "" {
		return "", err
	}
	return s.address(ctx) + "/feeds/" + secret + "/dates.ics", nil
}

func (s *Server) feed(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	at, err := s.feedURL(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"url": at})
	return nil
}

// makeFeed makes the address, or another one that ends the old.
func (s *Server) makeFeed(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.Store.SetLinkSecret(feedSecret, store.Secret()); err != nil {
		return err
	}
	return s.feed(w, r, v)
}

func (s *Server) stopFeed(w http.ResponseWriter, _ *http.Request, _ *visitor) error {
	if err := s.Store.SetLinkSecret(feedSecret, ""); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) datesFeed(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if !s.feedLimit.allow(clientAddress(r), s.Now()) {
		return errSlowDown
	}
	secret, err := s.Store.LinkSecret(feedSecret)
	if err != nil {
		return err
	}
	if secret == "" || subtle.ConstantTimeCompare([]byte(secret), []byte(r.PathValue("secret"))) != 1 {
		return errNotFound
	}
	ctx := store.As(r.Context(), store.Actor{Name: "feed", Outside: true})
	c, err := s.Store.Choices(ctx)
	if err != nil {
		return err
	}
	list, err := s.Store.ComingDates(ctx, s.today(ctx), 366)
	if err != nil {
		return err
	}
	at := s.address(ctx)
	var all []ical.Yearly
	for _, d := range list {
		before := c.Before
		if d.Before != nil {
			before = *d.Before
		}
		all = append(all, ical.Yearly{UID: "date-" + itoa(d.ID) + "@opentodo-people", Title: dateTitle(c.Language, d), On: d.Date, Before: before, URL: at + "/people/" + itoa(d.Person)})
	}
	h := w.Header()
	h.Set("Content-Type", "text/calendar; charset=utf-8")
	h.Set("Cache-Control", "private, max-age=3600")
	_, err = w.Write(ical.Write("OpenTodo People", all, s.Now())) // #nosec G705 -- a calendar, with nosniff
	return err
}
