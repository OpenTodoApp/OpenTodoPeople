package server

import (
	"net/http"
	"strconv"
)

// Duplicates, and the history of every change with its undo (OpenSpec: tidying).
func (s *Server) tidyRoutes() {
	s.handle("GET /api/v1/tidy", signedIn, s.tidy)
	s.handle("POST /api/v1/tidy/apart", signedIn, s.apart)
	s.handle("POST /api/v1/people/{id}/merge", signedIn, s.merge)
	s.handle("GET /api/v1/history", signedIn, s.history)
	s.handle("POST /api/v1/history/{id}/undo", signedIn, s.undo)
}

func (s *Server) tidy(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	pairs, err := s.Store.Pairs(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"pairs": nonNil(pairs)})
	return nil
}

func (s *Server) apart(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		A int64 `json:"a"`
		B int64 `json:"b"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.Apart(r.Context(), in.A, in.B); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) merge(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct {
		// From is the other, who is then gone: what they had is of the one in the address.
		From int64 `json:"from"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	change, err := s.Store.Merge(r.Context(), id, in.From, s.Now())
	if err != nil {
		return err
	}
	return s.changed(w, http.StatusOK, change, nil)
}

func (s *Server) history(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	person, err := about(r)
	if err != nil {
		return err
	}
	var before int64
	if raw := r.URL.Query().Get("before"); raw != "" {
		if before, err = strconv.ParseInt(raw, 10, 64); err != nil {
			return errNotFound
		}
	}
	most, err := number(r, "limit", 50, 1, 200)
	if err != nil {
		return err
	}
	lines, err := s.Store.History(r.Context(), person, before, most)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"history": nonNil(lines)})
	return nil
}

func (s *Server) undo(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	change, err := s.Store.Undo(r.Context(), id, s.Now())
	if err != nil {
		return err
	}
	return s.changed(w, http.StatusOK, change, nil)
}
