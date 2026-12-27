package store

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
)

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// Note is one thing about someone: to remember, to speak of next time, a promise, a gift.
type Note struct {
	ID     int64  `json:"id"`
	Person int64  `json:"person"`
	Name   string `json:"name"` // the person's
	Kind   string `json:"kind"` // remember, next, promise, gift
	Text   string `json:"text"`
	URL    string `json:"url,omitempty"`
	// Topic is the owner's word for something to remember, or the occasion of a gift.
	Topic string `json:"topic,omitempty"`
	// Who promised, or gives: me or them.
	Who     string     `json:"who"`
	Day     string     `json:"day,omitempty"`
	Done    *time.Time `json:"done"`
	Private bool       `json:"private,omitempty"`
	Task    string     `json:"task,omitempty"` // its task in OpenTodo
	Created time.Time  `json:"created"`
}

// NoteEdit changes what is set of a note.
type NoteEdit struct {
	Kind    *string `json:"kind"`
	Text    *string `json:"text"`
	URL     *string `json:"url"`
	Topic   *string `json:"topic"`
	Who     *string `json:"who"`
	Day     *string `json:"day"`
	Done    *bool   `json:"done"`
	Private *bool   `json:"private"`
}

// NoteKinds are what a note can be.
var NoteKinds = []string{"remember", "next", "promise", "gift"}

func (e NoteEdit) columns(ctx context.Context, now time.Time) (image, error) {
	im := image{}
	if e.Kind != nil {
		if !slices.Contains(NoteKinds, *e.Kind) {
			return nil, invalid("a note is one of %s", strings.Join(NoteKinds, ", "))
		}
		im["kind"] = *e.Kind
	}
	if e.Text != nil {
		t, err := body("The text", *e.Text)
		if err != nil {
			return nil, err
		}
		if t == "" {
			return nil, invalid("a note needs a text")
		}
		im["text"] = t
	}
	if e.URL != nil {
		if *e.URL != "" && (!webAddress(*e.URL) || len(*e.URL) > 2000) {
			return nil, invalid("url is a web address, with https://")
		}
		im["url"] = *e.URL
	}
	if e.Topic != nil {
		t, err := line("The topic", *e.Topic)
		if err != nil {
			return nil, err
		}
		im["topic"] = t
	}
	if e.Who != nil {
		if *e.Who != "me" && *e.Who != "them" {
			return nil, invalid("who is me or them")
		}
		im["who"] = *e.Who
	}
	if e.Day != nil {
		if *e.Day != "" && !day.Valid(*e.Day) {
			return nil, invalid("the day is written 2026-12-27")
		}
		im["day"] = *e.Day
	}
	if e.Done != nil {
		im["done_at"] = int64(0)
		if *e.Done {
			im["done_at"] = now.Unix()
		}
	}
	if e.Private != nil {
		if Outside(ctx) {
			return nil, invalid("only the app says what is private")
		}
		im["private"] = *e.Private
	}
	return im, nil
}

// AddNote adds a note about someone.
func (s *Store) AddNote(ctx context.Context, person int64, e NoteEdit, now time.Time) (id, change int64, err error) {
	change, err = s.change(ctx, now, "note.added", func(c *Change) error {
		id, err = c.addNote(person, e)
		return err
	})
	return id, change, err
}

func (c *Change) addNote(person int64, e NoteEdit) (int64, error) {
	if e.Kind == nil {
		e.Kind = new("remember")
	}
	if e.Text == nil {
		e.Text = new(string)
	}
	im, err := e.columns(c.ctx, c.now)
	if err != nil {
		return 0, err
	}
	if c.label, err = c.see(person); err != nil {
		return 0, err
	}
	c.what = *e.Kind + ".added"
	im["person_id"], im["created_at"], im["updated_at"] = person, c.now.Unix(), c.now.Unix()
	return c.insert("notes", im)
}

// EditNote changes a note.
func (s *Store) EditNote(ctx context.Context, id int64, e NoteEdit, now time.Time) (int64, error) {
	im, err := e.columns(ctx, now)
	if err != nil {
		return 0, err
	}
	return s.change(ctx, now, "note.changed", func(c *Change) error {
		if err := c.ofPerson("notes", id); err != nil {
			return err
		}
		was, err := c.row("notes", id)
		if err != nil {
			return err
		}
		if done, _ := whole(was["done_at"]); e.Done != nil && *e.Done == (done > 0) {
			delete(im, "done_at") // done stays when it was
		}
		kind, _ := was["kind"].(string)
		c.what = kind + ".changed"
		if e.Done != nil && *e.Done {
			c.what = kind + ".done"
		}
		return c.update("notes", id, im)
	})
}

// RemoveNote deletes a note.
func (s *Store) RemoveNote(ctx context.Context, id int64, now time.Time) (int64, error) {
	return s.change(ctx, now, "note.removed", func(c *Change) error {
		if err := c.ofPerson("notes", id); err != nil {
			return err
		}
		return c.remove("notes", id)
	})
}

// NoteFilter says which notes to read.
type NoteFilter struct {
	Person, ID int64
	Kind       string
	Who        string
	// Done reads those done too.
	Done bool
}

// Notes lists notes: what has a day first, by day, then the newest.
func (s *Store) Notes(ctx context.Context, f NoteFilter) ([]Note, error) {
	all := []Note{}
	return all, each(ctx, s.rd, `SELECT n.id, n.person_id, p.name, n.kind, n.text, n.url, n.topic, n.who, n.day, n.done_at, n.private, n.task, n.created_at
		FROM notes n JOIN people p ON p.id = n.person_id
		WHERE (?1 = 0 OR n.person_id = ?1) AND (?2 = '' OR n.kind = ?2) AND (?3 = '' OR n.who = ?3) AND (?4 OR n.done_at = 0) AND (?5 = 0 OR n.id = ?5)`+
		visible(ctx, "n")+visible(ctx, "p")+" ORDER BY n.done_at > 0, n.day = '', n.day, n.id DESC", []any{f.Person, f.Kind, f.Who, f.Done, f.ID}, func(scan func(...any) error) error {
		var n Note
		var done, created int64
		if err := scan(&n.ID, &n.Person, &n.Name, &n.Kind, &n.Text, &n.URL, &n.Topic, &n.Who, &n.Day, &done, &n.Private, &n.Task, &created); err != nil {
			return err
		}
		if done > 0 {
			n.Done = new(time.Unix(done, 0).UTC())
		}
		n.Created = time.Unix(created, 0).UTC()
		all = append(all, n)
		return nil
	})
}

// NoteByID reads one.
func (s *Store) NoteByID(ctx context.Context, id int64) (*Note, error) {
	all, err := s.Notes(ctx, NoteFilter{ID: id, Done: true})
	if err == nil && len(all) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &all[0], nil
}

// SetNoteTask notes the task OpenTodo has for a promise.
func (s *Store) SetNoteTask(ctx context.Context, id int64, task string) error {
	return one(s.db.ExecContext(ctx, "UPDATE notes SET task = ? WHERE id = ?", task, id))
}
