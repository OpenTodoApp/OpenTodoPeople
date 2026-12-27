package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
)

// Invalid is something that cannot be kept, said for whoever sent it.
type Invalid string

func (e Invalid) Error() string { return string(e) }

func invalid(format string, a ...any) error { return Invalid(fmt.Sprintf(format, a...)) }

// Person is someone the owner knows, as lists show them.
type Person struct {
	ID        int64    `json:"id"`
	UID       string   `json:"-"`
	Name      string   `json:"name"`
	Given     string   `json:"given,omitempty"`
	Family    string   `json:"family,omitempty"`
	Nickname  string   `json:"nickname,omitempty"`
	Pronouns  string   `json:"pronouns,omitempty"`
	Work      string   `json:"work,omitempty"`
	Role      string   `json:"role,omitempty"`
	Place     string   `json:"place,omitempty"`
	Timezone  string   `json:"timezone,omitempty"`
	About     string   `json:"about,omitempty"`
	HowMet    string   `json:"howMet,omitempty"`
	MetOn     string   `json:"metOn,omitempty"`
	Interests []string `json:"interests"`
	Hue       string   `json:"hue"`
	Photo     string   `json:"photo,omitempty"`
	Starred   bool     `json:"starred,omitempty"`
	// Private keeps someone in the app only: no AI, no token, no address book.
	Private  bool `json:"private,omitempty"`
	Archived bool `json:"archived,omitempty"`
	// DiedOn is a day, a month, a year, or "yes" when it is not known.
	DiedOn string `json:"diedOn,omitempty"`
	// Rhythm is the person's own, in days; null follows their circles, 0 is none.
	Rhythm *int `json:"rhythm"`
	// Every is the rhythm that counts: their own, or the shortest of their circles.
	Every     int       `json:"every"`
	RestUntil string    `json:"restUntil,omitempty"`
	Circles   []int64   `json:"circles"`
	Last      string    `json:"last,omitempty"`     // the day of the last moment that counts
	LastKind  string    `json:"lastKind,omitempty"` // and its kind
	Created   time.Time `json:"created"`
	Updated   time.Time `json:"updated"`
}

// Way is a way to reach someone.
type Way struct {
	Kind  string `json:"kind"` // email, phone, address, link, handle
	Label string `json:"label,omitempty"`
	Value string `json:"value"`
}

// Dossier is everything about someone but their moments, which are read a page at a time.
type Dossier struct {
	Person
	Ways   []Way            `json:"ways"`
	Fields map[int64]string `json:"fields"`
	Dates  []Date           `json:"dates"`
	Notes  []Note           `json:"notes"`
	Ties   []Tie            `json:"ties"`
}

// PersonEdit changes what is set of a person; the rest stays.
type PersonEdit struct {
	Name      *string           `json:"name"`
	Given     *string           `json:"given"`
	Family    *string           `json:"family"`
	Nickname  *string           `json:"nickname"`
	Pronouns  *string           `json:"pronouns"`
	Work      *string           `json:"work"`
	Role      *string           `json:"role"`
	Place     *string           `json:"place"`
	Timezone  *string           `json:"timezone"`
	About     *string           `json:"about"`
	HowMet    *string           `json:"howMet"`
	MetOn     *string           `json:"metOn"`
	Interests *[]string         `json:"interests"`
	Hue       *string           `json:"hue"`
	Photo     *string           `json:"-"`
	Starred   *bool             `json:"starred"`
	Private   *bool             `json:"private"`
	Archived  *bool             `json:"archived"`
	DiedOn    *string           `json:"diedOn"`
	Rhythm    *int              `json:"rhythm"` // -1 follows their circles
	RestUntil *string           `json:"restUntil"`
	Circles   *[]int64          `json:"circles"`
	Ways      *[]Way            `json:"ways"`
	Fields    *map[int64]string `json:"fields"`
	// Birthday sets the one they have: YYYY-MM-DD, --MM-DD without a year, or "" for none.
	Birthday *string `json:"birthday"`
}

// Hues are the colours of circles and of people without a photo.
var Hues = []string{"red", "orange", "yellow", "lime", "green", "teal", "cyan", "blue", "indigo", "violet", "pink", "slate"}

// Longest texts, in characters.
const (
	maxLine = 300
	maxText = 20_000
)

// MaxRhythm is the longest one: ten years.
const MaxRhythm = 3660

func line(what, s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > maxLine {
		return "", invalid("%s is too long: at most %d characters", what, maxLine)
	}
	return s, nil
}

func body(what, s string) (string, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	if utf8.RuneCountInString(s) > maxText {
		return "", invalid("%s is too long: at most %d characters", what, maxText)
	}
	return s, nil
}

func partial(what, s string) (string, error) {
	if s = strings.TrimSpace(s); s != "" && !day.Partial(s) {
		return "", invalid("%s is a day, a month or a year: 2019-06-30, 2019-06 or 2019", what)
	}
	return s, nil
}

func (e *PersonEdit) columns(ctx context.Context) (image, error) {
	im := image{}
	var errs []error
	set := func(col, what string, v *string, check func(string, string) (string, error)) {
		if v == nil {
			return
		}
		s, err := check(what, *v)
		errs = append(errs, err)
		im[col] = s
	}
	set("name", "The name", e.Name, line)
	set("given", "The first name", e.Given, line)
	set("family", "The family name", e.Family, line)
	set("nickname", "The nickname", e.Nickname, line)
	set("pronouns", "The pronouns", e.Pronouns, line)
	set("work", "The workplace", e.Work, line)
	set("role", "The role", e.Role, line)
	set("place", "The place", e.Place, line)
	set("about", "The text", e.About, body)
	set("how_met", "How you met", e.HowMet, body)
	set("met_on", "When you met", e.MetOn, partial)
	set("photo", "The photo", e.Photo, line)
	set("timezone", "The time zone", e.Timezone, func(_, s string) (string, error) {
		if _, err := time.LoadLocation(s); err != nil || s == "Local" {
			return "", invalid("there is no time zone %q: write it as Europe/Rome", s)
		}
		return s, nil
	})
	set("hue", "The colour", e.Hue, func(_, s string) (string, error) {
		if s != "" && !slices.Contains(Hues, s) {
			return "", invalid("the colour is one of %s", strings.Join(Hues, ", "))
		}
		return s, nil
	})
	set("died_on", "The day", e.DiedOn, func(what, s string) (string, error) {
		if s == "yes" {
			return s, nil
		}
		return partial(what, s)
	})
	set("rest_until", "The day", e.RestUntil, func(_, s string) (string, error) {
		if s != "" && !day.Valid(s) {
			return "", invalid("restUntil is a day: 2027-01-31")
		}
		return s, nil
	})
	if e.Name != nil && im["name"] == "" {
		errs = append(errs, invalid("a person needs a name"))
	}
	if e.Interests != nil {
		kept := []string{}
		for _, s := range *e.Interests {
			s, err := line("An interest", s)
			errs = append(errs, err)
			if s != "" && !slices.ContainsFunc(kept, func(k string) bool { return strings.EqualFold(k, s) }) {
				kept = append(kept, s)
			}
		}
		if len(kept) > 50 {
			errs = append(errs, invalid("at most 50 interests"))
		}
		raw, _ := json.Marshal(kept)
		im["interests"] = string(raw)
	}
	if e.Rhythm != nil {
		switch r := *e.Rhythm; {
		case r == -1:
			im["rhythm"] = nil
		case r < 0 || r > MaxRhythm:
			errs = append(errs, invalid("a rhythm is a number of days, at most %d; 0 is none, -1 follows the circles", MaxRhythm))
		default:
			im["rhythm"] = int64(r)
		}
	}
	for col, v := range map[string]*bool{"starred": e.Starred, "private": e.Private, "archived": e.Archived} {
		if v != nil {
			im[col] = *v
		}
	}
	if e.Private != nil && Outside(ctx) {
		errs = append(errs, invalid("only the app says who is private"))
	}
	return im, errors.Join(errs...)
}

// AddPerson adds someone and returns their id and the change.
func (s *Store) AddPerson(ctx context.Context, e PersonEdit, now time.Time) (id, change int64, err error) {
	change, err = s.change(ctx, now, "person.added", func(c *Change) error {
		id, err = c.addPerson(e, "")
		return err
	})
	return id, change, err
}

func (c *Change) addPerson(e PersonEdit, uid string) (int64, error) {
	if e.Name == nil {
		both := strings.TrimSpace(deref(e.Given) + " " + deref(e.Family))
		e.Name = &both
	}
	im, err := e.columns(c.ctx)
	if err != nil {
		return 0, err
	}
	if uid == "" {
		uid = NewID()
	}
	im["uid"], im["created_at"], im["updated_at"] = uid, c.now.Unix(), c.now.Unix()
	if im["hue"] == nil || im["hue"] == "" {
		im["hue"] = hueOf(*e.Name)
	}
	id, err := c.insert("people", im)
	if err != nil {
		return 0, err
	}
	c.label = *e.Name
	return id, c.parts(id, e)
}

func hueOf(name string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	return Hues[1+int(h.Sum32()%uint32(len(Hues)-1))] // #nosec G115 -- the length of a short fixed list
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// EditPerson changes someone.
func (s *Store) EditPerson(ctx context.Context, id int64, e PersonEdit, now time.Time) (int64, error) {
	return s.change(ctx, now, "person.changed", func(c *Change) error { return c.editPerson(id, e) })
}

func (c *Change) editPerson(id int64, e PersonEdit) error {
	name, err := c.see(id)
	if err != nil {
		return err
	}
	c.label = name
	im, err := e.columns(c.ctx)
	if err != nil {
		return err
	}
	if len(im) > 0 {
		if err := c.update("people", id, im); err != nil {
			return err
		}
	}
	return c.parts(id, e)
}

// see is a person's name, or ErrNotFound when whoever acts cannot see them.
func (c *Change) see(id int64) (name string, err error) {
	// #nosec G202 -- visible is one of two fixed texts
	err = c.tx.QueryRowContext(c.ctx, "SELECT p.name FROM people p WHERE p.id = ?"+visible(c.ctx, "p"), id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return name, err
}

func (c *Change) parts(id int64, e PersonEdit) error {
	if e.Circles != nil {
		if err := c.setCircles(id, *e.Circles); err != nil {
			return err
		}
	}
	if e.Ways != nil {
		if err := c.setWays(id, *e.Ways); err != nil {
			return err
		}
	}
	if e.Fields != nil {
		if err := c.setFields(id, *e.Fields); err != nil {
			return err
		}
	}
	if e.Birthday != nil {
		return c.setBirthday(id, *e.Birthday)
	}
	return nil
}

// Services are the messaging apps a handle can be opened in.
var Services = []string{"signal", "telegram", "whatsapp", "threema", "matrix", "messenger", "instagram", "mastodon", "bluesky", "discord", "linkedin"}

func cleanWay(w Way) (Way, error) {
	var err error
	if w.Label, err = line("The label", w.Label); err != nil {
		return w, err
	}
	if w.Kind == "address" {
		if w.Value, err = body("The address", w.Value); err != nil {
			return w, err
		}
		if utf8.RuneCountInString(w.Value) > 1000 {
			return w, invalid("the address is too long")
		}
	} else if w.Value, err = line("The value", w.Value); err != nil {
		return w, err
	}
	switch w.Kind {
	case "email":
		w.Value = strings.TrimPrefix(w.Value, "mailto:")
		if w.Value != "" && (!strings.Contains(w.Value, "@") || strings.ContainsAny(w.Value, " <>")) {
			return w, invalid("%q is not an email address", w.Value)
		}
	case "link":
		if w.Value != "" && !strings.Contains(w.Value, "://") {
			w.Value = "https://" + w.Value
		}
		if w.Value != "" && !webAddress(w.Value) {
			return w, invalid("%q is not a web address", w.Value)
		}
	case "phone":
		w.Value = strings.TrimPrefix(w.Value, "tel:")
	case "handle":
		w.Label = strings.ToLower(w.Label)
	case "address":
	default:
		return w, invalid("a way to reach someone is an email, phone, address, link or handle, not %q", w.Kind)
	}
	return w, nil
}

func webAddress(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

func (c *Change) setWays(id int64, ways []Way) error {
	kept := []Way{}
	for _, w := range ways {
		w, err := cleanWay(w)
		if err != nil {
			return err
		}
		if w.Value != "" && !slices.Contains(kept, w) {
			kept = append(kept, w)
		}
	}
	if len(kept) > 100 {
		return invalid("at most 100 ways to reach someone")
	}
	was, err := waysOf(c.ctx, c.tx, "WHERE person_id = ?", id)
	if err != nil {
		return err
	}
	if slices.Equal(was[id], kept) {
		return nil
	}
	if err := c.removeWhere("ways", "person_id = ?", id); err != nil {
		return err
	}
	for i, w := range kept {
		if _, err := c.insert("ways", image{"person_id": id, "kind": w.Kind, "label": w.Label, "value": w.Value, "position": i}); err != nil {
			return err
		}
	}
	return nil
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func waysOf(ctx context.Context, q querier, where string, args ...any) (map[int64][]Way, error) {
	all := map[int64][]Way{}
	return all, each(ctx, q, "SELECT person_id, kind, label, value FROM ways "+where+" ORDER BY person_id, position", args, func(scan func(...any) error) error {
		var id int64
		var w Way
		err := scan(&id, &w.Kind, &w.Label, &w.Value)
		all[id] = append(all[id], w)
		return err
	})
}

// each reads every row of a query.
func each(ctx context.Context, q querier, query string, args []any, do func(scan func(...any) error) error) error {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := do(rows.Scan); err != nil {
			return err
		}
	}
	return rows.Err()
}

// RemovePerson deletes someone and everything about them. Moments shared with others stay, without them. It can be
// undone as long as the history lasts.
func (s *Store) RemovePerson(ctx context.Context, id int64, now time.Time) (int64, error) {
	return s.change(ctx, now, "person.removed", func(c *Change) error {
		name, err := c.see(id)
		if err != nil {
			return err
		}
		c.label = name
		return c.removePerson(id)
	})
}

func (c *Change) removePerson(id int64) error {
	alone, err := c.ids(`SELECT m.id FROM moments m WHERE EXISTS (SELECT 1 FROM moment_people WHERE moment_id = m.id AND person_id = ?1)
		AND NOT EXISTS (SELECT 1 FROM moment_people WHERE moment_id = m.id AND person_id != ?1)`, id)
	if err != nil {
		return err
	}
	for _, t := range []string{"ways", "circle_people", "field_values", "dates", "notes", "task_links", "moment_people"} {
		if err := c.removeWhere(t, "person_id = ?", id); err != nil {
			return err
		}
	}
	if err := c.removeWhere("ties", "a = ?1 OR b = ?1", id); err != nil {
		return err
	}
	for _, m := range alone {
		if err := c.remove("moments", m); err != nil {
			return err
		}
	}
	return c.remove("people", id)
}

// Erase deletes someone for good: also from the history, whose lines about them go too. It works on someone already
// deleted. There is no way back.
func (s *Store) Erase(ctx context.Context, id int64, now time.Time) error {
	_, err := s.RemovePerson(ctx, id, now)
	gone := errors.Is(err, ErrNotFound)
	if err != nil && !gone {
		return err
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "DELETE FROM changes WHERE EXISTS (SELECT 1 FROM json_each(people) WHERE value = ?)", id)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 && gone {
			return ErrNotFound
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM photos WHERE hash NOT IN (SELECT photo FROM people)
			AND NOT EXISTS (SELECT 1 FROM changes WHERE instr(rows, photos.hash) > 0)`)
		return err
	})
}

const personColumns = `p.id, p.uid, p.name, p.given, p.family, p.nickname, p.pronouns, p.work, p.role, p.place, p.timezone, p.about,
	p.how_met, p.met_on, p.interests, p.hue, p.photo, p.starred, p.private, p.archived, p.died_on, p.rhythm, p.rest_until, p.created_at, p.updated_at`

// People lists everyone whoever acts can see, by name, the archived too.
func (s *Store) People(ctx context.Context) ([]Person, error) { return s.people(ctx, "") }

func (s *Store) people(ctx context.Context, where string, args ...any) ([]Person, error) {
	all := []Person{}
	at := map[int64]int{}
	err := each(ctx, s.rd, "SELECT "+personColumns+" FROM people p WHERE 1 = 1"+visible(ctx, "p")+where+" ORDER BY p.name COLLATE NOCASE, p.id", args, func(scan func(...any) error) error {
		var p Person
		var interests string
		var created, updated int64
		if err := scan(&p.ID, &p.UID, &p.Name, &p.Given, &p.Family, &p.Nickname, &p.Pronouns, &p.Work, &p.Role, &p.Place, &p.Timezone, &p.About,
			&p.HowMet, &p.MetOn, &interests, &p.Hue, &p.Photo, &p.Starred, &p.Private, &p.Archived, &p.DiedOn, &p.Rhythm, &p.RestUntil, &created, &updated); err != nil {
			return err
		}
		p.Created, p.Updated, p.Circles = time.Unix(created, 0).UTC(), time.Unix(updated, 0).UTC(), []int64{}
		at[p.ID] = len(all)
		all = append(all, p)
		return json.Unmarshal([]byte(interests), &all[len(all)-1].Interests)
	})
	if err != nil || len(all) == 0 {
		return all, err
	}
	one := "" // one person's rows, or everyone's
	var only []any
	if len(all) == 1 {
		one, only = " AND x.person_id = ?", []any{all[0].ID}
	}
	err = each(ctx, s.rd, `SELECT x.person_id, c.id, c.rhythm FROM circle_people x JOIN circles c ON c.id = x.circle_id WHERE 1 = 1`+one+` ORDER BY c.position, c.id`, only, func(scan func(...any) error) error {
		var id, circle int64
		var every int
		if err := scan(&id, &circle, &every); err != nil {
			return err
		}
		if i, ok := at[id]; ok {
			all[i].Circles = append(all[i].Circles, circle)
			if every > 0 && (all[i].Every == 0 || every < all[i].Every) {
				all[i].Every = every
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	silent, err := s.silentKinds(ctx)
	if err != nil {
		return nil, err
	}
	// SQLite gives the other columns of the row that has the max.
	err = each(ctx, s.rd, `SELECT x.person_id, m.kind, max(m.day || m.time || substr('000000000' || m.id, -9)), m.day FROM moment_people x JOIN moments m ON m.id = x.moment_id
		WHERE m.kind NOT IN (SELECT value FROM json_each(?))`+visibleMoment(ctx)+one+` GROUP BY x.person_id`, append([]any{silent}, only...), func(scan func(...any) error) error {
		var id int64
		var kind, latest, on string
		if err := scan(&id, &kind, &latest, &on); err != nil {
			return err
		}
		if i, ok := at[id]; ok {
			all[i].Last, all[i].LastKind = on, kind
		}
		return nil
	})
	for i := range all {
		if p := &all[i]; p.Rhythm != nil {
			p.Every = *p.Rhythm
		}
	}
	return all, err
}

// PersonByID reads someone as lists show them.
func (s *Store) PersonByID(ctx context.Context, id int64) (*Person, error) {
	all, err := s.people(ctx, " AND p.id = ?", id)
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, ErrNotFound
	}
	return &all[0], nil
}

// Dossier reads everything about someone but their moments.
func (s *Store) Dossier(ctx context.Context, id int64) (*Dossier, error) {
	p, err := s.PersonByID(ctx, id)
	if err != nil {
		return nil, err
	}
	all, err := s.dossiers(ctx, []Person{*p}, id)
	if err != nil {
		return nil, err
	}
	return &all[0], nil
}

// Dossiers reads everything about everyone but the moments.
func (s *Store) Dossiers(ctx context.Context) ([]Dossier, error) {
	people, err := s.People(ctx)
	if err != nil {
		return nil, err
	}
	return s.dossiers(ctx, people, 0)
}

func (s *Store) dossiers(ctx context.Context, people []Person, only int64) ([]Dossier, error) {
	where, args := "", []any{}
	if only != 0 {
		where, args = "WHERE person_id = ?", []any{only}
	}
	ways, err := waysOf(ctx, s.rd, where, args...)
	if err != nil {
		return nil, err
	}
	fields := map[int64]map[int64]string{}
	err = each(ctx, s.rd, "SELECT person_id, field_id, value FROM field_values "+where, args, func(scan func(...any) error) error {
		var id, field int64
		var v string
		err := scan(&id, &field, &v)
		if fields[id] == nil {
			fields[id] = map[int64]string{}
		}
		fields[id][field] = v
		return err
	})
	if err != nil {
		return nil, err
	}
	dates, err := s.dates(ctx, only)
	if err != nil {
		return nil, err
	}
	notes, err := s.Notes(ctx, NoteFilter{Person: only, Done: true})
	if err != nil {
		return nil, err
	}
	ties, err := s.ties(ctx, only)
	if err != nil {
		return nil, err
	}
	at := make(map[int64]int, len(people))
	all := make([]Dossier, len(people))
	for i, p := range people {
		at[p.ID] = i
		if fields[p.ID] == nil {
			fields[p.ID] = map[int64]string{}
		}
		all[i] = Dossier{Person: p, Ways: orEmpty(ways[p.ID]), Fields: fields[p.ID], Dates: []Date{}, Notes: []Note{}, Ties: orEmpty(ties[p.ID])}
		if all[i].Fields == nil {
			all[i].Fields = map[int64]string{}
		}
	}
	for _, d := range dates {
		if i, ok := at[d.Person]; ok {
			all[i].Dates = append(all[i].Dates, d)
		}
	}
	for _, n := range notes {
		if i, ok := at[n.Person]; ok {
			all[i].Notes = append(all[i].Notes, n)
		}
	}
	return all, nil
}

func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

// Alike lists people with the same name, whoever acts can see, to say so before adding another.
func (s *Store) Alike(ctx context.Context, name string) ([]Person, error) {
	return s.people(ctx, " AND p.name = ? COLLATE NOCASE", strings.Join(strings.Fields(name), " "))
}
