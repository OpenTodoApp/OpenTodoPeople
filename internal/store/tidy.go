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
	"unicode"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/names"
)

// Pair is two who may be the same person, and why.
type Pair struct {
	A   Person `json:"a"`
	B   Person `json:"b"`
	Why string `json:"why"` // name, email, phone
}

// PhoneKey is what is compared of a phone number: its last nine digits, so that the country's prefix does not matter.
func PhoneKey(s string) string {
	digits := strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s)
	if len(digits) < 7 {
		return ""
	}
	return digits[max(0, len(digits)-9):]
}

func nameKey(s string) string {
	w := strings.Fields(names.Fold(s))
	slices.Sort(w)
	return strings.Join(w, " ")
}

// Pairs lists those who may be there twice, but those the owner said are not.
func (s *Store) Pairs(ctx context.Context) ([]Pair, error) {
	all, err := s.People(ctx)
	if err != nil {
		return nil, err
	}
	ways, err := waysOf(ctx, s.rd, "")
	if err != nil {
		return nil, err
	}
	apart := map[[2]int64]bool{}
	err = each(ctx, s.rd, "SELECT a, b FROM distinct_people", nil, func(scan func(...any) error) error {
		var p [2]int64
		err := scan(&p[0], &p[1])
		apart[p] = true
		return err
	})
	if err != nil {
		return nil, err
	}
	pairs := []Pair{}
	groups := map[string][]Person{}
	add := func(why, key string, p Person) {
		if key == "" {
			return
		}
		key = why + ":" + key
		for _, o := range groups[key] {
			two := [2]int64{min(o.ID, p.ID), max(o.ID, p.ID)}
			if o.ID != p.ID && !apart[two] {
				apart[two] = true
				a, b := o, p
				if a.ID > b.ID {
					a, b = b, a
				}
				pairs = append(pairs, Pair{A: a, B: b, Why: why})
			}
		}
		groups[key] = append(groups[key], p)
	}
	for _, p := range all {
		for _, w := range ways[p.ID] {
			if w.Kind == "email" {
				add("email", strings.ToLower(w.Value), p)
			}
		}
	}
	for _, p := range all {
		add("name", nameKey(p.Name), p)
		for _, w := range ways[p.ID] {
			if w.Kind == "phone" {
				add("phone", PhoneKey(w.Value), p)
			}
		}
	}
	slices.SortFunc(pairs, func(a, b Pair) int { return cmp.Or(cmp.Compare(a.A.ID, b.A.ID), cmp.Compare(a.B.ID, b.B.ID)) })
	return pairs[:min(200, len(pairs))], nil
}

// Apart says that two are not the same person.
func (s *Store) Apart(ctx context.Context, a, b int64) error {
	for _, id := range []int64{a, b} {
		if _, err := s.PersonByID(ctx, id); err != nil {
			return err
		}
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO distinct_people VALUES (min(?1, ?2), max(?1, ?2)) ON CONFLICT DO NOTHING", a, b)
	return err
}

// Merge puts one person into another, who keeps their own where both say something, and removes the first.
func (s *Store) Merge(ctx context.Context, into, from int64, now time.Time) (int64, error) {
	if into == from {
		return 0, invalid("name two people")
	}
	return s.change(ctx, now, "person.merged", func(c *Change) error {
		if _, err := c.see(from); err != nil {
			return err
		}
		if _, err := c.see(into); err != nil {
			return err
		}
		a, err := c.row("people", into)
		if err != nil {
			return err
		}
		b, err := c.row("people", from)
		if err != nil {
			return err
		}
		im := image{}
		for col, v := range b {
			if s, ok := v.(string); ok && s != "" && a[col] == "" && col != "uid" && col != "interests" && col != "rest_until" {
				im[col] = s
			}
		}
		if err := keepBoth(im, a, b); err != nil {
			return err
		}
		if a["rhythm"] == nil && b["rhythm"] != nil {
			im["rhythm"] = b["rhythm"]
		}
		if an, bn := a["name"].(string), b["name"].(string); nameKey(an) != nameKey(bn) && !strings.Contains(names.Fold(a["nickname"].(string)), names.Fold(bn)) {
			nick, _ := a["nickname"].(string)
			im["nickname"] = clip(strings.TrimPrefix(nick+", "+bn, ", "), maxLine) // still found by the other name
		}
		for _, col := range []string{"starred", "private"} {
			if v, _ := whole(b[col]); v == 1 {
				im[col] = true
			}
		}
		var mine, theirs []string
		if err := errors.Join(json.Unmarshal([]byte(a["interests"].(string)), &mine), json.Unmarshal([]byte(b["interests"].(string)), &theirs)); err != nil {
			return err
		}
		for _, i := range theirs {
			if !slices.ContainsFunc(mine, func(m string) bool { return strings.EqualFold(m, i) }) {
				mine = append(mine, i)
			}
		}
		raw, _ := json.Marshal(orEmpty(mine))
		im["interests"] = string(raw)
		if err := c.update("people", into, im); err != nil {
			return err
		}
		if err := c.mergeParts(into, from); err != nil {
			return err
		}
		if err := c.removePerson(from); err != nil {
			return err
		}
		c.label = a["name"].(string) + ", " + b["name"].(string)
		return nil
	})
}

// keepBoth puts at the end of the words about someone what the other page said and this one says otherwise, so that
// nothing written is lost.
func keepBoth(im, a, b image) error {
	text := func(from image, col string) string { s, _ := from[col].(string); return s }
	differs := func(col string) bool {
		mine, theirs := text(a, col), text(b, col)
		return mine != "" && theirs != "" && !strings.EqualFold(mine, theirs)
	}
	about := []string{}
	if differs("about") {
		about = append(about, text(b, "about"))
	}
	var others []string
	for _, col := range []string{"work", "role", "place", "how_met", "pronouns"} {
		if differs(col) {
			others = append(others, text(b, col))
		}
	}
	if len(others) > 0 {
		about = append(about, strings.Join(others, " · "))
	}
	if len(about) == 0 {
		return nil
	}
	if first := text(a, "about") + text(im, "about"); first != "" {
		about = append([]string{first}, about...)
	}
	whole, err := body("What is written about them", strings.Join(about, "\n\n"))
	im["about"] = whole
	return err
}

func (c *Change) mergeParts(into, from int64) error {
	ways, err := waysOf(c.ctx, c.tx, "WHERE person_id IN (?, ?)", into, from)
	if err != nil {
		return err
	}
	all := slices.Clone(ways[into])
	for _, w := range ways[from] {
		if !slices.ContainsFunc(all, func(o Way) bool {
			return o.Kind == w.Kind && (strings.EqualFold(o.Value, w.Value) || w.Kind == "phone" && PhoneKey(o.Value) != "" && PhoneKey(o.Value) == PhoneKey(w.Value))
		}) {
			all = append(all, w)
		}
	}
	if err := c.setWays(into, all); err != nil {
		return err
	}
	// What the other already has stays theirs; the rest moves.
	for table, free := range map[string]string{
		"circle_people": "circle_id NOT IN (SELECT circle_id FROM circle_people WHERE person_id = ?1)",
		"field_values":  "field_id NOT IN (SELECT field_id FROM field_values WHERE person_id = ?1)",
		"moment_people": "moment_id NOT IN (SELECT moment_id FROM moment_people WHERE person_id = ?1)",
		"notes":         "?1 = ?1",
		"task_links":    "task_id NOT IN (SELECT task_id FROM task_links WHERE person_id = ?1)",
		"dates": `NOT EXISTS (SELECT 1 FROM dates o WHERE o.person_id = ?1 AND o.kind = dates.kind AND
			(o.kind = 'birthday' OR o.month = dates.month AND o.day = dates.day))`,
	} {
		ids, err := c.ids("SELECT id FROM "+table+" WHERE person_id = ?2 AND "+free, into, from) // #nosec G202
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := c.update(table, id, image{"person_id": into}); err != nil {
				return err
			}
		}
	}
	for _, side := range [][2]string{{"a", "b"}, {"b", "a"}} {
		ids, err := c.ids("SELECT id FROM ties t WHERE "+side[0]+" = ?2 AND "+side[1]+` != ?1 AND NOT EXISTS (SELECT 1 FROM ties o
			WHERE o.a = ?1 AND o.b = t.`+side[1]+" OR o.b = ?1 AND o.a = t."+side[1]+")", into, from) // #nosec G202
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := c.update("ties", id, image{side[0]: into}); err != nil {
				return err
			}
		}
	}
	return nil
}

// SetPhoto gives someone a photo, already made small; none when data is empty.
func (s *Store) SetPhoto(ctx context.Context, person int64, kind string, data []byte, now time.Time) (int64, error) {
	return s.change(ctx, now, "person.changed", func(c *Change) error {
		h, err := c.keepPhoto(kind, data)
		if err != nil {
			return err
		}
		return c.editPerson(person, PersonEdit{Photo: &h})
	})
}

func (c *Change) keepPhoto(kind string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", nil
	}
	h := hexHash(data)
	_, err := c.tx.ExecContext(c.ctx, "INSERT INTO photos (hash, type, data, added_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING", h, kind, data, c.now.Unix())
	return h, err
}

// Photo reads a photo, when someone or a moment whoever acts can see has it.
func (s *Store) Photo(ctx context.Context, h string) (kind string, data []byte, err error) {
	// #nosec G202 -- visible is one of two fixed texts
	err = s.rd.QueryRowContext(ctx, "SELECT f.type, f.data FROM photos f WHERE f.hash = ? AND (EXISTS (SELECT 1 FROM people p WHERE p.photo = f.hash"+visible(ctx, "p")+
		") OR EXISTS (SELECT 1 FROM moment_photos i JOIN moments m ON m.id = i.moment_id WHERE (i.photo = f.hash OR i.small = f.hash)"+visibleMoment(ctx)+"))", h).Scan(&kind, &data)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return kind, data, err
}
