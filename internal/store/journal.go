package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"
)

// Every change to what the person keeps goes through a Change: it writes the rows, remembers each as it was and as it is,
// and leaves one line in the history that can be undone, whoever made it.

// Actor is who asks. The zero value is the person, in the app.
type Actor struct {
	// Name is a token's, a phone's or a link's; empty is the person themselves.
	Name string
	// Outside says that it is not the app: what is kept private does not exist for it.
	Outside bool
}

type actorKey struct{}

// As says who acts in ctx.
func As(ctx context.Context, a Actor) context.Context { return context.WithValue(ctx, actorKey{}, a) }

func actor(ctx context.Context) Actor { a, _ := ctx.Value(actorKey{}).(Actor); return a }

// Outside says whether what is private must be left out for whoever acts in ctx.
func Outside(ctx context.Context) bool { return actor(ctx).Outside }

// visible is the SQL that leaves out what is private, for a row named alias, when an outsider asks.
func visible(ctx context.Context, alias string) string {
	if Outside(ctx) {
		return " AND " + alias + ".private = 0"
	}
	return ""
}

var (
	// ErrMoved says that something changed since, so a change cannot be undone.
	ErrMoved = errors.New("changed since")
	// ErrUndone says that a change is already undone.
	ErrUndone = errors.New("already undone")
)

// journaled are the tables a Change writes, in the order their rows can be deleted.
var journaled = []string{"ways", "circle_people", "field_values", "ties", "dates", "task_links", "moment_people", "moment_photos", "notes", "moments", "circles", "fields", "people"}

type image map[string]any

type rowChange struct {
	Table  string `json:"t"`
	ID     int64  `json:"id"`
	Before image  `json:"b,omitempty"`
	After  image  `json:"a,omitempty"`
}

// Change is a set of writes that are one thing to the person.
type Change struct {
	ctx     context.Context
	tx      *sql.Tx
	now     time.Time
	rows    []rowChange
	what    string
	label   string
	private bool
	people  map[int64]bool
	stale   map[find]bool // what search must read again
}

// change does do in a transaction and writes it in the history. A change of nothing leaves no line. It returns the id of
// the line, or 0.
func (s *Store) change(ctx context.Context, now time.Time, what string, do func(*Change) error) (id int64, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		c := &Change{ctx: ctx, tx: tx, now: now, what: what, people: map[int64]bool{}, stale: map[find]bool{}}
		if err := do(c); err != nil {
			return err
		}
		id, err = c.finish()
		return err
	})
	return id, err
}

func (c *Change) finish() (int64, error) {
	if len(c.rows) == 0 {
		return 0, nil
	}
	if err := c.index(); err != nil {
		return 0, err
	}
	rows, err := json.Marshal(c.rows)
	if err != nil {
		return 0, err
	}
	ids, _ := json.Marshal(slices.Sorted(maps.Keys(c.people)))
	// What touches someone private is private, whatever else it touches.
	if !c.private && len(c.people) > 0 {
		if err := c.tx.QueryRowContext(c.ctx, "SELECT EXISTS (SELECT 1 FROM people WHERE private = 1 AND id IN (SELECT value FROM json_each(?)))", string(ids)).Scan(&c.private); err != nil {
			return 0, err
		}
	}
	res, err := c.tx.ExecContext(c.ctx, "INSERT INTO changes (at, by, what, label, private, people, rows) VALUES (?, ?, ?, ?, ?, ?, ?)",
		c.now.Unix(), actor(c.ctx).Name, c.what, clip(c.label, 200), c.private, string(ids), string(rows))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (c *Change) row(table string, id int64) (image, error) {
	rows, err := c.tx.QueryContext(c.ctx, "SELECT * FROM "+table+" WHERE id = ?", id) // #nosec G202 -- a table of this package
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, errors.Join(rows.Err(), ErrNotFound)
	}
	names, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	values := make([]any, len(names))
	to := make([]any, len(names))
	for i := range values {
		to[i] = &values[i]
	}
	if err := rows.Scan(to...); err != nil {
		return nil, err
	}
	im := image{}
	for i, n := range names {
		im[n] = values[i]
	}
	return im, rows.Err()
}

// touch notes whom a row is about, and what search must read again.
func (c *Change) touch(table string, id int64, im image) {
	person := func(key string) {
		if v, ok := whole(im[key]); ok {
			c.people[v] = true
			c.stale[find{"person", v}] = true
		}
	}
	switch table {
	case "people":
		c.people[id] = true
		c.stale[find{"person", id}] = true
		if p, _ := whole(im["private"]); p == 1 {
			c.private = true
		}
	case "ties":
		person("a")
		person("b")
	case "moments", "notes":
		c.stale[find{strings.TrimSuffix(table, "s"), id}] = true
		if p, _ := whole(im["private"]); p == 1 {
			c.private = true
		}
		if v, ok := whole(im["person_id"]); ok {
			c.people[v] = true
		}
	case "moment_people":
		if v, ok := whole(im["person_id"]); ok {
			c.people[v] = true
		}
		if v, ok := whole(im["moment_id"]); ok {
			c.stale[find{"moment", v}] = true
		}
	case "moment_photos":
		if v, ok := whole(im["moment_id"]); ok {
			c.stale[find{"moment", v}] = true
		}
	case "circles", "fields":
	default:
		person("person_id")
	}
}

func whole(v any) (int64, bool) {
	switch v := v.(type) {
	case int64:
		return v, true
	case int:
		return int64(v), true
	case bool:
		if v {
			return 1, true
		}
		return 0, true
	case float64:
		return int64(v), true
	case json.Number:
		n, err := v.Int64()
		return n, err == nil
	}
	return 0, false
}

func (c *Change) insert(table string, cols image) (int64, error) {
	names := slices.Sorted(maps.Keys(cols))
	args := make([]any, len(names))
	for i, n := range names {
		args[i] = cols[n]
	}
	// #nosec G202 -- the names are this package's
	res, err := c.tx.ExecContext(c.ctx, "INSERT INTO "+table+" ("+strings.Join(names, ", ")+") VALUES (?"+strings.Repeat(", ?", len(names)-1)+")", args...)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	after, err := c.row(table, id)
	if err != nil {
		return 0, err
	}
	c.rows = append(c.rows, rowChange{Table: table, ID: id, After: after})
	c.touch(table, id, after)
	return id, nil
}

// update writes cols; ErrNotFound when there is no such row, and nothing at all when nothing changes.
func (c *Change) update(table string, id int64, cols image) error {
	before, err := c.row(table, id)
	if err != nil {
		return err
	}
	var set []string
	var args []any
	for _, n := range slices.Sorted(maps.Keys(cols)) {
		if !same(before[n], cols[n]) {
			set, args = append(set, n+" = ?"), append(args, cols[n])
		}
	}
	if len(set) == 0 {
		return nil
	}
	if _, has := before["updated_at"]; has {
		set, args = append(set, "updated_at = ?"), append(args, c.now.Unix())
	}
	// #nosec G202 -- the names are this package's
	if _, err := c.tx.ExecContext(c.ctx, "UPDATE "+table+" SET "+strings.Join(set, ", ")+" WHERE id = ?", append(args, id)...); err != nil {
		return err
	}
	after, err := c.row(table, id)
	if err != nil {
		return err
	}
	c.rows = append(c.rows, rowChange{Table: table, ID: id, Before: before, After: after})
	c.touch(table, id, before)
	c.touch(table, id, after)
	return nil
}

func (c *Change) remove(table string, id int64) error {
	before, err := c.row(table, id)
	if err != nil {
		return err
	}
	if _, err := c.tx.ExecContext(c.ctx, "DELETE FROM "+table+" WHERE id = ?", id); err != nil { // #nosec G202
		return err
	}
	c.rows = append(c.rows, rowChange{Table: table, ID: id, Before: before})
	c.touch(table, id, before)
	return nil
}

// ids reads a list of ids.
func (c *Change) ids(query string, args ...any) ([]int64, error) {
	rows, err := c.tx.QueryContext(c.ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		all = append(all, id)
	}
	return all, rows.Err()
}

// removeWhere removes every row of a table that matches.
func (c *Change) removeWhere(table, where string, args ...any) error {
	ids, err := c.ids("SELECT id FROM "+table+" WHERE "+where+" ORDER BY id", args...)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := c.remove(table, id); err != nil {
			return err
		}
	}
	return nil
}

// same compares what SQLite holds with what is written: a number may be an int, a bool or, from JSON, a json.Number.
func same(a, b any) bool {
	x, ok1 := whole(a)
	y, ok2 := whole(b)
	if ok1 || ok2 {
		return ok1 && ok2 && x == y
	}
	return reflect.DeepEqual(plain(a), plain(b))
}

func plain(v any) any {
	switch v := v.(type) {
	case []byte:
		return string(v)
	case *int:
		if v == nil {
			return nil
		}
		return int64(*v)
	}
	return v
}

// --- The history ---

// Line is one change in the history.
type Line struct {
	ID    int64     `json:"id"`
	At    time.Time `json:"at"`
	By    string    `json:"by,omitempty"`
	What  string    `json:"what"`
	Label string    `json:"label,omitempty"`
	// People are the ids it touches.
	People []int64 `json:"people"`
	Undone bool    `json:"undone,omitempty"`
}

// HistoryLasts is how long a change can be undone, and what was deleted can be brought back.
const HistoryLasts = 30 * 24 * time.Hour

// History lists the changes, newest first; of one person, or of all when person is 0; before an id, when it is not 0.
func (s *Store) History(ctx context.Context, person, before int64, most int) ([]Line, error) {
	// #nosec G202 -- visible is one of two fixed texts
	rows, err := s.rd.QueryContext(ctx, `SELECT c.id, c.at, c.by, c.what, c.label, c.people, c.undone > 0 FROM changes c
		WHERE (?1 = 0 OR EXISTS (SELECT 1 FROM json_each(c.people) WHERE value = ?1)) AND (?2 = 0 OR c.id < ?2)`+visible(ctx, "c")+`
		ORDER BY c.id DESC LIMIT ?3`, person, before, most)
	if err != nil {
		return nil, err
	}
	return lines(rows)
}

// ChangesSince lists what changed after a line, oldest first, for webhooks: never what is private.
func (s *Store) ChangesSince(ctx context.Context, after int64, most int) ([]Line, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT id, at, by, what, label, people, undone > 0 FROM changes WHERE id > ? AND private = 0 ORDER BY id LIMIT ?", after, most)
	if err != nil {
		return nil, err
	}
	return lines(rows)
}

func lines(rows *sql.Rows) ([]Line, error) {
	defer func() { _ = rows.Close() }()
	all := []Line{}
	for rows.Next() {
		var l Line
		var at int64
		var people string
		if err := rows.Scan(&l.ID, &at, &l.By, &l.What, &l.Label, &people, &l.Undone); err != nil {
			return nil, err
		}
		l.At = time.Unix(at, 0).UTC()
		if err := json.Unmarshal([]byte(people), &l.People); err != nil {
			return nil, err
		}
		all = append(all, l)
	}
	return all, rows.Err()
}

// LastChange is the id of the newest line, 0 when there is none.
func (s *Store) LastChange(ctx context.Context) (id int64, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT coalesce(max(id), 0) FROM changes").Scan(&id)
	return id, err
}

// Undo puts back what a change wrote, as a change of its own, which can be undone too. ErrMoved when something it wrote
// was changed since: undoing would lose that.
func (s *Store) Undo(ctx context.Context, id int64, now time.Time) (int64, error) {
	var made int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var raw, label string
		var undone int64
		// #nosec G202 -- visible is one of two fixed texts
		err := tx.QueryRowContext(ctx, "SELECT c.rows, c.label, c.undone FROM changes c WHERE c.id = ?"+visible(ctx, "c"), id).Scan(&raw, &label, &undone)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if undone > 0 {
			return ErrUndone
		}
		var was []rowChange
		d := json.NewDecoder(strings.NewReader(raw))
		d.UseNumber()
		if err := d.Decode(&was); err != nil {
			return err
		}
		c := &Change{ctx: ctx, tx: tx, now: now, what: "undone", label: label, people: map[int64]bool{}, stale: map[find]bool{}}
		if _, err := tx.ExecContext(ctx, "PRAGMA defer_foreign_keys = 1"); err != nil {
			return err
		}
		for _, r := range slices.Backward(was) {
			if err := c.back(r); err != nil {
				return err
			}
		}
		if made, err = c.finish(); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE changes SET undone = ? WHERE id = ?", made, id)
		return err
	})
	if err != nil && strings.Contains(err.Error(), "constraint failed") {
		return 0, ErrMoved // something written since holds on to it, or took its place
	}
	return made, err
}

func (c *Change) back(r rowChange) error {
	if !slices.Contains(journaled, r.Table) {
		return fmt.Errorf("undoing a change of %q", r.Table)
	}
	now, err := c.row(r.Table, r.ID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	if (now == nil) != (r.After == nil) {
		return ErrMoved
	}
	for k, v := range r.After {
		if k != "updated_at" && !bookkeeping(k) && !same(now[k], v) {
			return ErrMoved
		}
	}
	switch {
	case r.Before == nil:
		return c.remove(r.Table, r.ID)
	case r.After == nil:
		_, err := c.insert(r.Table, numbers(r.Before))
		return err
	}
	back := image{}
	for k, v := range numbers(r.Before) {
		if k != "updated_at" && !bookkeeping(k) {
			back[k] = v
		}
	}
	return c.update(r.Table, r.ID, back)
}

// bookkeeping are the columns the links to other apps write, without a change.
func bookkeeping(column string) bool { return column == "task" || column == "otd_year" }

func numbers(im image) image {
	out := image{}
	for k, v := range im {
		if n, ok := v.(json.Number); ok {
			out[k], _ = n.Int64()
		} else {
			out[k] = v
		}
	}
	return out
}

// unused are the photos that nobody, no moment and no change that can be undone has.
const unused = `hash NOT IN (SELECT photo FROM people) AND hash NOT IN (SELECT photo FROM moment_photos) AND hash NOT IN (SELECT small FROM moment_photos)
	AND NOT EXISTS (SELECT 1 FROM changes WHERE instr(rows, photos.hash) > 0)`

// Forget removes what is left of changes older than HistoryLasts, and photos nobody has any more.
func (s *Store) Forget(ctx context.Context, now time.Time) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM changes WHERE at < ?", now.Add(-HistoryLasts).Unix()); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM photos WHERE added_at < ? AND `+unused, now.Add(-time.Hour).Unix())
	return err
}

func clip(s string, most int) string {
	r := []rune(s)
	if len(r) <= most {
		return s
	}
	return strings.TrimSpace(string(r[:most-1])) + "…"
}
