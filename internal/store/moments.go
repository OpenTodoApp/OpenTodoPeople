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
	// Life says that it is something that changed in their life, and not a time they were in touch.
	Life   bool      `json:"life,omitempty"`
	Photos []Picture `json:"photos,omitempty"`
}

// Picture is a photo of a moment: Photo and Small are the same one, whole and small, at /api/v1/photos.
type Picture struct {
	ID     int64  `json:"id"`
	Photo  string `json:"photo"`
	Small  string `json:"small"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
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

// LifeKinds are what changes in someone's life. They are kept as moments, of which often only the year is known, and do
// not count as having been in touch.
var LifeKinds = []string{"home", "job", "study", "love", "child", "loss", "milestone"}

const lifeJSON = `["home","job","study","love","child","loss","milestone"]`

// IsLife says whether a kind of moment is one of someone's life.
func IsLife(kind string) bool { return slices.Contains(LifeKinds, kind) }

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
		if !day.Partial(*e.Day) {
			return nil, invalid("the day is written 2026-12-27; of something in someone's life, 2026-12 or 2026 will do")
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
	if err := c.checkDay(id); err != nil {
		return 0, err
	}
	return id, c.setMomentPeople(id, people)
}

// checkDay refuses a moment without its whole day, unless it is of someone's life.
func (c *Change) checkDay(id int64) error {
	var kind, on string
	if err := c.tx.QueryRowContext(c.ctx, "SELECT kind, day FROM moments WHERE id = ?", id).Scan(&kind, &on); err != nil {
		return err
	}
	if len(on) < 10 && !IsLife(kind) {
		return invalid("the day is written 2026-12-27")
	}
	return nil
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
	if err != nil {
		return err
	}
	c.label = names.String
	// Whatever changes of a moment is about those who are in it: it is private if one of them is, and goes with them.
	with, err := c.ids("SELECT person_id FROM moment_people WHERE moment_id = ?", id)
	for _, p := range with {
		c.people[p] = true
	}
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
		if err := c.update("moments", id, im); err != nil {
			return err
		}
		if err := c.checkDay(id); err != nil || e.People == nil {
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
		if err := c.removeWhere("moment_photos", "moment_id = ?", id); err != nil {
			return err
		}
		return c.remove("moments", id)
	})
}

// MostPhotos is how many photos a moment can have.
const MostPhotos = 20

// AddMomentPhoto gives a moment a photo, whole and small, both already made.
func (s *Store) AddMomentPhoto(ctx context.Context, moment int64, kind string, whole, small []byte, width, height int, now time.Time) (id, change int64, err error) {
	change, err = s.change(ctx, now, "moment.changed", func(c *Change) error {
		if err := c.lookAt(moment); err != nil {
			return err
		}
		has, err := c.ids("SELECT id FROM moment_photos WHERE moment_id = ?", moment)
		if err != nil {
			return err
		}
		if len(has) >= MostPhotos {
			return invalid("a moment has at most %d photos", MostPhotos)
		}
		id, err = c.photoOf(moment, kind, whole, small, width, height)
		return err
	})
	return id, change, err
}

func (c *Change) photoOf(moment int64, kind string, whole, small []byte, width, height int) (int64, error) {
	im := image{"moment_id": moment, "width": width, "height": height}
	var err error
	if im["photo"], err = c.keepPhoto(kind, whole); err != nil {
		return 0, err
	}
	if im["small"], err = c.keepPhoto(kind, small); err != nil {
		return 0, err
	}
	return c.insert("moment_photos", im)
}

// RemoveMomentPhoto takes a photo from the moment that has it.
func (s *Store) RemoveMomentPhoto(ctx context.Context, id int64, now time.Time) (int64, error) {
	return s.change(ctx, now, "moment.changed", func(c *Change) error {
		var moment int64
		if err := c.tx.QueryRowContext(ctx, "SELECT moment_id FROM moment_photos WHERE id = ?", id).Scan(&moment); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if err := c.lookAt(moment); err != nil {
			return err
		}
		return c.remove("moment_photos", id)
	})
}

// lookAt is seeMoment for a change of something of it whose own row does not say that the moment is private.
func (c *Change) lookAt(moment int64) error {
	if err := c.seeMoment(moment); err != nil {
		return err
	}
	return c.tx.QueryRowContext(c.ctx, "SELECT private FROM moments WHERE id = ?", moment).Scan(&c.private)
}

// MomentFilter says which moments to read.
type MomentFilter struct {
	Person   int64
	ID       int64
	From, To string // days, both in it
	Life     *bool  // only those of someone's life, or only the others
	Photos   bool   // only those with photos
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
	if f.Life != nil {
		and("(m.kind IN (SELECT value FROM json_each(?))) = ?", lifeJSON, *f.Life)
	}
	if f.Photos {
		and("EXISTS (SELECT 1 FROM moment_photos i WHERE i.moment_id = m.id)")
	}
	if on, id, ok := strings.Cut(f.Before, "/"); ok {
		and("(m.day, m.id) < (?, CAST(? AS INTEGER))", on, id)
	}
	args = append(args, f.Most+1)
	err = each(ctx, s.rd, `SELECT m.id, m.kind, m.day, m.time, m.text, m.place, m.private, m.origin,
		(SELECT json_group_array(json_object('id', id, 'name', name, 'photo', photo, 'hue', hue)) FROM
			(SELECT p.id, p.name, p.photo, p.hue FROM moment_people x JOIN people p ON p.id = x.person_id WHERE x.moment_id = m.id ORDER BY x.id)),
		(SELECT json_group_array(json_object('id', id, 'photo', photo, 'small', small, 'width', width, 'height', height)) FROM
			(SELECT * FROM moment_photos i WHERE i.moment_id = m.id ORDER BY i.id))
		FROM moments m WHERE 1 = 1`+where+" ORDER BY m.day DESC, m.id DESC LIMIT ?", args, func(scan func(...any) error) error {
		var m Moment
		var with, photos string
		if err := scan(&m.ID, &m.Kind, &m.Day, &m.Time, &m.Text, &m.Place, &m.Private, &m.Origin, &with, &photos); err != nil {
			return err
		}
		m.Life = IsLife(m.Kind)
		if err := errors.Join(json.Unmarshal([]byte(with), &m.With), json.Unmarshal([]byte(photos), &m.Photos)); err != nil {
			return err
		}
		all = append(all, m)
		return nil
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

// FirstMoment is the day of the first moment there is, "" when there is none.
func (s *Store) FirstMoment(ctx context.Context) (string, error) {
	var first string
	err := s.rd.QueryRowContext(ctx, "SELECT coalesce(min(m.day), '') FROM moments m WHERE 1 = 1"+visibleMoment(ctx)).Scan(&first) // #nosec G202 -- one of two fixed texts
	return first, err
}

// around is how many days before and after a day its memories are looked for: life is not that punctual.
const around = 3

// Memories are moments of these days in other years, those with a photo and nearest to the day first. What would hurt
// to be reminded of without having asked is left out: a loss, and whoever died, was archived or put aside for good.
func (s *Store) Memories(ctx context.Context, today string, most int) ([]Moment, error) {
	var days []string
	for i := -around; i <= around; i++ {
		days = append(days, day.Add(today, i)[5:])
	}
	raw, _ := json.Marshal(days)
	// #nosec G202 -- one of two fixed texts
	ids, err := func() (ids []int64, err error) {
		err = each(ctx, s.rd, `SELECT m.id FROM moments m WHERE length(m.day) = 10 AND substr(m.day, 6) IN (SELECT value FROM json_each(?1)) AND m.day < ?2
			AND m.kind != 'loss' AND (m.text != '' OR EXISTS (SELECT 1 FROM moment_photos WHERE moment_id = m.id))
			AND NOT EXISTS (SELECT 1 FROM moment_people y JOIN people q ON q.id = y.person_id WHERE y.moment_id = m.id AND (q.died_on != '' OR q.archived = 1 OR q.rest_until > ?3))`+
			visibleMoment(ctx)+`
			ORDER BY EXISTS (SELECT 1 FROM moment_photos WHERE moment_id = m.id) DESC,
				abs(julianday(substr(?2, 1, 4) || substr(m.day, 5)) - julianday(?2)), m.day DESC, m.id LIMIT ?4`,
			[]any{string(raw), day.Add(today, -180), day.Add(today, 3650), most}, func(scan func(...any) error) error {
				var id int64
				err := scan(&id)
				ids = append(ids, id)
				return err
			})
		return ids, err
	}()
	all := []Moment{}
	for _, id := range ids {
		m, err := s.MomentByID(ctx, id)
		if err != nil {
			return nil, err
		}
		all = append(all, *m)
	}
	slices.SortStableFunc(all, func(a, b Moment) int { return strings.Compare(b.Day, a.Day) })
	return all, err
}
