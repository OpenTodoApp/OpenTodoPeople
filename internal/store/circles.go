package store

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
)

// Circle is a group of people, with how often the owner would like to hear from them.
type Circle struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Hue    string `json:"hue"`
	Rhythm int    `json:"rhythm"` // days; 0 is none
	People int    `json:"people"`
}

// CircleEdit changes what is set.
type CircleEdit struct {
	Name     *string `json:"name"`
	Hue      *string `json:"hue"`
	Rhythm   *int    `json:"rhythm"`
	Position *int    `json:"position"`
}

func (e CircleEdit) columns() (image, error) {
	im := image{}
	if e.Name != nil {
		n, err := line("The name", *e.Name)
		if err != nil {
			return nil, err
		}
		if n == "" {
			return nil, invalid("a circle needs a name")
		}
		im["name"] = n
	}
	if e.Hue != nil {
		if !slices.Contains(Hues, *e.Hue) {
			return nil, invalid("the colour is one of %s", strings.Join(Hues, ", "))
		}
		im["hue"] = *e.Hue
	}
	if e.Rhythm != nil {
		if *e.Rhythm < 0 || *e.Rhythm > MaxRhythm {
			return nil, invalid("a rhythm is a number of days, at most %d; 0 is none", MaxRhythm)
		}
		im["rhythm"] = *e.Rhythm
	}
	return im, nil
}

// Circles lists them, in the owner's order.
func (s *Store) Circles(ctx context.Context) ([]Circle, error) {
	all := []Circle{}
	return all, each(ctx, s.rd, `SELECT c.id, c.name, c.hue, c.rhythm, (SELECT count(*) FROM circle_people x JOIN people p ON p.id = x.person_id
		WHERE x.circle_id = c.id AND p.archived = 0`+visible(ctx, "p")+`) FROM circles c ORDER BY c.position, c.id`, nil, func(scan func(...any) error) error {
		var c Circle
		err := scan(&c.ID, &c.Name, &c.Hue, &c.Rhythm, &c.People)
		all = append(all, c)
		return err
	})
}

func unique(err error, format string, a ...any) error {
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return invalid(format, a...)
	}
	return err
}

// AddCircle makes a circle, after the others.
func (s *Store) AddCircle(ctx context.Context, e CircleEdit, now time.Time) (id, change int64, err error) {
	if e.Name == nil {
		e.Name = new(string)
	}
	im, err := e.columns()
	if err != nil {
		return 0, 0, err
	}
	change, err = s.change(ctx, now, "circle.added", func(c *Change) error {
		c.label = im["name"].(string)
		var position int
		if err := c.tx.QueryRowContext(ctx, "SELECT coalesce(max(position), -1) + 1 FROM circles").Scan(&position); err != nil {
			return err
		}
		im["position"] = position
		id, err = c.insert("circles", im)
		return unique(err, "there is already a circle with this name")
	})
	return id, change, err
}

// EditCircle changes a circle.
func (s *Store) EditCircle(ctx context.Context, id int64, e CircleEdit, now time.Time) (int64, error) {
	im, err := e.columns()
	if err != nil {
		return 0, err
	}
	return s.change(ctx, now, "circle.changed", func(c *Change) error {
		before, err := c.row("circles", id)
		if err != nil {
			return err
		}
		c.label, _ = before["name"].(string)
		if err := unique(c.update("circles", id, im), "there is already a circle with this name"); err != nil || e.Position == nil {
			return err
		}
		return c.move("circles", id, *e.Position)
	})
}

// move puts a row at a place among the others.
func (c *Change) move(table string, id int64, to int) error {
	ids, err := c.ids("SELECT id FROM " + table + " ORDER BY position, id") // #nosec G202
	if err != nil {
		return err
	}
	ids = slices.DeleteFunc(ids, func(i int64) bool { return i == id })
	ids = slices.Insert(ids, max(0, min(to, len(ids))), id)
	for i, row := range ids {
		if err := c.update(table, row, image{"position": i}); err != nil {
			return err
		}
	}
	return nil
}

// RemoveCircle deletes a circle. Its people stay.
func (s *Store) RemoveCircle(ctx context.Context, id int64, now time.Time) (int64, error) {
	return s.change(ctx, now, "circle.removed", func(c *Change) error {
		before, err := c.row("circles", id)
		if err != nil {
			return err
		}
		c.label, _ = before["name"].(string)
		if err := c.removeWhere("circle_people", "circle_id = ?", id); err != nil {
			return err
		}
		return c.remove("circles", id)
	})
}

func (c *Change) setCircles(person int64, circles []int64) error {
	was, err := c.ids("SELECT circle_id FROM circle_people WHERE person_id = ?", person)
	if err != nil {
		return err
	}
	for _, id := range was {
		if !slices.Contains(circles, id) {
			if err := c.removeWhere("circle_people", "person_id = ? AND circle_id = ?", person, id); err != nil {
				return err
			}
		}
	}
	for _, id := range circles {
		if slices.Contains(was, id) {
			continue
		}
		was = append(was, id)
		if _, err := c.row("circles", id); err != nil {
			return invalid("there is no circle %d", id)
		}
		if _, err := c.insert("circle_people", image{"circle_id": id, "person_id": person}); err != nil {
			return err
		}
	}
	return nil
}

// Many changes several people at once: into a circle, out of it, archived or not.
type Many struct {
	People   []int64 `json:"people"`
	Add      int64   `json:"addCircle"`
	Remove   int64   `json:"removeCircle"`
	Archived *bool   `json:"archived"`
	Starred  *bool   `json:"starred"`
	Delete   bool    `json:"delete"`
}

// ChangeMany does the same to several people, as one change.
func (s *Store) ChangeMany(ctx context.Context, m Many, now time.Time) (int64, error) {
	if len(m.People) == 0 || len(m.People) > 5000 {
		return 0, invalid("name the people: at most 5000 at once")
	}
	what := "people.changed"
	if m.Delete {
		what = "people.removed"
	}
	return s.change(ctx, now, what, func(c *Change) error {
		c.label = strconv.Itoa(len(m.People))
		for _, id := range m.People {
			if _, err := c.see(id); err != nil {
				return err
			}
			if m.Delete {
				if err := c.removePerson(id); err != nil {
					return err
				}
				continue
			}
			if m.Add != 0 || m.Remove != 0 {
				circles, err := c.ids("SELECT circle_id FROM circle_people WHERE person_id = ?", id)
				if err != nil {
					return err
				}
				circles = slices.DeleteFunc(circles, func(x int64) bool { return x == m.Remove })
				if m.Add != 0 && !slices.Contains(circles, m.Add) {
					circles = append(circles, m.Add)
				}
				if err := c.setCircles(id, circles); err != nil {
					return err
				}
			}
			if err := c.editPerson(id, PersonEdit{Archived: m.Archived, Starred: m.Starred}); err != nil {
				return err
			}
		}
		c.label = strconv.Itoa(len(m.People))
		return nil
	})
}

// Field is one of the owner's own.
type Field struct {
	ID      int64    `json:"id"`
	Name    string   `json:"name"`
	Kind    string   `json:"kind"` // text, number, date, yesno, choice, link
	Options []string `json:"options"`
}

// FieldEdit changes what is set. The kind is chosen once.
type FieldEdit struct {
	Name     *string   `json:"name"`
	Kind     string    `json:"kind"`
	Options  *[]string `json:"options"`
	Position *int      `json:"position"`
}

// FieldKinds are what a field can hold.
var FieldKinds = []string{"text", "number", "date", "yesno", "choice", "link"}

func (e FieldEdit) columns() (image, error) {
	im := image{}
	if e.Name != nil {
		n, err := line("The name", *e.Name)
		if err != nil {
			return nil, err
		}
		if n == "" {
			return nil, invalid("a field needs a name")
		}
		im["name"] = n
	}
	if e.Options != nil {
		kept := []string{}
		for _, o := range *e.Options {
			o, err := line("An option", o)
			if err != nil {
				return nil, err
			}
			if o != "" && !slices.Contains(kept, o) {
				kept = append(kept, o)
			}
		}
		if len(kept) > 100 {
			return nil, invalid("at most 100 options")
		}
		raw, _ := json.Marshal(kept)
		im["options"] = string(raw)
	}
	return im, nil
}

// Fields lists the owner's own fields.
func (s *Store) Fields(ctx context.Context) ([]Field, error) {
	all := []Field{}
	return all, each(ctx, s.rd, "SELECT id, name, kind, options FROM fields ORDER BY position, id", nil, func(scan func(...any) error) error {
		var f Field
		var options string
		if err := scan(&f.ID, &f.Name, &f.Kind, &options); err != nil {
			return err
		}
		all = append(all, f)
		return json.Unmarshal([]byte(options), &all[len(all)-1].Options)
	})
}

// AddField makes a field.
func (s *Store) AddField(ctx context.Context, e FieldEdit, now time.Time) (id, change int64, err error) {
	if e.Name == nil {
		e.Name = new(string)
	}
	im, err := e.columns()
	if err != nil {
		return 0, 0, err
	}
	if !slices.Contains(FieldKinds, e.Kind) {
		return 0, 0, invalid("a field is one of %s", strings.Join(FieldKinds, ", "))
	}
	im["kind"] = e.Kind
	change, err = s.change(ctx, now, "field.added", func(c *Change) error {
		c.label = im["name"].(string)
		var position int
		if err := c.tx.QueryRowContext(ctx, "SELECT coalesce(max(position), -1) + 1 FROM fields").Scan(&position); err != nil {
			return err
		}
		im["position"] = position
		id, err = c.insert("fields", im)
		return unique(err, "there is already a field with this name")
	})
	return id, change, err
}

// EditField changes a field.
func (s *Store) EditField(ctx context.Context, id int64, e FieldEdit, now time.Time) (int64, error) {
	im, err := e.columns()
	if err != nil {
		return 0, err
	}
	return s.change(ctx, now, "field.changed", func(c *Change) error {
		before, err := c.row("fields", id)
		if err != nil {
			return err
		}
		c.label, _ = before["name"].(string)
		if err := unique(c.update("fields", id, im), "there is already a field with this name"); err != nil || e.Position == nil {
			return err
		}
		return c.move("fields", id, *e.Position)
	})
}

// RemoveField deletes a field and what everyone had in it.
func (s *Store) RemoveField(ctx context.Context, id int64, now time.Time) (int64, error) {
	return s.change(ctx, now, "field.removed", func(c *Change) error {
		before, err := c.row("fields", id)
		if err != nil {
			return err
		}
		c.label, _ = before["name"].(string)
		if err := c.removeWhere("field_values", "field_id = ?", id); err != nil {
			return err
		}
		return c.remove("fields", id)
	})
}

// setFields writes the values given; "" removes one, and the fields not named stay.
func (c *Change) setFields(person int64, values map[int64]string) error {
	for field, v := range values {
		f, err := c.row("fields", field)
		if err != nil {
			return invalid("there is no field %d", field)
		}
		name, _ := f["name"].(string)
		if v, err = line(name, v); err != nil {
			return err
		}
		if v != "" {
			switch f["kind"] {
			case "number":
				if _, err := strconv.ParseFloat(v, 64); err != nil {
					return invalid("%s is a number", name)
				}
			case "date":
				if !day.Partial(v) {
					return invalid("%s is a day, a month or a year: 2019-06-30", name)
				}
			case "yesno":
				if v != "yes" && v != "no" {
					return invalid("%s is yes or no", name)
				}
			case "link":
				if !webAddress(v) {
					return invalid("%s is a web address, with https://", name)
				}
			case "choice":
				options, _ := f["options"].(string)
				var all []string
				if err := json.Unmarshal([]byte(options), &all); err != nil {
					return err
				}
				if !slices.Contains(all, v) {
					return invalid("%s is one of: %s", name, strings.Join(all, ", "))
				}
			}
		}
		ids, err := c.ids("SELECT id FROM field_values WHERE field_id = ? AND person_id = ?", field, person)
		if err != nil {
			return err
		}
		switch {
		case v == "" && len(ids) > 0:
			err = c.remove("field_values", ids[0])
		case v != "" && len(ids) > 0:
			err = c.update("field_values", ids[0], image{"value": v})
		case v != "":
			_, err = c.insert("field_values", image{"field_id": field, "person_id": person, "value": v})
		}
		if err != nil {
			return err
		}
	}
	return nil
}
