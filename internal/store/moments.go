package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
)

// Moment is something that happened with one or more people.
type Moment struct {
	ID      int64  `json:"id"`
	Kind    string `json:"kind"`
	Day     string `json:"day"`
	Time    string `json:"time,omitempty"`
	Text    string `json:"text,omitempty"`
	Place   string `json:"place,omitempty"`
	Private bool   `json:"private,omitempty"`
	// Origin is where it came from: calendar, opentodo, import, or nothing when written here.
	Origin string `json:"origin,omitempty"`
	With   []Who  `json:"with"`
}

// Who is a person by name.
type Who struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Photo string `json:"photo,omitempty"`
	Hue   string `json:"hue"`
}

// MomentEdit changes what is set of a moment.
type MomentEdit struct {
	Kind    *string  `json:"kind"`
	Day     *string  `json:"day"`
	Time    *string  `json:"time"`
	Text    *string  `json:"text"`
	Place   *string  `json:"place"`
	Private *bool    `json:"private"`
	People  *[]int64 `json:"people"`
	Origin  string   `json:"-"`
}

var clock = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// Kinds of moment the app has a word for.
var Kinds = []string{"met", "call", "video", "message", "email", "letter", "gift", "other"}

func (s *Store) momentColumns(ctx context.Context, e MomentEdit) (image, error) {
	im := image{}
	if e.Kind != nil {
		c, err := s.Choices(ctx)
		if err != nil {
			return nil, err
		}
		if !c.HasKind(*e.Kind) {
			return nil, invalid("there is no kind of moment %q", *e.Kind)
		}
		im["kind"] = *e.Kind
	}
	if e.Day != nil {
		if !day.Valid(*e.Day) {
			return nil, invalid("the day is written 2026-12-27")
		}
		im["day"] = *e.Day
	}
	if e.Time != nil {
		if *e.Time != "" && !clock.MatchString(*e.Time) {
			return nil, invalid("the time is written 18:30")
		}
		im["time"] = *e.Time
	}
	if e.Text != nil {
		t, err := body("The text", *e.Text)
		if err != nil {
			return nil, err
		}
		im["text"] = t
	}
	if e.Place != nil {
		p, err := line("The place", *e.Place)
		if err != nil {
			return nil, err
		}
		im["place"] = p
	}
	if e.Private != nil {
		if Outside(ctx) {
			return nil, invalid("only the app says what is private")
		}
		im["private"] = *e.Private
	}
	return im, nil
}

// AddMoment writes down that something happened. Without a day it was today, without a kind they met.
func (s *Store) AddMoment(ctx context.Context, e MomentEdit, today string, now time.Time) (id, change int64, err error) {
	if e.Day == nil {
		e.Day = &today
	}
	if e.Kind == nil {
		e.Kind = new("met")
	}
	if e.People == nil {
		e.People = &[]int64{}
	}
	im, err := s.momentColumns(ctx, e)
	if err != nil {
		return 0, 0, err
	}
	change, err = s.change(ctx, now, "moment.added", func(c *Change) error {
		id, err = c.addMoment(im, *e.People, e.Origin)
		return err
	})
	return id, change, err
}

func (c *Change) addMoment(im image, people []int64, origin string) (int64, error) {
	im["origin"], im["created_at"], im["updated_at"] = origin, c.now.Unix(), c.now.Unix()
	id, err := c.insert("moments", im)
	if err != nil {
		return 0, err
	}
	return id, c.setMomentPeople(id, people)
}

func (c *Change) setMomentPeople(id int64, people []int64) error {
	if len(people) == 0 || len(people) > 200 {
		return invalid("a moment is with someone: name between 1 and 200 people")
	}
	was, err := c.ids("SELECT person_id FROM moment_people WHERE moment_id = ?", id)
	if err != nil {
		return err
	}
	var names []string
	for i, p := range people {
		name, err := c.see(p)
		if errors.Is(err, ErrNotFound) {
			return invalid("there is no person %d", p)
		} else if err != nil {
			return err
		}
		if slices.Contains(people[:i], p) {
			continue
		}
		names = append(names, name)
		if !slices.Contains(was, p) {
			if _, err := c.insert("moment_people", image{"moment_id": id, "person_id": p}); err != nil {
				return err
			}
		}
	}
	c.label = strings.Join(names, ", ")
	for _, p := range was {
		if !slices.Contains(people, p) {
			if err := c.removeWhere("moment_people", "moment_id = ? AND person_id = ?", id, p); err != nil {
				return err
			}
		}
	}
	return nil
}

// visibleMoment leaves out, for an outsider, the moments that are private or with someone who is.
func visibleMoment(ctx context.Context) string {
	if !Outside(ctx) {
		return ""
	}
	return ` AND m.private = 0 AND NOT EXISTS (SELECT 1 FROM moment_people h JOIN people hp ON hp.id = h.person_id WHERE h.moment_id = m.id AND hp.private = 1)`
}

func (c *Change) seeMoment(id int64) error {
	var names sql.NullString
	// #nosec G202 -- visible is one of two fixed texts
	err := c.tx.QueryRowContext(c.ctx, `SELECT (SELECT group_concat(name, ', ') FROM (SELECT p.name FROM moment_people x JOIN people p ON p.id = x.person_id WHERE x.moment_id = m.id ORDER BY x.id))
		FROM moments m WHERE m.id = ?`+visibleMoment(c.ctx), id).Scan(&names)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	c.label = names.String
	return err
}

// EditMoment changes a moment.
func (s *Store) EditMoment(ctx context.Context, id int64, e MomentEdit, now time.Time) (int64, error) {
	im, err := s.momentColumns(ctx, e)
	if err != nil {
		return 0, err
	}
	return s.change(ctx, now, "moment.changed", func(c *Change) error {
		if err := c.seeMoment(id); err != nil {
			return err
		}
		if err := c.update("moments", id, im); err != nil || e.People == nil {
			return err
		}
		return c.setMomentPeople(id, *e.People)
	})
}

// RemoveMoment deletes a moment.
func (s *Store) RemoveMoment(ctx context.Context, id int64, now time.Time) (int64, error) {
	return s.change(ctx, now, "moment.removed", func(c *Change) error {
		if err := c.seeMoment(id); err != nil {
			return err
		}
		if err := c.removeWhere("moment_people", "moment_id = ?", id); err != nil {
			return err
		}
		return c.remove("moments", id)
	})
}

// MomentFilter says which moments to read.
type MomentFilter struct {
	Person   int64
	ID       int64
	From, To string // days, both in it
	// Before reads the next page: "day/id" of the last one read.
	Before string
	Most   int
}

// Moments lists moments, latest first, and the Before of the next page, "" when there is none.
func (s *Store) Moments(ctx context.Context, f MomentFilter) (all []Moment, next string, err error) {
	all = []Moment{}
	if f.Most <= 0 || f.Most > 500 {
		f.Most = 50
	}
	where := visibleMoment(ctx)
	var args []any
	and := func(sql string, a ...any) { where, args = where+" AND "+sql, append(args, a...) }
	if f.Person != 0 {
		and("m.id IN (SELECT moment_id FROM moment_people WHERE person_id = ?)", f.Person)
	}
	if f.ID != 0 {
		and("m.id = ?", f.ID)
	}
	if f.From != "" {
		and("m.day >= ?", f.From)
	}
	if f.To != "" {
		and("m.day <= ?", f.To)
	}
	if on, id, ok := strings.Cut(f.Before, "/"); ok {
		and("(m.day, m.id) < (?, CAST(? AS INTEGER))", on, id)
	}
	args = append(args, f.Most+1)
	err = each(ctx, s.rd, `SELECT m.id, m.kind, m.day, m.time, m.text, m.place, m.private, m.origin,
		(SELECT json_group_array(json_object('id', id, 'name', name, 'photo', photo, 'hue', hue)) FROM
			(SELECT p.id, p.name, p.photo, p.hue FROM moment_people x JOIN people p ON p.id = x.person_id WHERE x.moment_id = m.id ORDER BY x.id))
		FROM moments m WHERE 1 = 1`+where+" ORDER BY m.day DESC, m.id DESC LIMIT ?", args, func(scan func(...any) error) error {
		var m Moment
		var with string
		if err := scan(&m.ID, &m.Kind, &m.Day, &m.Time, &m.Text, &m.Place, &m.Private, &m.Origin, &with); err != nil {
			return err
		}
		all = append(all, m)
		return json.Unmarshal([]byte(with), &all[len(all)-1].With)
	})
	if err == nil && len(all) > f.Most {
		all = all[:f.Most]
		last := all[f.Most-1]
		next = last.Day + "/" + itoa(last.ID)
	}
	return all, next, err
}

// MomentByID reads one.
func (s *Store) MomentByID(ctx context.Context, id int64) (*Moment, error) {
	all, _, err := s.Moments(ctx, MomentFilter{ID: id})
	if err == nil && len(all) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &all[0], nil
}

// Months counts someone's moments that count, month by month: "2026-12" to how many.
func (s *Store) Months(ctx context.Context, person int64, from string) (map[string]int, error) {
	silent, err := s.silentKinds(ctx)
	if err != nil {
		return nil, err
	}
	all := map[string]int{}
	return all, each(ctx, s.rd, `SELECT substr(m.day, 1, 7), count(*) FROM moments m JOIN moment_people x ON x.moment_id = m.id
		WHERE x.person_id = ? AND m.day >= ? AND m.kind NOT IN (SELECT value FROM json_each(?))`+visibleMoment(ctx)+" GROUP BY 1", []any{person, from, silent}, func(scan func(...any) error) error {
		var month string
		var n int
		err := scan(&month, &n)
		all[month] = n
		return err
	})
}
