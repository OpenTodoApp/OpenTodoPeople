package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// Calendar is one read from an address, which is kept with the secrets: it often opens it to whoever has it.
type Calendar struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Login   string    `json:"login,omitempty"` // of its account (CalDAV): one that can be written in
	Checked time.Time `json:"checked,omitzero"`
	Problem string    `json:"problem,omitempty"`
}

func when(unix int64) time.Time {
	if unix == 0 {
		return time.Time{}
	}
	return time.Unix(unix, 0).UTC()
}

// Calendars lists them.
func (s *Store) Calendars(ctx context.Context) ([]Calendar, error) {
	all := []Calendar{}
	return all, each(ctx, s.rd, "SELECT id, name, login, checked_at, problem FROM calendars ORDER BY rowid", nil, func(scan func(...any) error) error {
		var c Calendar
		var at int64
		err := scan(&c.ID, &c.Name, &c.Login, &at, &c.Problem)
		c.Checked = when(at)
		all = append(all, c)
		return err
	})
}

// AddCalendar adds one and keeps its address with the secrets, and the password when it is of an account (CalDAV).
func (s *Store) AddCalendar(ctx context.Context, name, address, login, password string) (string, error) {
	name, err := line("The name", name)
	if err != nil {
		return "", err
	}
	id := NewID()
	if err := s.SetLinkSecret("calendar/"+id, address); err != nil {
		return "", err
	}
	if login != "" {
		if err := s.SetLinkSecret("calendar-password/"+id, password); err != nil {
			return "", err
		}
	}
	_, err = s.db.ExecContext(ctx, "INSERT INTO calendars (id, name, login) VALUES (?, ?, ?)", id, name, login)
	return id, err
}

// CalendarChecked notes how reading one went.
func (s *Store) CalendarChecked(ctx context.Context, id, problem string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE calendars SET checked_at = ?, problem = ? WHERE id = ?", now.Unix(), clip(problem, maxLine), id)
	return err
}

// RemoveCalendar forgets one and its appointments. The moments kept from it stay.
func (s *Store) RemoveCalendar(ctx context.Context, id string) error {
	if err := one(s.db.ExecContext(ctx, "DELETE FROM calendars WHERE id = ?", id)); err != nil {
		return err
	}
	if err := s.ForgetEvents(ctx, id); err != nil {
		return err
	}
	return errors.Join(s.SetLinkSecret("calendar/"+id, ""), s.SetLinkSecret("calendar-password/"+id, ""))
}

// Book is an address book elsewhere, read from and never written to.
type Book struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	URL     string            `json:"url"`
	Login   string            `json:"login"`
	Checked time.Time         `json:"checked,omitzero"`
	Problem string            `json:"problem,omitempty"`
	Cards   map[string]string `json:"-"` // each card's address and the version read
	// Choose says that only the cards the owner chose are read: Chosen, by their address.
	Choose bool     `json:"choose"`
	Chosen []string `json:"-"`
	// Count is how many were chosen.
	Count int `json:"chosen"`
}

// Books lists them.
func (s *Store) Books(ctx context.Context) ([]Book, error) {
	all := []Book{}
	return all, each(ctx, s.rd, "SELECT id, name, url, login, checked_at, problem, cards, choose, chosen FROM books ORDER BY rowid", nil, func(scan func(...any) error) error {
		var b Book
		var at int64
		var cards, chosen string
		if err := scan(&b.ID, &b.Name, &b.URL, &b.Login, &at, &b.Problem, &cards, &b.Choose, &chosen); err != nil {
			return err
		}
		b.Checked = when(at)
		if err := errors.Join(json.Unmarshal([]byte(cards), &b.Cards), json.Unmarshal([]byte(chosen), &b.Chosen)); err != nil {
			return err
		}
		b.Count = len(b.Chosen)
		all = append(all, b)
		return nil
	})
}

// AddBook adds one and keeps its password with the secrets.
func (s *Store) AddBook(ctx context.Context, b Book, password string) (string, error) {
	id := NewID()
	if err := s.SetLinkSecret("book/"+id, password); err != nil {
		return "", err
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO books (id, name, url, login, choose) VALUES (?, ?, ?, ?, ?)", id, clip(b.Name, maxLine), b.URL, b.Login, b.Choose)
	return id, err
}

// BookChecked notes how reading one went; cards nil leaves them.
func (s *Store) BookChecked(ctx context.Context, id string, cards map[string]string, problem string, now time.Time) error {
	if cards == nil {
		_, err := s.db.ExecContext(ctx, "UPDATE books SET checked_at = ?, problem = ? WHERE id = ?", now.Unix(), clip(problem, maxLine), id)
		return err
	}
	raw, err := json.Marshal(cards)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE books SET checked_at = ?, problem = ?, cards = ? WHERE id = ?", now.Unix(), clip(problem, maxLine), string(raw), id)
	return err
}

// ChooseCards says which cards of an address book are read: all of them, or those at the addresses given.
func (s *Store) ChooseCards(ctx context.Context, id string, all bool, cards []string) error {
	raw, err := json.Marshal(orEmpty(cards))
	if err != nil {
		return err
	}
	return one(s.db.ExecContext(ctx, "UPDATE books SET choose = ?, chosen = ? WHERE id = ?", !all, string(raw), id))
}

// RemoveBook forgets one. The people read from it stay.
func (s *Store) RemoveBook(ctx context.Context, id string) error {
	if err := one(s.db.ExecContext(ctx, "DELETE FROM books WHERE id = ?", id)); err != nil {
		return err
	}
	return s.SetLinkSecret("book/"+id, "")
}

// Hook is an address told when something changes.
type Hook struct {
	ID       string    `json:"id"`
	URL      string    `json:"url"`
	Created  time.Time `json:"created"`
	Told     time.Time `json:"told,omitzero"`
	Problem  string    `json:"problem,omitempty"`
	Failures int       `json:"-"`
	// Last is the last change told.
	Last int64 `json:"-"`
}

// Hooks lists them.
func (s *Store) Hooks(ctx context.Context) ([]Hook, error) {
	all := []Hook{}
	return all, each(ctx, s.rd, "SELECT id, url, created_at, told_at, problem, failures, last_change FROM hooks ORDER BY created_at, id", nil, func(scan func(...any) error) error {
		var h Hook
		var created, told int64
		err := scan(&h.ID, &h.URL, &created, &told, &h.Problem, &h.Failures, &h.Last)
		h.Created, h.Told = when(created), when(told)
		all = append(all, h)
		return err
	})
}

// AddHook adds one, told from now on, and returns the key that signs what it is told.
func (s *Store) AddHook(ctx context.Context, address string, now time.Time) (id, key string, err error) {
	last, err := s.LastChange(ctx)
	if err != nil {
		return "", "", err
	}
	id, key = NewID(), Secret()
	if err := s.SetLinkSecret("hook/"+id, key); err != nil {
		return "", "", err
	}
	_, err = s.db.ExecContext(ctx, "INSERT INTO hooks (id, url, created_at, last_change) VALUES (?, ?, ?, ?)", id, address, now.Unix(), last)
	return id, key, err
}

// HookTold notes how telling one went.
func (s *Store) HookTold(ctx context.Context, id string, last int64, problem string, now time.Time) error {
	if problem != "" {
		_, err := s.db.ExecContext(ctx, "UPDATE hooks SET problem = ?, failures = failures + 1, told_at = ? WHERE id = ?", clip(problem, maxLine), now.Unix(), id)
		return err
	}
	_, err := s.db.ExecContext(ctx, "UPDATE hooks SET problem = '', failures = 0, told_at = ?, last_change = ? WHERE id = ?", now.Unix(), last, id)
	return err
}

// RemoveHook forgets one.
func (s *Store) RemoveHook(ctx context.Context, id string) error {
	if err := one(s.db.ExecContext(ctx, "DELETE FROM hooks WHERE id = ?", id)); err != nil {
		return err
	}
	return s.SetLinkSecret("hook/"+id, "")
}

// Used is what the AI was asked in a month.
type Used struct {
	Month    string `json:"month"`
	Model    string `json:"model"`
	Requests int    `json:"requests"`
	In       int    `json:"in"`
	Out      int    `json:"out"`
}

// AddUsed counts one request to the AI.
func (s *Store) AddUsed(ctx context.Context, month, model string, in, out int) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO used VALUES (?, ?, 1, ?, ?) ON CONFLICT (month, model) DO UPDATE SET
		requests = requests + 1, tokens_in = tokens_in + excluded.tokens_in, tokens_out = tokens_out + excluded.tokens_out`, month, model, in, out)
	return err
}

// Used lists the months, latest first.
func (s *Store) Used(ctx context.Context) ([]Used, error) {
	all := []Used{}
	return all, each(ctx, s.rd, "SELECT month, model, requests, tokens_in, tokens_out FROM used ORDER BY month DESC, requests DESC LIMIT 60", nil, func(scan func(...any) error) error {
		var u Used
		err := scan(&u.Month, &u.Model, &u.Requests, &u.In, &u.Out)
		all = append(all, u)
		return err
	})
}
