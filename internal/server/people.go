package server

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/photo"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// The people, their circles, and what is known of them (OpenSpec: people, circles).
func (s *Server) peopleRoutes() {
	s.handle("GET /api/v1/people", signedIn, s.people)
	s.handle("POST /api/v1/people", signedIn, s.addPerson)
	s.handle("POST /api/v1/people/many", signedIn, s.changeMany)
	s.handle("GET /api/v1/people/loose", signedIn, s.loose)
	// Whom the calendar knows is nobody of People's yet: only the owner sees them.
	s.handle("GET /api/v1/strangers", signedIn.humansOnly(), s.strangers)
	s.handle("POST /api/v1/strangers/pass", signedIn.humansOnly(), s.passStranger)
	s.handle("GET /api/v1/people/{id}", signedIn, s.person)
	s.handle("PATCH /api/v1/people/{id}", signedIn, s.editPerson)
	s.handle("DELETE /api/v1/people/{id}", signedIn, s.removePerson)
	// For good: also from the history. Only a person decides that.
	s.handle("DELETE /api/v1/people/{id}/forever", signedIn.humansOnly(), s.erasePerson)
	s.handle("PUT /api/v1/people/{id}/photo", signedIn, s.setPhoto)
	s.handle("DELETE /api/v1/people/{id}/photo", signedIn, s.removePhoto)
	s.handle("GET /api/v1/photos/{hash}", signedIn, s.photo)

	s.handle("POST /api/v1/people/{id}/ties", signedIn, s.addTie)
	s.handle("DELETE /api/v1/ties/{id}", signedIn, removing(s, s.Store.RemoveTie))
	s.handle("GET /api/v1/dates", signedIn, s.dates)
	s.handle("POST /api/v1/people/{id}/dates", signedIn, s.addDate)
	s.handle("PATCH /api/v1/dates/{id}", signedIn, editing(s, s.Store.EditDate))
	s.handle("DELETE /api/v1/dates/{id}", signedIn, removing(s, s.Store.RemoveDate))

	s.handle("GET /api/v1/circles", signedIn, s.circles)
	s.handle("POST /api/v1/circles", signedIn, adding(s, s.Store.AddCircle))
	s.handle("PATCH /api/v1/circles/{id}", signedIn, editing(s, s.Store.EditCircle))
	s.handle("DELETE /api/v1/circles/{id}", signedIn, removing(s, s.Store.RemoveCircle))
	s.handle("GET /api/v1/fields", signedIn, s.fields)
	s.handle("POST /api/v1/fields", signedIn, adding(s, s.Store.AddField))
	s.handle("PATCH /api/v1/fields/{id}", signedIn, editing(s, s.Store.EditField))
	s.handle("DELETE /api/v1/fields/{id}", signedIn, removing(s, s.Store.RemoveField))
}

// loose lists who is in no circle and has no rhythm, to choose whom to keep close.
func (s *Server) loose(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	most, err := number(r, "limit", 20, 1, 200)
	if err != nil {
		return err
	}
	list, all, err := s.Store.LoosePeople(r.Context(), s.today(r.Context()), most)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"people": list, "all": all})
	return nil
}

func (s *Server) strangers(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.Store.Strangers(r.Context(), s.today(r.Context()))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"strangers": list})
	return nil
}

func (s *Server) passStranger(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Email string `json:"email"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.PassStranger(r.Context(), in.Email); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// adding, editing and removing are the routes that only pass what they read to the store.
func adding[E any](s *Server, add func(context.Context, E, time.Time) (int64, int64, error)) handler {
	return func(w http.ResponseWriter, r *http.Request, _ *visitor) error {
		var e E
		if err := read(r, &e); err != nil {
			return err
		}
		id, change, err := add(r.Context(), e, s.Now())
		if err != nil {
			return err
		}
		return s.changed(w, http.StatusCreated, change, map[string]any{"id": id})
	}
}

func editing[E any](s *Server, edit func(context.Context, int64, E, time.Time) (int64, error)) handler {
	return func(w http.ResponseWriter, r *http.Request, _ *visitor) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		var e E
		if err := read(r, &e); err != nil {
			return err
		}
		change, err := edit(r.Context(), id, e, s.Now())
		if err != nil {
			return err
		}
		return s.changed(w, http.StatusOK, change, nil)
	}
}

func removing(s *Server, remove func(context.Context, int64, time.Time) (int64, error)) handler {
	return func(w http.ResponseWriter, r *http.Request, _ *visitor) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		change, err := remove(r.Context(), id, s.Now())
		if err != nil {
			return err
		}
		return s.changed(w, http.StatusOK, change, nil)
	}
}

// people lists everyone, or whom a search finds.
func (s *Server) people(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var list []store.Person
	if q := r.URL.Query().Get("q"); q != "" {
		found, err := s.Store.Find(r.Context(), q, s.today(r.Context()), 200)
		if err != nil {
			return err
		}
		list = found.People
	} else {
		var err error
		if list, err = s.Store.People(r.Context()); err != nil {
			return err
		}
	}
	s.answer(w, http.StatusOK, map[string]any{"people": nonNil(list)})
	return nil
}

func (s *Server) addPerson(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var e store.PersonEdit
	if err := read(r, &e); err != nil {
		return err
	}
	var alike []store.Person
	if e.Name != nil {
		var err error
		if alike, err = s.Store.Alike(r.Context(), *e.Name); err != nil {
			return err
		}
	}
	id, change, err := s.Store.AddPerson(r.Context(), e, s.Now())
	if err != nil {
		return err
	}
	p, err := s.Store.Dossier(r.Context(), id)
	if err != nil && !errors.Is(err, store.ErrNotFound) { // a token can add someone private, and then not see them
		return err
	}
	return s.changed(w, http.StatusCreated, change, map[string]any{"id": id, "person": p, "alike": nonNil(alike)})
}

// personView is someone's page: everything known of them, the last moments, and how the months went.
type personView struct {
	Person  *store.Dossier `json:"person"`
	Moments []store.Moment `json:"moments"`
	// Next reads the moments before these, as before of GET /api/v1/moments.
	Next string `json:"next,omitempty"`
	// Life is what changed in their life, the last first; moments are the times they were in touch.
	Life []store.Moment `json:"life"`
	// Months is how many moments each of the last twelve months had, as 2026-12.
	Months map[string]int `json:"months"`
	// Tasks are the open ones of the owner's OpenTodo about them.
	Tasks []store.OpenTask `json:"tasks"`
	// Maybe are ties that follow from those there are.
	Maybe []store.MaybeTie `json:"maybe"`
	// Appointments are those to come with them.
	Appointments []store.Appointment `json:"appointments"`
}

func (s *Server) personOn(ctx context.Context, id int64) (*personView, error) {
	d, err := s.Store.Dossier(ctx, id)
	if err != nil {
		return nil, err
	}
	v := &personView{Person: d, Appointments: []store.Appointment{}}
	if v.Moments, v.Next, err = s.Store.Moments(ctx, store.MomentFilter{Person: id, Life: new(false), Most: 30}); err != nil {
		return nil, err
	}
	if v.Life, _, err = s.Store.Moments(ctx, store.MomentFilter{Person: id, Life: new(true), Most: 100}); err != nil {
		return nil, err
	}
	v.Moments, v.Life = nonNil(v.Moments), nonNil(v.Life)
	today := s.today(ctx)
	if v.Months, err = s.Store.Months(ctx, id, day.Add(today, -365)); err != nil {
		return nil, err
	}
	coming, err := s.Store.Appointments(ctx, today, day.Add(today, 60))
	if err != nil {
		return nil, err
	}
	for _, a := range coming {
		for _, w := range a.With {
			if w.ID == id && len(v.Appointments) < 5 {
				v.Appointments = append(v.Appointments, a)
			}
		}
	}
	if v.Tasks, err = s.Store.Tasks(ctx, store.TaskFilter{Person: id}); err != nil {
		return nil, err
	}
	if v.Maybe, err = s.Store.MaybeTies(ctx, id); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *Server) person(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	v, err := s.personOn(r.Context(), id)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

func (s *Server) editPerson(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var e store.PersonEdit
	if err := read(r, &e); err != nil {
		return err
	}
	change, err := s.Store.EditPerson(r.Context(), id, e, s.Now())
	if err != nil {
		return err
	}
	p, err := s.Store.Dossier(r.Context(), id)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	return s.changed(w, http.StatusOK, change, map[string]any{"person": p})
}

func (s *Server) removePerson(w http.ResponseWriter, r *http.Request, v *visitor) error {
	return removing(s, s.Store.RemovePerson)(w, r, v)
}

func (s *Server) erasePerson(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.Store.Erase(r.Context(), id, s.Now()); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) changeMany(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var m store.Many
	if err := read(r, &m); err != nil {
		return err
	}
	change, err := s.Store.ChangeMany(r.Context(), m, s.Now())
	if err != nil {
		return err
	}
	return s.changed(w, http.StatusOK, change, nil)
}

var errPhoto = &failure{http.StatusBadRequest, "photo", "This is not a picture that can be read: a JPEG, PNG, GIF or WebP."}

func (s *Server) setPhoto(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	small, err := photo.Make(raw)
	if errors.Is(err, photo.ErrNot) {
		return errPhoto
	} else if err != nil {
		return err
	}
	return s.savePhoto(w, r, id, small)
}

func (s *Server) savePhoto(w http.ResponseWriter, r *http.Request, id int64, small []byte) error {
	change, err := s.Store.SetPhoto(r.Context(), id, photo.Type, small, s.Now())
	if err != nil {
		return err
	}
	p, err := s.Store.PersonByID(r.Context(), id)
	if err != nil {
		return err
	}
	return s.changed(w, http.StatusOK, change, map[string]any{"photo": p.Photo})
}

func (s *Server) removePhoto(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	return s.savePhoto(w, r, id, nil)
}

func (s *Server) photo(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	kind, data, err := s.Store.Photo(r.Context(), r.PathValue("hash"))
	if err != nil {
		return err
	}
	return serveImage(w, kind, data)
}

func (s *Server) addTie(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct {
		// Person is the other one, who is Kind to the one in the address: their sister, their colleague.
		Person int64  `json:"person"`
		Kind   string `json:"kind"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	tie, change, err := s.Store.AddTie(r.Context(), id, in.Person, in.Kind, s.Now())
	if err != nil {
		return err
	}
	return s.changed(w, http.StatusCreated, change, map[string]any{"id": tie})
}

func (s *Server) dates(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	within, err := number(r, "within", 365, 0, 366)
	if err != nil {
		return err
	}
	list, err := s.Store.ComingDates(r.Context(), s.today(r.Context()), within)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"dates": nonNil(list)})
	return nil
}

func (s *Server) addDate(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var e store.DateEdit
	if err := read(r, &e); err != nil {
		return err
	}
	date, change, err := s.Store.AddDate(r.Context(), id, e, s.Now())
	if err != nil {
		return err
	}
	return s.changed(w, http.StatusCreated, change, map[string]any{"id": date})
}

func (s *Server) circles(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.Store.Circles(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"circles": nonNil(list)})
	return nil
}

func (s *Server) fields(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.Store.Fields(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"fields": nonNil(list)})
	return nil
}
