package server

import (
	"encoding/json"
	"net/http"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// How the owner likes things: how many hellos, when to be told, their own kinds of moment, what a person's page shows
// (OpenSpec: customising).
func (s *Server) settingsRoutes() {
	s.handle("GET /api/v1/choices", signedIn, s.choices)
	s.handle("PATCH /api/v1/choices", signedIn, s.setChoices)
}

// choicesView is the choices with what there is to choose from.
type choicesView struct {
	store.Choices
	Today    string   `json:"today"`
	Sections []string `json:"sections"`
	Moments  []string `json:"moments"`
	Life     []string `json:"life"`
	Services []string `json:"services"`
	Ties     []string `json:"ties"`
	Hues     []string `json:"hues"`
}

func (s *Server) choices(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	c, err := s.Store.Choices(r.Context())
	if err != nil {
		return err
	}
	c.Kinds, c.Page = nonNil(c.Kinds), nonNil(c.Page)
	s.answer(w, http.StatusOK, choicesView{c, s.today(r.Context()), store.Sections, store.Kinds, store.LifeKinds, store.Services, store.TieKinds, store.Hues})
	return nil
}

func (s *Server) setChoices(w http.ResponseWriter, r *http.Request, v *visitor) error {
	c, err := s.Store.Choices(r.Context())
	if err != nil {
		return err
	}
	// Only what is sent changes: a list that is sent replaces the one there was.
	var sent map[string]json.RawMessage
	if err := read(r, &sent); err != nil {
		return err
	}
	if _, ok := sent["kinds"]; ok {
		c.Kinds = nil
	}
	if _, ok := sent["page"]; ok {
		c.Page = nil
	}
	raw, err := json.Marshal(sent)
	if err != nil {
		return err
	}
	if err := readAll(raw, &c); err != nil {
		return err
	}
	if _, err := s.Store.SetChoices(r.Context(), c); err != nil {
		return err
	}
	return s.choices(w, r, v)
}
