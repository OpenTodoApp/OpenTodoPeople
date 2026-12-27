package server

import (
	"net/http"
	"strconv"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// What happened with people, and the notes about them (OpenSpec: moments, notes).
func (s *Server) momentRoutes() {
	s.handle("GET /api/v1/moments", signedIn, s.moments)
	s.handle("POST /api/v1/moments", signedIn, s.addMoment)
	s.handle("GET /api/v1/moments/{id}", signedIn, s.moment)
	s.handle("PATCH /api/v1/moments/{id}", signedIn, editing(s, s.Store.EditMoment))
	s.handle("DELETE /api/v1/moments/{id}", signedIn, removing(s, s.Store.RemoveMoment))
	s.handle("GET /api/v1/notes", signedIn, s.notes)
	s.handle("POST /api/v1/people/{id}/notes", signedIn, s.addNote)
	s.handle("PATCH /api/v1/notes/{id}", signedIn, editing(s, s.Store.EditNote))
	s.handle("DELETE /api/v1/notes/{id}", signedIn, removing(s, s.Store.RemoveNote))
}

// about is the person a list is asked about; 0 for everyone.
func about(r *http.Request) (int64, error) {
	raw := r.URL.Query().Get("person")
	if raw == "" {
		return 0, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, errNotFound
	}
	return id, nil
}

func (s *Server) moments(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	q := r.URL.Query()
	f := store.MomentFilter{From: q.Get("from"), To: q.Get("to"), Before: q.Get("before")}
	var err error
	if f.Person, err = about(r); err != nil {
		return err
	}
	if f.Most, err = number(r, "limit", 50, 1, 200); err != nil {
		return err
	}
	list, next, err := s.Store.Moments(r.Context(), f)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"moments": nonNil(list), "next": next})
	return nil
}

func (s *Server) addMoment(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var e store.MomentEdit
	if err := read(r, &e); err != nil {
		return err
	}
	id, change, err := s.Store.AddMoment(r.Context(), e, s.today(r.Context()), s.Now())
	if err != nil {
		return err
	}
	return s.changed(w, http.StatusCreated, change, map[string]any{"id": id})
}

func (s *Server) moment(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	m, err := s.Store.MomentByID(r.Context(), id)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"moment": m})
	return nil
}

func (s *Server) notes(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	q := r.URL.Query()
	f := store.NoteFilter{Kind: q.Get("kind"), Who: q.Get("who"), Done: q.Get("done") == "1" || q.Get("done") == "true"}
	var err error
	if f.Person, err = about(r); err != nil {
		return err
	}
	list, err := s.Store.Notes(r.Context(), f)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"notes": nonNil(list)})
	return nil
}

func (s *Server) addNote(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var e store.NoteEdit
	if err := read(r, &e); err != nil {
		return err
	}
	note, change, err := s.Store.AddNote(r.Context(), id, e, s.Now())
	if err != nil {
		return err
	}
	return s.changed(w, http.StatusCreated, change, map[string]any{"id": note})
}
