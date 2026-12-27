package store

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/names"
)

// find is one thing search knows.
type find struct {
	kind string // person, moment, note
	ref  int64
}

// index writes again what search reads of all a change touched. What is written about someone carries their name, so a
// new name, or their becoming private, writes all of it again.
func (c *Change) index() error {
	for _, r := range c.rows {
		if r.Table != "people" || r.Before == nil || r.After == nil || same(r.Before["name"], r.After["name"]) && same(r.Before["private"], r.After["private"]) {
			continue
		}
		for kind, query := range map[string]string{"note": "SELECT id FROM notes WHERE person_id = ?", "moment": "SELECT moment_id FROM moment_people WHERE person_id = ?"} {
			ids, err := c.ids(query, r.ID)
			if err != nil {
				return err
			}
			for _, id := range ids {
				c.stale[find{kind, id}] = true
			}
		}
	}
	for f := range c.stale {
		if err := c.indexOne(f); err != nil {
			return err
		}
	}
	return nil
}

var indexed = map[string]string{
	"person": `SELECT p.private, p.name || ' ' || p.nickname || ' ' || p.given || ' ' || p.family,
		p.work || char(10) || p.role || char(10) || p.place || char(10) || p.about || char(10) || p.how_met || char(10) ||
		(SELECT coalesce(group_concat(value, ' '), '') FROM json_each(p.interests)) || char(10) ||
		(SELECT coalesce(group_concat(value, ' '), '') FROM ways WHERE person_id = p.id) || char(10) ||
		(SELECT coalesce(group_concat(value, ' '), '') FROM field_values WHERE person_id = p.id) || char(10) ||
		(SELECT coalesce(group_concat(label, ' '), '') FROM dates WHERE person_id = p.id)
		FROM people p WHERE p.id = ?`,
	"note": `SELECT n.private OR p.private, p.name, n.text || char(10) || n.topic || char(10) || n.url
		FROM notes n JOIN people p ON p.id = n.person_id WHERE n.id = ?`,
	"moment": `SELECT m.private OR EXISTS (SELECT 1 FROM moment_people x JOIN people p ON p.id = x.person_id WHERE x.moment_id = m.id AND p.private = 1),
		(SELECT coalesce(group_concat(p.name, ' '), '') FROM moment_people x JOIN people p ON p.id = x.person_id WHERE x.moment_id = m.id),
		m.text || char(10) || m.place FROM moments m WHERE m.id = ?`,
}

func (c *Change) indexOne(f find) error {
	var id int64
	err := c.tx.QueryRowContext(c.ctx, "SELECT id FROM found WHERE kind = ? AND ref = ?", f.kind, f.ref).Scan(&id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if id != 0 {
		if _, err := c.tx.ExecContext(c.ctx, "DELETE FROM found_fts WHERE rowid = ?", id); err != nil {
			return err
		}
		if _, err := c.tx.ExecContext(c.ctx, "DELETE FROM found WHERE id = ?", id); err != nil {
			return err
		}
	}
	var private bool
	var title, text string
	err = c.tx.QueryRowContext(c.ctx, indexed[f.kind], f.ref).Scan(&private, &title, &text)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	res, err := c.tx.ExecContext(c.ctx, "INSERT INTO found (kind, ref, private) VALUES (?, ?, ?)", f.kind, f.ref, private)
	if err != nil {
		return err
	}
	if id, err = res.LastInsertId(); err != nil {
		return err
	}
	_, err = c.tx.ExecContext(c.ctx, "INSERT INTO found_fts (rowid, title, body) VALUES (?, ?, ?)", id, title, text)
	return err
}

// Found is what a search finds.
type Found struct {
	People  []Person `json:"people"`
	Moments []Moment `json:"moments"`
	Notes   []Note   `json:"notes"`
}

// Query is a search as the owner writes it: words, and filters such as circle:friends, quiet:3m or -is:starred.
type Query struct {
	Words   []string
	Filters []Filter
}

// Filter is one of them.
type Filter struct {
	Not        bool
	Key, Value string
}

// The filters, and their names in Italian.
var filterKeys = map[string]string{
	"circle": "circle", "cerchia": "circle", "place": "place", "luogo": "place", "work": "work", "lavoro": "work",
	"interest": "interest", "interesse": "interest", "quiet": "quiet", "silenzio": "quiet", "met": "met", "visto": "met",
	"has": "has", "ha": "has", "is": "is", "born": "born", "nascita": "born",
}

// ParseQuery reads a search. A word with a colon that is no filter and no field of the owner's is a word.
func ParseQuery(s string, fields []Field) Query {
	var q Query
	for _, w := range pieces(s) {
		not := strings.HasPrefix(w, "-") && len(w) > 1
		key, value, ok := strings.Cut(strings.TrimPrefix(w, "-"), ":")
		value = strings.Trim(value, `"`)
		if ok && value != "" && !strings.HasPrefix(value, "//") {
			key = names.Fold(strings.Trim(key, `"`))
			if k, ok := filterKeys[key]; ok {
				q.Filters = append(q.Filters, Filter{Not: not, Key: k, Value: value})
				continue
			}
			if slices.ContainsFunc(fields, func(f Field) bool { return names.Fold(f.Name) == key }) {
				q.Filters = append(q.Filters, Filter{Not: not, Key: "field:" + key, Value: value})
				continue
			}
		}
		if w = strings.Trim(w, `"`); w != "" {
			q.Words = append(q.Words, w)
		}
	}
	return q
}

// pieces splits at spaces outside quotes.
func pieces(s string) (all []string) {
	quoted := false
	return strings.FieldsFunc(s, func(r rune) bool {
		if r == '"' {
			quoted = !quoted
		}
		return !quoted && (r == ' ' || r == '\t' || r == '\n')
	})
}

var notWord = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// match is the words for the index: every one, as the start of a word.
func match(words []string) string {
	var all []string
	for _, w := range words {
		for part := range strings.FieldsSeq(notWord.ReplaceAllString(w, " ")) {
			all = append(all, `"`+part+`"*`)
		}
	}
	return strings.Join(all, " ")
}

// Find searches everything whoever acts can see. An empty query finds nobody.
func (s *Store) Find(ctx context.Context, text, today string, most int) (*Found, error) {
	f := &Found{People: []Person{}, Moments: []Moment{}, Notes: []Note{}}
	fields, err := s.Fields(ctx)
	if err != nil {
		return nil, err
	}
	q := ParseQuery(text, fields)
	if len(q.Words) == 0 && len(q.Filters) == 0 {
		return f, nil
	}
	people, err := s.filtered(ctx, q, fields, today)
	if err != nil {
		return nil, err
	}
	if len(q.Words) == 0 {
		f.People = people[:min(most, len(people))]
		return f, nil
	}
	words := match(q.Words)
	if words == "" {
		return f, nil
	}
	in := map[int64]Person{}
	for _, p := range people {
		in[p.ID] = p
	}
	refs := map[string][]int64{}
	hidden := ""
	if Outside(ctx) {
		hidden = " AND f.private = 0"
	}
	for _, kind := range []string{"person", "moment", "note"} {
		err := each(ctx, s.rd, `SELECT f.ref FROM found_fts JOIN found f ON f.id = found_fts.rowid
			WHERE found_fts MATCH ? AND f.kind = ?`+hidden+` ORDER BY bm25(found_fts, 8, 1), f.ref DESC LIMIT 1000`, []any{words, kind}, func(scan func(...any) error) error {
			var id int64
			err := scan(&id)
			refs[kind] = append(refs[kind], id)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	for _, id := range refs["person"] {
		if p, ok := in[id]; ok && len(f.People) < most {
			f.People = append(f.People, p)
		}
	}
	// What is written about someone counts when they pass the filters.
	for _, id := range refs["moment"] {
		if len(f.Moments) == most {
			break
		}
		m, err := s.MomentByID(ctx, id)
		if errors.Is(err, ErrNotFound) {
			continue
		} else if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(m.With, func(w Who) bool { _, ok := in[w.ID]; return ok }) {
			f.Moments = append(f.Moments, *m)
		}
	}
	slices.SortStableFunc(f.Moments, func(a, b Moment) int { return cmp.Compare(b.Day, a.Day) })
	for _, id := range refs["note"] {
		if len(f.Notes) == most {
			break
		}
		n, err := s.NoteByID(ctx, id)
		if errors.Is(err, ErrNotFound) {
			continue
		} else if err != nil {
			return nil, err
		}
		if _, ok := in[n.Person]; ok {
			f.Notes = append(f.Notes, *n)
		}
	}
	return f, nil
}

// span is how long "3m", "2w", "90d" or "1y" is, in days.
func span(s string) (int, bool) {
	if len(s) < 2 {
		return 0, false
	}
	n, err := strconv.Atoi(s[:len(s)-1])
	per := map[byte]int{'d': 1, 'g': 1, 'w': 7, 's': 7, 'm': 30, 'y': 365, 'a': 365}[s[len(s)-1]]
	return n * per, err == nil && per > 0 && n >= 0 && n < 10000
}

// filtered lists the people who pass every filter; the archived only when asked for.
func (s *Store) filtered(ctx context.Context, q Query, fields []Field, today string) ([]Person, error) {
	all, err := s.Dossiers(ctx)
	if err != nil {
		return nil, err
	}
	circles, err := s.Circles(ctx)
	if err != nil {
		return nil, err
	}
	circle := map[int64]string{}
	for _, c := range circles {
		circle[c.ID] = names.Fold(c.Name)
	}
	var metIn []map[int64]bool // for each filter, those met then
	for _, f := range q.Filters {
		met := map[int64]bool{}
		if f.Key == "met" {
			if !day.Partial(f.Value) {
				return nil, invalid("met: takes a year, a month or a day: met:2024, met:2024-06")
			}
			err := each(ctx, s.rd, "SELECT DISTINCT x.person_id FROM moments m JOIN moment_people x ON x.moment_id = m.id WHERE m.day LIKE ? || '%' AND m.kind NOT IN (SELECT value FROM json_each(?))"+visibleMoment(ctx), []any{f.Value, lifeJSON}, func(scan func(...any) error) error {
				var id int64
				err := scan(&id)
				met[id] = true
				return err
			})
			if err != nil {
				return nil, err
			}
		}
		if _, ok := span(f.Value); f.Key == "quiet" && !ok {
			return nil, invalid("quiet: takes a time: quiet:3m, quiet:2w, quiet:1y")
		}
		metIn = append(metIn, met)
	}
	archived := slices.ContainsFunc(q.Filters, func(f Filter) bool { return f.Key == "is" && names.Fold(f.Value) == "archived" })
	out := []Person{}
	for _, d := range all {
		if d.Archived && !archived {
			continue
		}
		pass := true
		for i, f := range q.Filters {
			if passes(d, f, circle, fields, metIn[i], today) == f.Not {
				pass = false
				break
			}
		}
		if pass {
			out = append(out, d.Person)
		}
	}
	return out, nil
}

func passes(d Dossier, f Filter, circle map[int64]string, fields []Field, met map[int64]bool, today string) bool {
	v := names.Fold(f.Value)
	in := func(s string) bool { return strings.Contains(names.Fold(s), v) }
	way := func(kind string) bool { return slices.ContainsFunc(d.Ways, func(w Way) bool { return w.Kind == kind }) }
	switch f.Key {
	case "circle":
		return slices.ContainsFunc(d.Circles, func(id int64) bool { return strings.Contains(circle[id], v) })
	case "place":
		return in(d.Place)
	case "work":
		return in(d.Work) || in(d.Role)
	case "interest":
		return slices.ContainsFunc(d.Interests, in)
	case "quiet":
		n, _ := span(f.Value)
		return d.DiedOn == "" && (d.Last == "" || day.Between(d.Last, today) >= n)
	case "met":
		return met[d.ID]
	case "born":
		n, err := strconv.Atoi(v)
		if err != nil {
			n = monthNamed(v)
		}
		return n > 0 && slices.ContainsFunc(d.Dates, func(x Date) bool { return x.Kind == "birthday" && (x.Month == n || x.Year == n) })
	case "has":
		note := func(kind string) bool {
			return slices.ContainsFunc(d.Notes, func(n Note) bool { return n.Kind == kind && n.Done == nil })
		}
		switch v {
		case "birthday", "compleanno":
			return slices.ContainsFunc(d.Dates, func(x Date) bool { return x.Kind == "birthday" })
		case "email", "phone", "address", "link", "handle":
			return way(v)
		case "telefono":
			return way("phone")
		case "indirizzo":
			return way("address")
		case "photo", "foto":
			return d.Photo != ""
		case "promise", "promessa":
			return note("promise")
		case "gift", "regalo":
			return note("gift")
		case "circle", "cerchia":
			return len(d.Circles) > 0
		case "moment", "momento":
			return d.Last != ""
		}
		return false
	case "is":
		switch v {
		case "starred", "preferito":
			return d.Starred
		case "loose", "libero": // in no circle and with no rhythm
			return d.loose()
		case "private", "privato":
			return d.Private
		case "archived", "archiviato":
			return d.Archived
		case "due":
			return d.Every > 0 && d.DiedOn == "" && (d.Last == "" || day.Between(d.Last, today) >= d.Every)
		}
		return false
	}
	if name, ok := strings.CutPrefix(f.Key, "field:"); ok {
		for _, fl := range fields {
			if names.Fold(fl.Name) == name && in(d.Fields[fl.ID]) && d.Fields[fl.ID] != "" {
				return true
			}
		}
	}
	return false
}

// Known prepares to find people in texts: everyone whoever asks may see.
func (s *Store) Known(ctx context.Context) (*names.Known, map[int64]Person, error) {
	all, err := s.people(ctx, "")
	if err != nil {
		return nil, nil, err
	}
	by := map[int64]Person{}
	list := make([]names.Person, 0, len(all))
	// When a name is of several, the ones closest come first.
	slices.SortStableFunc(all, func(a, b Person) int {
		far := func(p Person) int {
			if p.Archived || p.DiedOn != "" {
				return 1 << 30
			}
			if p.Every == 0 {
				return 1 << 20
			}
			return p.Every
		}
		return cmp.Compare(far(a), far(b))
	})
	for _, p := range all {
		by[p.ID] = p
		list = append(list, names.Person{ID: p.ID, Name: p.Name, Given: p.Given, Family: p.Family, Nicknames: p.Nickname})
	}
	return names.New(list), by, nil
}

// none says that there is no row of a table: then nobody's name has to be looked for in it.
func (s *Store) none(ctx context.Context, from string, args ...any) (bool, error) {
	var some bool
	err := s.rd.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM "+from+")", args...).Scan(&some)
	return !some, err
}

// monthNamed is the number of a month by its name in English or Italian, or by at least its first three letters; 0 for no month.
func monthNamed(v string) int {
	if len(v) < 3 {
		return 0
	}
	for i, m := range strings.Fields("january/gennaio february/febbraio march/marzo april/aprile may/maggio june/giugno july/luglio august/agosto september/settembre october/ottobre november/novembre december/dicembre") {
		en, it, _ := strings.Cut(m, "/")
		if strings.HasPrefix(en, v) || strings.HasPrefix(it, v) {
			return i + 1
		}
	}
	return 0
}
