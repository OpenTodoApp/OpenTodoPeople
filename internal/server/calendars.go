package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/ical"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// Calendars elsewhere: by a secret address, which is only read, or in a CalDAV account, where the owner can also put a
// plan to meet someone (OpenSpec: calendars).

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
		// Login and Password of a CalDAV account, whose Calendars, found before, are read.
		Login     string     `json:"login"`
		Password  string     `json:"password"`
		Calendars []davPlace `json:"calendars"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if len(in.Calendars) > 0 {
		return s.addAccount(w, r, v, in.Login, in.Password, in.Calendars)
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
	id, err := s.Store.AddCalendar(r.Context(), in.Name, at, "", "")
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

// readCalendar reads one again and notes how it went.
func (s *Server) readCalendar(ctx context.Context, c store.Calendar) error {
	at, password, err := s.calendarAt(c)
	if err != nil {
		return err
	}
	var data []byte
	if c.Login == "" {
		data, err = s.fetchCalendar(ctx, at)
	} else {
		data, err = s.fetchEvents(ctx, at, c.Login, password)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return s.Store.CalendarChecked(ctx, c.ID, shortError(err), s.Now())
	}
	return s.keepCalendar(ctx, c.ID, data)
}

func (s *Server) calendarAt(c store.Calendar) (at, password string, err error) {
	if at, err = s.Store.LinkSecret("calendar/" + c.ID); err == nil && c.Login != "" {
		password, err = s.Store.LinkSecret("calendar-password/" + c.ID)
	}
	return at, password, err
}

// fetchEvents reads the appointments around today of a calendar of an account, one calendar file after another.
func (s *Server) fetchEvents(ctx context.Context, at, login, password string) ([]byte, error) {
	today := s.today(ctx)
	compact := func(d string) string { return strings.ReplaceAll(d, "-", "") + "T000000Z" }
	reply, _, err := s.askDAV(ctx, "REPORT", at, at, login, password, "1", `<c:calendar-query xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav"><d:prop><c:calendar-data/></d:prop><c:filter><c:comp-filter name="VCALENDAR"><c:comp-filter name="VEVENT"><c:time-range start="`+
		compact(day.Add(today, -15))+`" end="`+compact(day.Add(today, 62))+`"/></c:comp-filter></c:comp-filter></c:filter></c:calendar-query>`)
	if err != nil {
		return nil, err
	}
	all := []byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n") // an empty one is a calendar too
	for _, r := range reply.Responses {
		for _, p := range r.Props {
			all = append(append(all, p.Prop.Calendar...), "\r\n"...)
		}
	}
	return all, nil
}

// findCalendars lists the calendars of a CalDAV account, to choose from. Nothing is kept.
func (s *Server) findCalendars(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		URL      string `json:"url"`
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	at, err := s.linkAddress(in.URL)
	if err != nil {
		return err
	}
	found, err := s.findDAV(r.Context(), at, in.Login, in.Password, davCalendars)
	if err != nil {
		return &failure{http.StatusBadRequest, "calendar", "No calendar could be read there " + shortError(err) + "."}
	}
	s.answer(w, http.StatusOK, map[string]any{"calendars": found})
	return nil
}

// addAccount reads some calendars of an account from now on.
func (s *Server) addAccount(w http.ResponseWriter, r *http.Request, v *visitor, login, password string, chosen []davPlace) error {
	if login == "" || len(login) > 320 || len(password) > 1024 {
		return &failure{http.StatusBadRequest, "login", "Write the user name and the password of the account."}
	}
	list, err := s.Store.Calendars(r.Context())
	if err != nil {
		return err
	}
	if len(list)+len(chosen) > linksMost {
		return errMost
	}
	have := map[string]bool{}
	for _, c := range list {
		at, _, err := s.calendarAt(c)
		if err != nil {
			return err
		}
		have[at] = true
	}
	for _, c := range chosen {
		at, err := s.linkAddress(c.URL)
		if err != nil {
			return err
		}
		if have[at] {
			continue
		}
		have[at] = true
		data, err := s.fetchEvents(r.Context(), at, login, password)
		if err != nil {
			return &failure{http.StatusBadRequest, "calendar", "This calendar could not be read " + shortError(err) + "."}
		}
		id, err := s.Store.AddCalendar(r.Context(), shorten(strings.TrimSpace(c.Name), 80), at, login, password)
		if err != nil {
			return err
		}
		if err := s.keepCalendar(r.Context(), id, data); err != nil {
			return err
		}
	}
	return s.calendars(w, r, v)
}

// planned begins the id of every appointment made here: only those can be taken back.
const planned = "people-"

// account finds a calendar an appointment can be put in.
func (s *Server) account(ctx context.Context, id string) (store.Calendar, error) {
	list, err := s.Store.Calendars(ctx)
	if err != nil {
		return store.Calendar{}, err
	}
	i := slices.IndexFunc(list, func(c store.Calendar) bool { return c.ID == id })
	if i < 0 {
		return store.Calendar{}, errNotFound
	}
	if list[i].Login == "" {
		return store.Calendar{}, &failure{http.StatusConflict, "calendar_read_only", "This calendar can only be read. Connect its account to write in it."}
	}
	return list[i], nil
}

// plan makes an appointment with someone: put in a calendar of an account, or only given as a file for any calendar app.
// Nobody is invited: it is for the owner alone.
func (s *Server) plan(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		People []int64 `json:"people"`
		Title  string  `json:"title"`
		Day    string  `json:"day"`
		// Time as 18:30; without it, the whole day. Minutes is how long, an hour when left out.
		Time    string `json:"time"`
		Minutes int    `json:"minutes"`
		Place   string `json:"place"`
		// Calendar is the id of one of an account; without it, nothing is written anywhere.
		Calendar string `json:"calendar"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	who, err := s.Store.People(r.Context())
	if err != nil {
		return err
	}
	var with []string
	for _, id := range in.People {
		i := slices.IndexFunc(who, func(p store.Person) bool { return p.ID == id })
		if i < 0 {
			return errNotFound
		}
		with = append(with, who[i].Name)
	}
	c, err := s.Store.Choices(r.Context())
	if err != nil {
		return err
	}
	if in.Title = strings.TrimSpace(in.Title); in.Title == "" {
		in.Title = strings.Join(with, ", ")
	}
	if in.Minutes == 0 {
		in.Minutes = 60
	}
	e, err := ical.Plan(ical.Meeting{UID: planned + store.NewID(), Title: in.Title, Place: in.Place, Day: in.Day, Time: in.Time, Minutes: in.Minutes}, c.Zone(), s.Now())
	if err != nil {
		return &failure{http.StatusBadRequest, "plan", "Write what it is, a day as 2027-01-31, a time as 18:30 and at most a day of minutes."}
	}
	out := map[string]any{"uid": e.UID, "file": string(e.File), "saved": false}
	if in.Calendar != "" {
		cal, err := s.account(r.Context(), in.Calendar)
		if err != nil {
			return err
		}
		if err := s.sendPlan(r.Context(), cal, http.MethodPut, e.UID, e.File); err != nil {
			return err
		}
		out["saved"] = true
	}
	s.answer(w, http.StatusCreated, out)
	return nil
}

// unplan takes back an appointment made here, from the calendar it was put in.
func (s *Server) unplan(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	uid := r.PathValue("uid")
	if id, ok := strings.CutPrefix(uid, planned); !ok || id == "" || strings.ContainsAny(id, "/.%?#") {
		return errNotFound
	}
	cal, err := s.account(r.Context(), r.URL.Query().Get("calendar"))
	if err != nil {
		return err
	}
	if err := s.sendPlan(r.Context(), cal, http.MethodDelete, uid, nil); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// sendPlan writes or removes an appointment there, then reads the calendar again.
func (s *Server) sendPlan(ctx context.Context, c store.Calendar, method, uid string, file []byte) error {
	at, password, err := s.calendarAt(c)
	if err != nil {
		return err
	}
	h := davLogin(c.Login, password)
	if method == http.MethodPut {
		h.Set("Content-Type", "text/calendar; charset=utf-8")
		h.Set("If-None-Match", "*")
	}
	a, err := s.sendDAV(ctx, method, strings.TrimSuffix(at, "/")+"/"+uid+".ics", at, h, file)
	if err == nil && a.Status/100 != 2 && (method == http.MethodPut || a.Status != http.StatusNotFound) {
		err = fmt.Errorf("it answered %d", a.Status)
	}
	if err != nil {
		return &failure{http.StatusBadGateway, "calendar", "The calendar did not take it " + shortError(err) + "."}
	}
	return s.readCalendar(ctx, c)
}
