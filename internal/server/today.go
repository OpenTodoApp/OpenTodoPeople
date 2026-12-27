package server

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/capture"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// Today, the one field for anything, and search (OpenSpec: today, capture, search).
func (s *Server) todayRoutes() {
	s.handle("GET /api/v1/today", signedIn, s.getToday)
	s.handle("POST /api/v1/today/more", signedIn, s.moreHellos)
	s.handle("POST /api/v1/people/{id}/rest", signedIn, s.rest)
	s.handle("GET /api/v1/appointments", signedIn, s.appointments)
	s.handle("POST /api/v1/appointments/{id}/keep", signedIn, s.keepAppointment)
	s.handle("DELETE /api/v1/appointments/{id}", signedIn, s.dropAppointment)
	s.handle("POST /api/v1/capture", signedIn, s.patiently(s.readCapture))
	s.handle("POST /api/v1/capture/save", signedIn, s.saveCapture)
	s.handle("GET /api/v1/search", signedIn, s.search)
}

func (s *Server) getToday(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	t, err := s.Store.Today(r.Context(), s.today(r.Context()))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, t)
	return nil
}

func (s *Server) moreHellos(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if _, _, err := s.Store.Hellos(r.Context(), s.today(r.Context()), 0, 3); err != nil {
		return err
	}
	return s.getToday(w, r, nil)
}

func (s *Server) rest(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct {
		// Until is a day to come; Days counts from today; Never takes them out of Today for good.
		Until string `json:"until"`
		Days  int    `json:"days"`
		Never bool   `json:"never"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	today := s.today(r.Context())
	if in.Until == "" && in.Days > 0 && in.Days <= store.MaxRhythm {
		in.Until = day.Add(today, in.Days)
	}
	change, err := s.Store.Rest(r.Context(), id, in.Until, in.Never, today, s.Now())
	if err != nil {
		return err
	}
	return s.changed(w, http.StatusOK, change, nil)
}

func (s *Server) appointments(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	today := s.today(r.Context())
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if from == "" {
		from = today
	}
	if to == "" && day.Valid(from) {
		to = day.Add(from, 30)
	}
	if !day.Valid(from) || !day.Valid(to) || day.Between(from, to) < 0 || day.Between(from, to) > 366 {
		return errDays
	}
	list, err := s.Store.Appointments(r.Context(), from, to)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"appointments": nonNil(list)})
	return nil
}

var errDays = &failure{http.StatusBadRequest, "days", "From and to are days, such as 2026-12-31, at most a year apart."}

func (s *Server) keepAppointment(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var e store.MomentEdit
	if err := read(r, &e); err != nil {
		return err
	}
	moment, change, err := s.Store.KeepEvent(r.Context(), id, e, s.Now())
	if err != nil {
		return err
	}
	return s.changed(w, http.StatusCreated, change, map[string]any{"id": moment})
}

func (s *Server) dropAppointment(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.Store.DropEvent(r.Context(), id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

const captureMost = 2000

var errCapture = &failure{http.StatusBadRequest, "capture", "Write something, in up to 2000 characters."}

var errCaptureDay = &failure{http.StatusBadRequest, "day", "The day it was written is as 2026-12-27, and not after today."}

// readCapture reads a sentence into what it is about, and keeps nothing: by rules, or by the owner's AI when asked.
func (s *Server) readCapture(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Text string `json:"text"`
		// With are the people it is about when it names nobody: whose page it was written on.
		With []int64 `json:"with"`
		// AI asks the model to read it.
		AI   bool   `json:"ai"`
		Lang string `json:"lang"`
		// Day is when it was written, if not today: "yesterday" is said from it.
		Day string `json:"day"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	in.Text = strings.TrimSpace(in.Text)
	if in.Text == "" || utf8.RuneCountInString(in.Text) > captureMost || len(in.With) > 20 {
		return errCapture
	}
	known, _, err := s.Store.Known(r.Context())
	if err != nil {
		return err
	}
	today := s.today(r.Context())
	written := in.Day != "" && in.Day != today
	if written {
		if !day.Valid(in.Day) || in.Day > day.Add(today, 1) { // a device may be a day ahead
			return errCaptureDay
		}
		today = in.Day
	}
	items := capture.Read(in.Text, known, in.With, today)
	if in.AI {
		if items, err = s.captureWithAI(r.Context(), in.Text, known, in.With, today); err != nil {
			return err
		}
	}
	for i := range items {
		if written && items[i].Kind == "moment" && items[i].Day == "" {
			items[i].Day = today
		}
	}
	s.answer(w, http.StatusOK, map[string]any{"items": nonNil(items)})
	return nil
}

// onceSaved remembers the last answers by the name their request had. A restart forgets them: a name is for the minutes in
// which a phone asks again, not for good.
type onceSaved struct {
	sync.Mutex
	names   []string
	answers map[string]any
}

const onceMost = 1000

func (o *onceSaved) answer(name string) (any, bool) {
	a, ok := o.answers[name]
	return a, ok
}

func (o *onceSaved) keep(name string, answer any) {
	if o.answers == nil {
		o.answers = map[string]any{}
	}
	if len(o.names) == onceMost {
		delete(o.answers, o.names[0])
		o.names = o.names[1:]
	}
	o.names, o.answers[name] = append(o.names, name), answer
}

// captured is one thing read from a sentence, as the person confirmed it.
type captured struct {
	Kind   string  `json:"kind"`
	People []int64 `json:"people"`
	// Unsure is there so that what capture gave can be sent back as it is; a name that is still unclear is refused.
	Unsure []capture.Choice `json:"unsure"`
	New    []string         `json:"new"` // names of people to add
	Text   string           `json:"text"`
	Day    string           `json:"day"`
	Time   string           `json:"time"`
	Moment string           `json:"moment"`
	Who    string           `json:"who"`
	On     string           `json:"on"`
}

var errCaptured = &failure{http.StatusBadRequest, "captured", "Say who it is about, and what it is: moment, promise, remember, next, gift or birthday."}

func (s *Server) saveCapture(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Items []captured `json:"items"`
		// Once is a name the client gives: sent again with it, because the answer was lost, they are not saved twice.
		Once string `json:"once"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if len(in.Items) == 0 || len(in.Items) > 20 || len(in.Once) > 64 {
		return errCaptured
	}
	if in.Once != "" {
		s.once.Lock()
		defer s.once.Unlock()
		if before, ok := s.once.answer(in.Once); ok {
			s.answer(w, http.StatusCreated, before)
			return nil
		}
	}
	for _, it := range in.Items {
		if len(it.Unsure) > 0 || len(it.People)+len(it.New) == 0 || len(it.People)+len(it.New) > 50 {
			return errCaptured
		}
		switch it.Kind {
		case "moment", "promise", "remember", "next", "gift", "birthday":
		default:
			return errCaptured
		}
	}
	ctx, today := r.Context(), s.today(r.Context())
	changes, people := []int64{}, []int64{}
	saved := false
	defer func() { // all of it, or nothing
		if !saved {
			for _, c := range slices.Backward(changes) {
				if _, err := s.Store.Undo(ctx, c, s.Now()); err != nil {
					s.Log.Error("undoing half a note", "error", err)
				}
			}
		}
	}()
	added := map[string]int64{}
	for _, it := range in.Items {
		for _, name := range it.New {
			name = strings.TrimSpace(name)
			id, ok := added[name]
			if !ok {
				var change int64
				var err error
				if id, change, err = s.Store.AddPerson(ctx, store.PersonEdit{Name: &name}, s.Now()); err != nil {
					return err
				}
				added[name], changes = id, append(changes, change)
			}
			it.People = append(it.People, id)
		}
		made, err := s.saveCaptured(ctx, it, today)
		changes, people = append(changes, made...), append(people, it.People...)
		if err != nil {
			return err
		}
	}
	saved = true
	s.wakeLinks()
	answer := map[string]any{"changes": changes, "people": people}
	if in.Once != "" {
		s.once.keep(in.Once, answer)
	}
	s.answer(w, http.StatusCreated, answer)
	return nil
}

func (s *Server) saveCaptured(ctx context.Context, it captured, today string) ([]int64, error) {
	if it.Kind == "moment" {
		e := store.MomentEdit{People: &it.People, Text: &it.Text, Time: &it.Time}
		if it.Day != "" {
			e.Day = &it.Day
		}
		if it.Moment != "" {
			e.Kind = &it.Moment
		}
		_, change, err := s.Store.AddMoment(ctx, e, today, s.Now())
		if err != nil {
			return nil, err
		}
		return []int64{change}, nil
	}
	var changes []int64
	for _, id := range it.People {
		var change int64
		var err error
		if it.Kind == "birthday" {
			change, err = s.Store.EditPerson(ctx, id, store.PersonEdit{Birthday: &it.On}, s.Now())
		} else {
			e := store.NoteEdit{Kind: &it.Kind, Text: &it.Text}
			if it.Day != "" {
				e.Day = &it.Day
			}
			if it.Who != "" {
				e.Who = &it.Who
			}
			_, change, err = s.Store.AddNote(ctx, id, e, s.Now())
		}
		if err != nil {
			return changes, err
		}
		changes = append(changes, change)
	}
	return changes, nil
}

func (s *Server) search(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	most, err := number(r, "limit", 50, 1, 200)
	if err != nil {
		return err
	}
	found, err := s.Store.Find(r.Context(), r.URL.Query().Get("q"), s.today(r.Context()), most)
	if err != nil {
		return err
	}
	found.People, found.Moments, found.Notes = nonNil(found.People), nonNil(found.Moments), nonNil(found.Notes)
	s.answer(w, http.StatusOK, found)
	return nil
}
