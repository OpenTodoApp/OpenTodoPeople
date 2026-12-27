package store

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
)

// Date is a day of the year to remember of someone.
type Date struct {
	ID     int64  `json:"id"`
	Person int64  `json:"person"`
	Kind   string `json:"kind"` // birthday, anniversary, other
	Label  string `json:"label,omitempty"`
	Month  int    `json:"month"`
	Day    int    `json:"day"`
	Year   int    `json:"year,omitempty"`
	// Before is how many days before to say so: null as in Settings, -1 never.
	Before *int `json:"before"`
}

// DateEdit changes what is set of a date.
type DateEdit struct {
	Kind   *string `json:"kind"`
	Label  *string `json:"label"`
	On     *string `json:"on"`     // YYYY-MM-DD, or --MM-DD without a year
	Before *int    `json:"before"` // -2 as in Settings
}

// ParseOn reads YYYY-MM-DD, or --MM-DD when the year is not known.
func ParseOn(s string) (year, month, d int, err error) {
	s = strings.TrimSpace(s)
	rest, noYear := strings.CutPrefix(s, "--")
	if noYear && len(rest) == 4 {
		rest = rest[:2] + "-" + rest[2:] // --0412, as some cards write it
	}
	parts := strings.Split(rest, "-")
	if noYear {
		parts = append([]string{"0"}, parts...)
	}
	if len(parts) == 3 {
		y, e1 := strconv.Atoi(parts[0])
		m, e2 := strconv.Atoi(parts[1])
		dd, e3 := strconv.Atoi(parts[2])
		if e1 == nil && e2 == nil && e3 == nil && (noYear || y > 0) && day.Exists(y, m, dd) {
			return y, m, dd, nil
		}
	}
	return 0, 0, 0, invalid("a date is written 1986-04-12, or --04-12 without its year")
}

// On writes a date as ParseOn reads it.
func (d Date) On() string {
	if d.Year == 0 {
		return fmt.Sprintf("--%02d-%02d", d.Month, d.Day)
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

func (e DateEdit) columns() (image, error) {
	im := image{}
	if e.Kind != nil {
		if !slices.Contains([]string{"birthday", "anniversary", "other"}, *e.Kind) {
			return nil, invalid("a date is a birthday, an anniversary or other")
		}
		im["kind"] = *e.Kind
	}
	if e.Label != nil {
		l, err := line("The label", *e.Label)
		if err != nil {
			return nil, err
		}
		im["label"] = l
	}
	if e.On != nil {
		y, m, d, err := ParseOn(*e.On)
		if err != nil {
			return nil, err
		}
		im["year"], im["month"], im["day"] = y, m, d
	}
	if e.Before != nil {
		switch b := *e.Before; {
		case b == -2:
			im["before"] = nil
		case b < -1 || b > 90:
			return nil, invalid("before is a number of days, at most 90; -1 never, -2 as in Settings")
		default:
			im["before"] = b
		}
	}
	return im, nil
}

const dateColumns = "d.id, d.person_id, d.kind, d.label, d.month, d.day, d.year, d.before"

func scanDate(scan func(...any) error, more ...any) (Date, error) {
	var d Date
	err := scan(append([]any{&d.ID, &d.Person, &d.Kind, &d.Label, &d.Month, &d.Day, &d.Year, &d.Before}, more...)...)
	return d, err
}

func (s *Store) dates(ctx context.Context, person int64) ([]Date, error) {
	all := []Date{}
	return all, each(ctx, s.rd, "SELECT "+dateColumns+` FROM dates d JOIN people p ON p.id = d.person_id
		WHERE (?1 = 0 OR d.person_id = ?1)`+visible(ctx, "p")+" ORDER BY d.kind = 'birthday' DESC, d.month, d.day", []any{person}, func(scan func(...any) error) error {
		d, err := scanDate(scan)
		all = append(all, d)
		return err
	})
}

// AddDate adds a day to remember.
func (s *Store) AddDate(ctx context.Context, person int64, e DateEdit, now time.Time) (id, change int64, err error) {
	if e.Kind == nil {
		e.Kind = new("other")
	}
	if e.On == nil {
		e.On = new(string)
	}
	im, err := e.columns()
	if err != nil {
		return 0, 0, err
	}
	im["person_id"] = person
	change, err = s.change(ctx, now, "date.added", func(c *Change) error {
		if c.label, err = c.see(person); err != nil {
			return err
		}
		id, err = c.insert("dates", im)
		return err
	})
	return id, change, err
}

func (c *Change) ofPerson(table string, id int64) error {
	row, err := c.row(table, id)
	if err != nil {
		return err
	}
	if p, _ := whole(row["private"]); p == 1 && Outside(c.ctx) {
		return ErrNotFound
	}
	c.label, err = c.see(row["person_id"].(int64))
	return err
}

// EditDate changes a day to remember.
func (s *Store) EditDate(ctx context.Context, id int64, e DateEdit, now time.Time) (int64, error) {
	im, err := e.columns()
	if err != nil {
		return 0, err
	}
	return s.change(ctx, now, "date.changed", func(c *Change) error {
		if err := c.ofPerson("dates", id); err != nil {
			return err
		}
		return c.update("dates", id, im)
	})
}

// RemoveDate removes a day to remember.
func (s *Store) RemoveDate(ctx context.Context, id int64, now time.Time) (int64, error) {
	return s.change(ctx, now, "date.removed", func(c *Change) error {
		if err := c.ofPerson("dates", id); err != nil {
			return err
		}
		return c.remove("dates", id)
	})
}

func (c *Change) setBirthday(person int64, on string) error {
	ids, err := c.ids("SELECT id FROM dates WHERE person_id = ? AND kind = 'birthday' ORDER BY id", person)
	if err != nil {
		return err
	}
	if on == "" {
		for _, id := range ids {
			if err := c.remove("dates", id); err != nil {
				return err
			}
		}
		return nil
	}
	im, err := DateEdit{On: &on}.columns()
	if err != nil {
		return err
	}
	if len(ids) > 0 {
		return c.update("dates", ids[0], im)
	}
	im["person_id"], im["kind"] = person, "birthday"
	_, err = c.insert("dates", im)
	return err
}

// Coming is a date with the next day it comes round.
type Coming struct {
	Date
	Name  string `json:"name"`
	Photo string `json:"photo,omitempty"`
	Hue   string `json:"hue"`
	Next  string `json:"next"`
	// Turns is how many years it will be; 0 when the year is not known.
	Turns int `json:"turns,omitempty"`
	// Died says that the person has.
	Died bool `json:"died,omitempty"`
}

// ComingDates lists the days to remember within some days from today, soonest first. The dates of those who died come
// only with within a year's length or when asked in their own before.
func (s *Store) ComingDates(ctx context.Context, today string, within int) ([]Coming, error) {
	all, err := s.coming(ctx, today)
	if err != nil {
		return nil, err
	}
	end := day.Add(today, within)
	return slices.DeleteFunc(all, func(c Coming) bool { return c.Next > end }), nil
}

// DueDates lists the days to remember that it is time to speak of: as many days before as each says, or as the setting.
func (s *Store) DueDates(ctx context.Context, today string, before int) ([]Coming, error) {
	all, err := s.coming(ctx, today)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(all, func(c Coming) bool {
		b := before
		if c.Before != nil {
			b = *c.Before
		} else if c.Died {
			return true // only when asked for
		}
		return b < 0 || c.Next > day.Add(today, b)
	}), nil
}

func (s *Store) coming(ctx context.Context, today string) ([]Coming, error) {
	all := []Coming{}
	err := each(ctx, s.rd, "SELECT "+dateColumns+`, p.name, p.photo, p.hue, p.died_on != '' FROM dates d JOIN people p ON p.id = d.person_id
		WHERE p.archived = 0`+visible(ctx, "p"), nil, func(scan func(...any) error) error {
		var c Coming
		var err error
		c.Date, err = scanDate(scan, &c.Name, &c.Photo, &c.Hue, &c.Died)
		c.Next = day.Next(c.Month, c.Day, today)
		if c.Year > 0 {
			c.Turns = day.Year(c.Next) - c.Year
		}
		all = append(all, c)
		return err
	})
	slices.SortFunc(all, func(a, b Coming) int { return cmp.Or(cmp.Compare(a.Next, b.Next), cmp.Compare(a.Name, b.Name)) })
	return all, err
}

// DateUntasked says that the task could not be made after all.
func (s *Store) DateUntasked(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE dates SET otd_year = 0 WHERE id = ?", id)
	return err
}

// DateTasked notes that OpenTodo has a task about a date for a year, and says whether it had none.
func (s *Store) DateTasked(ctx context.Context, id int64, year int) (bool, error) {
	res, err := s.db.ExecContext(ctx, "UPDATE dates SET otd_year = ?2 WHERE id = ?1 AND otd_year < ?2", id, year)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
