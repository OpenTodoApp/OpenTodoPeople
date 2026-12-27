package store

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
)

// Hello is someone a day proposes to say hello to.
type Hello struct {
	Person
	// State is open, done (they were in touch that day) or later (not now).
	State string `json:"state"`
	// Moment is the last one, to start from, and Next what the owner wants to speak of.
	Moment *Moment `json:"moment"`
	Next   []Note  `json:"next"`
	// Life is what changed for them not long ago, to ask about.
	Life *Moment `json:"life,omitempty"`
	Task string  `json:"task,omitempty"`
}

// Appointment is something in a calendar with people the owner knows.
type Appointment struct {
	ID     int64  `json:"id"`
	Source string `json:"source"` // a calendar's id, opentodo, or task
	Day    string `json:"day"`
	Time   string `json:"time,omitempty"`
	Title  string `json:"title"`
	Place  string `json:"place,omitempty"`
	With   []Who  `json:"with"`
	state  string
}

// Dropped says that the owner does not want to hear of it.
func (a Appointment) Dropped() bool { return a.state == "no" }

// Today is what a day has to say. It is finite.
type Today struct {
	Day    string  `json:"day"`
	Hellos []Hello `json:"hellos"`
	// More says that others could be proposed, if asked.
	More         bool          `json:"more"`
	Dates        []Coming      `json:"dates"`
	Promises     []Note        `json:"promises"`
	Appointments []Appointment `json:"appointments"`
	// Matters is what is open with those of the appointments, to have at hand when they meet.
	Matters []Matters `json:"matters"`
	// Suggested are appointments past, to keep as moments with a tap.
	Suggested []Appointment `json:"suggested"`
	// Memories are a few moments of these days in other years.
	Memories []Moment `json:"memories"`
}

// Today reads a day, choosing whom to propose the first time.
func (s *Store) Today(ctx context.Context, today string) (*Today, error) {
	c, err := s.Choices(ctx)
	if err != nil {
		return nil, err
	}
	t := &Today{Day: today}
	if t.Hellos, t.More, err = s.Hellos(ctx, today, c.Hellos, 0); err != nil {
		return nil, err
	}
	if t.Dates, err = s.DueDates(ctx, today, c.Before); err != nil {
		return nil, err
	}
	promises, err := s.Notes(ctx, NoteFilter{Kind: "promise", Who: "me"})
	if err != nil {
		return nil, err
	}
	soon := day.Add(today, 7)
	t.Promises = slices.DeleteFunc(promises, func(n Note) bool { return n.Day == "" || n.Day > soon })
	all, err := s.Appointments(ctx, day.Add(today, -5), today)
	if err != nil {
		return nil, err
	}
	t.Appointments, t.Suggested, t.Matters = []Appointment{}, []Appointment{}, []Matters{}
	var with []int64
	for _, a := range all {
		if a.Day == today && a.Source != "task" && a.state != "no" {
			t.Appointments = append(t.Appointments, a)
			for _, w := range a.With {
				if !slices.Contains(with, w.ID) {
					with = append(with, w.ID)
				}
			}
		} else if a.state == "" {
			t.Suggested = append(t.Suggested, a)
		}
	}
	if len(with) > 0 {
		if t.Matters, err = s.Matters(ctx, with...); err != nil {
			return nil, err
		}
	}
	t.Memories = []Moment{}
	if c.Memories {
		t.Memories, err = s.Memories(ctx, today, 2)
	}
	return t, err
}

// Hellos lists whom a day proposes, choosing them the first time it is asked, and extra more when asked. It says whether
// others could be proposed.
func (s *Store) Hellos(ctx context.Context, today string, most, extra int) ([]Hello, bool, error) {
	all, err := s.people(As(ctx, Actor{}), "")
	if err != nil {
		return nil, false, err
	}
	var chosen bool
	key := "hellos"
	if raw, err := s.Setting(ctx, key); err == nil {
		chosen = string(raw) >= today
	} else if !errors.Is(err, ErrNotFound) {
		return nil, false, err
	}
	type pick struct {
		id          int64
		state, task string
	}
	var picks []pick
	seen := map[int64]int{} // how many of the last seven days proposed them
	err = each(ctx, s.rd, "SELECT day, person_id, state, task FROM picks WHERE day > ? ORDER BY day, position", []any{day.Add(today, -7)}, func(scan func(...any) error) error {
		var on string
		var p pick
		if err := scan(&on, &p.id, &p.state, &p.task); err != nil {
			return err
		}
		if on == today {
			picks = append(picks, p)
		} else if on < today {
			seen[p.id]++
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	waiting := due(all, today, seen)
	waiting = slices.DeleteFunc(waiting, func(id int64) bool { return slices.ContainsFunc(picks, func(p pick) bool { return p.id == id }) })
	want := extra
	if !chosen {
		want = most
	}
	if want > 0 || !chosen {
		err = s.inTx(ctx, func(tx *sql.Tx) error {
			for _, id := range waiting[:min(want, len(waiting))] {
				if _, err := tx.ExecContext(ctx, "INSERT INTO picks (day, person_id, position) VALUES (?, ?, ?) ON CONFLICT DO NOTHING", today, id, len(picks)); err != nil {
					return err
				}
				picks = append(picks, pick{id: id, state: "open"})
			}
			_, err := tx.ExecContext(ctx, "INSERT INTO settings VALUES (?, ?) ON CONFLICT (name) DO UPDATE SET value = excluded.value", key, []byte(today))
			return err
		})
		if err != nil {
			return nil, false, err
		}
		waiting = waiting[min(want, len(waiting)):]
	}
	hellos := []Hello{}
	for _, p := range picks {
		i := slices.IndexFunc(all, func(x Person) bool { return x.ID == p.id })
		if i < 0 || all[i].Private && Outside(ctx) || all[i].Archived || all[i].DiedOn != "" {
			continue
		}
		h := Hello{Person: all[i], State: p.state, Task: p.task}
		if h.State == "open" && h.Last >= today {
			h.State = "done"
		}
		last, _, err := s.Moments(ctx, MomentFilter{Person: p.id, Life: new(false), Most: 1})
		if err != nil {
			return nil, false, err
		}
		life, _, err := s.Moments(ctx, MomentFilter{Person: p.id, Life: new(true), From: day.Add(today, -120), To: today, Most: 1})
		if err != nil {
			return nil, false, err
		}
		if len(life) > 0 {
			h.Life = &life[0]
		}
		if len(last) > 0 {
			h.Moment = &last[0]
		}
		if h.Next, err = s.Notes(ctx, NoteFilter{Person: p.id, Kind: "next"}); err != nil {
			return nil, false, err
		}
		hellos = append(hellos, h)
	}
	return hellos, len(waiting) > 0, nil
}

// due orders those it has been a while since, compared with their own rhythm. Someone never written about is not all at
// once: their first turn falls somewhere in the rhythm, always at the same place. Whoever was proposed in the last days
// and passed over comes after.
func due(all []Person, today string, seen map[int64]int) []int64 {
	type who struct {
		id    int64
		score float64
	}
	var list []who
	for _, p := range all {
		if p.Every <= 0 || p.Archived || p.DiedOn != "" || p.RestUntil > today {
			continue
		}
		since := 0
		if p.Last != "" {
			since = day.Between(p.Last, today)
		} else {
			since = day.Between(day.Of(p.Created), today) + int(p.ID*7919%int64(p.Every))
		}
		if since < p.Every {
			continue
		}
		score := min(float64(since)/float64(p.Every), 4) / float64(1+seen[p.ID])
		if p.Starred {
			score *= 1.2
		}
		list = append(list, who{p.ID, score})
	}
	slices.SortFunc(list, func(a, b who) int { return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.id, b.id)) })
	ids := make([]int64, len(list))
	for i, w := range list {
		ids[i] = w.id
	}
	return ids
}

// Rest puts someone off until a day, or for good when never: Today does not propose them before.
func (s *Store) Rest(ctx context.Context, person int64, until string, never bool, today string, now time.Time) (int64, error) {
	e := PersonEdit{RestUntil: &until}
	if never {
		e = PersonEdit{Rhythm: new(0)}
	} else if !day.Valid(until) || until <= today {
		return 0, invalid("until is a day to come: 2027-01-31")
	}
	id, err := s.change(ctx, now, "person.rested", func(c *Change) error { return c.editPerson(person, e) })
	if err != nil {
		return 0, err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE picks SET state = 'later' WHERE day = ? AND person_id = ? AND state = 'open'", today, person)
	return id, err
}

// SetPickTask notes the task OpenTodo has for a hello.
func (s *Store) SetPickTask(ctx context.Context, on string, person int64, task string) error {
	return one(s.db.ExecContext(ctx, "UPDATE picks SET task = ? WHERE day = ? AND person_id = ?", task, on, person))
}

// Tasked is something of People's that is a task in OpenTodo.
type Tasked struct {
	Task   string
	Note   int64 // a promise
	Person int64 // a hello
	Name   string
	Day    string
}

// TasksOut lists what is a task in OpenTodo and not done here: promises, and the hellos since a day.
func (s *Store) TasksOut(ctx context.Context, since string) ([]Tasked, error) {
	var all []Tasked
	err := each(ctx, s.rd, `SELECT n.task, n.id, p.id, p.name, '' FROM notes n JOIN people p ON p.id = n.person_id WHERE n.task != '' AND n.done_at = 0
		UNION ALL SELECT k.task, 0, p.id, p.name, k.day FROM picks k JOIN people p ON p.id = k.person_id WHERE k.task != '' AND k.state = 'open' AND k.day >= ?`, []any{since}, func(scan func(...any) error) error {
		var t Tasked
		err := scan(&t.Task, &t.Note, &t.Person, &t.Name, &t.Day)
		all = append(all, t)
		return err
	})
	return all, err
}

// ClosePick says that a hello's task is settled.
func (s *Store) ClosePick(ctx context.Context, task string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE picks SET state = 'done' WHERE task = ? AND state = 'open'", task)
	return err
}

// Event is an appointment as a calendar gives it, or a task done.
type Event struct {
	UID, Day, Time, Title, Place string
	Emails                       []string
	// Names are those of its guests, by address, where the calendar says them.
	Names map[string]string
}

// SaveEvents replaces what a source has between two days. What the owner said about an event stays.
func (s *Store) SaveEvents(ctx context.Context, source, from, to string, events []Event, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		seen := now.UnixNano()
		for _, e := range events {
			emails, _ := json.Marshal(orEmpty(e.Emails))
			if e.Names == nil {
				e.Names = map[string]string{}
			}
			called, _ := json.Marshal(e.Names)
			if _, err := tx.ExecContext(ctx, `INSERT INTO events (source, uid, day, time, title, place, emails, names, seen) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
				ON CONFLICT (source, uid, day) DO UPDATE SET time = excluded.time, title = excluded.title, place = excluded.place, emails = excluded.emails, names = excluded.names, seen = excluded.seen`,
				source, clip(e.UID, 500), e.Day, e.Time, clip(e.Title, maxLine), clip(e.Place, maxLine), string(emails), string(called), seen); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM events WHERE source = ? AND day BETWEEN ? AND ? AND seen != ? AND state = ''", source, from, to, seen)
		return err
	})
}

// ForgetEvents removes everything a source gave.
func (s *Store) ForgetEvents(ctx context.Context, source string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM events WHERE source = ?", source)
	return err
}

// Appointments lists the events between two days that name people the owner knows, by day and time. One that names someone
// private is not an outsider's to see. What was written down already is left out of what can be kept.
func (s *Store) Appointments(ctx context.Context, from, to string) ([]Appointment, error) {
	if none, err := s.none(ctx, "events WHERE day BETWEEN ? AND ?", from, to); none || err != nil {
		return []Appointment{}, err
	}
	known, people, err := s.Known(As(ctx, Actor{}))
	if err != nil {
		return nil, err
	}
	mail := map[string]int64{}
	err = each(ctx, s.rd, "SELECT person_id, value FROM ways WHERE kind = 'email'", nil, func(scan func(...any) error) error {
		var id int64
		var v string
		err := scan(&id, &v)
		mail[strings.ToLower(v)] = id
		return err
	})
	if err != nil {
		return nil, err
	}
	written := map[string]bool{} // day/person of the moments there are
	err = each(ctx, s.rd, "SELECT m.day, x.person_id FROM moments m JOIN moment_people x ON x.moment_id = m.id WHERE m.day BETWEEN ? AND ?", []any{from, to}, func(scan func(...any) error) error {
		var on string
		var id int64
		err := scan(&on, &id)
		written[on+"/"+itoa(id)] = true
		return err
	})
	if err != nil {
		return nil, err
	}
	all := []Appointment{}
	err = each(ctx, s.rd, "SELECT id, source, day, time, title, place, emails, state FROM events WHERE day BETWEEN ? AND ? ORDER BY day, time, id", []any{from, to}, func(scan func(...any) error) error {
		a := Appointment{With: []Who{}}
		var emails string
		if err := scan(&a.ID, &a.Source, &a.Day, &a.Time, &a.Title, &a.Place, &emails, &a.state); err != nil {
			return err
		}
		var who []string
		if err := json.Unmarshal([]byte(emails), &who); err != nil {
			return err
		}
		ids := known.Sure(a.Title)
		for _, e := range who {
			if id, ok := mail[strings.ToLower(e)]; ok && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
		done := true
		for _, id := range ids {
			p := people[id]
			if p.Private && Outside(ctx) {
				return nil
			}
			if p.Archived || p.DiedOn != "" {
				continue
			}
			a.With = append(a.With, Who{ID: p.ID, Name: p.Name, Photo: p.Photo, Hue: p.Hue})
			done = done && written[a.Day+"/"+itoa(id)]
		}
		if len(a.With) == 0 {
			return nil
		}
		if done && a.state == "" {
			a.state = "kept"
		}
		all = append(all, a)
		return nil
	})
	return all, err
}

// KeepEvent writes an appointment down as a moment.
func (s *Store) KeepEvent(ctx context.Context, id int64, e MomentEdit, now time.Time) (moment, change int64, err error) {
	var on, at, title, place, source string
	err = s.rd.QueryRowContext(ctx, "SELECT day, time, title, place, source FROM events WHERE id = ?", id).Scan(&on, &at, &title, &place, &source)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, ErrNotFound
	} else if err != nil {
		return 0, 0, err
	}
	if e.People == nil {
		all, err := s.Appointments(ctx, on, on)
		if err != nil {
			return 0, 0, err
		}
		i := slices.IndexFunc(all, func(a Appointment) bool { return a.ID == id })
		if i < 0 {
			return 0, 0, ErrNotFound
		}
		ids := []int64{}
		for _, w := range all[i].With {
			ids = append(ids, w.ID)
		}
		e.People = &ids
	}
	fill := func(to **string, v string) {
		if *to == nil {
			*to = &v
		}
	}
	fill(&e.Day, on)
	fill(&e.Time, at)
	fill(&e.Text, title)
	fill(&e.Place, place)
	e.Origin = "calendar"
	if source == "task" || source == "opentodo" {
		e.Origin = "opentodo"
	}
	if moment, change, err = s.AddMoment(ctx, e, on, now); err != nil {
		return 0, 0, err
	}
	return moment, change, s.setEvent(ctx, id, "kept")
}

// DropEvent says that an appointment is not to be proposed.
func (s *Store) DropEvent(ctx context.Context, id int64) error { return s.setEvent(ctx, id, "no") }

func (s *Store) setEvent(ctx context.Context, id int64, state string) error {
	return one(s.db.ExecContext(ctx, "UPDATE events SET state = ? WHERE id = ?", state, id))
}

// ForgetOld removes the events and the picks of long ago.
func (s *Store) ForgetOld(ctx context.Context, today string) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM events WHERE day < ?", day.Add(today, -60)); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, "DELETE FROM picks WHERE day < ?", day.Add(today, -60))
	return err
}
