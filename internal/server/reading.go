package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// The owner's OpenTodo Read (OpenSpec: reading): what someone cares about finds articles kept there, to send them or to
// talk about. Only the words of an interest go, never whose it is.

const (
	readSetting = "read"
	readToken   = "read"
	readMost    = 3 // interests looked for at once
)

func (s *Server) readingRoutes() {
	s.handle("GET /api/v1/read", signedIn, s.readGet)
	s.handle("PUT /api/v1/read", signedIn.demoDenied().humansOnly(), s.readLink)
	s.handle("DELETE /api/v1/read", signedIn.humansOnly(), s.readUnlink)
	s.handle("GET /api/v1/people/{id}/reading", signedIn, s.reading)
}

// article is something kept in Read.
type article struct {
	Title    string    `json:"title"`
	URL      string    `json:"url"`
	Source   string    `json:"source"`
	KeptAt   time.Time `json:"keptAt"`
	Interest string    `json:"interest"`
}

func (s *Server) readBase(ctx context.Context) (string, error) {
	raw, err := s.Store.Setting(ctx, readSetting)
	if errors.Is(err, store.ErrNotFound) {
		return "", nil
	}
	return string(raw), err
}

func (s *Server) readGet(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	base, err := s.readBase(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"linked": base != "" || s.Demo, "url": base})
	return nil
}

var errRead = &failure{http.StatusBadRequest, "read_link", "OpenTodo Read did not answer there with this token. Its address is such as https://read.example.com, and the token is made in its Settings › Connected apps."}

func (s *Server) readLink(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		URL   string `json:"url"`
		Token string `json:"token"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	base, err := s.linkAddress(in.URL)
	if err != nil {
		return err
	}
	base = strings.TrimRight(base, "/")
	in.Token = strings.TrimSpace(in.Token)
	if in.Token == "" {
		return errRead
	}
	if _, err := s.keptIn(r.Context(), base, in.Token, "opentodo"); err != nil {
		s.Log.Info("OpenTodo Read could not be linked", "error", shortError(err))
		return errRead
	}
	if err := errors.Join(s.Store.SetLinkSecret(readToken, in.Token), s.Store.SetSetting(r.Context(), readSetting, []byte(base))); err != nil {
		return err
	}
	return s.readGet(w, r, v)
}

func (s *Server) readUnlink(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := errors.Join(s.Store.DeleteSetting(r.Context(), readSetting), s.Store.SetLinkSecret(readToken, "")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// keptIn searches the memory of a Read.
func (s *Server) keptIn(ctx context.Context, base, token, words string) ([]article, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	a, err := s.Client.Send(ctx, http.MethodGet, base+"/api/v1/memory?"+url.Values{"q": {words}}.Encode(),
		http.Header{"Authorization": {"Bearer " + token}, "Accept": {"application/json"}}, nil, 8<<20)
	if err != nil {
		return nil, err
	}
	var out struct {
		Kept *[]article `json:"kept"`
	}
	if a.Status != http.StatusOK || json.Unmarshal(a.Body, &out) != nil || out.Kept == nil {
		return nil, errors.New("it is not an OpenTodo Read")
	}
	return *out.Kept, nil
}

// reading finds what was kept about what someone cares about.
func (s *Server) reading(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	p, err := s.Store.PersonByID(r.Context(), id)
	if err != nil {
		return err
	}
	found := []article{}
	if s.Demo {
		found = append(found, demoReading(p)...)
	}
	base, err := s.readBase(r.Context())
	if err != nil {
		return err
	}
	problem := ""
	if base != "" {
		token, err := s.Store.LinkSecret(readToken)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, interest := range p.Interests[:min(readMost, len(p.Interests))] {
			list, err := s.keptIn(r.Context(), base, token, interest)
			if err != nil {
				if r.Context().Err() != nil {
					return r.Context().Err()
				}
				problem = "OpenTodo Read could not be reached " + shortError(err) + "."
				break
			}
			for _, a := range list[:min(3, len(list))] {
				if u, err := url.Parse(a.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || seen[a.URL] {
					continue
				}
				seen[a.URL] = true
				a.Interest = interest
				found = append(found, a)
			}
		}
	}
	s.answer(w, http.StatusOK, map[string]any{"articles": found, "problem": problem})
	return nil
}
