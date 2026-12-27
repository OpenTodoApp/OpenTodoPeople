package store

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"context"
)

var now = time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

const today = "2026-12-27"

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func (s *Store) person(t *testing.T, e PersonEdit) int64 {
	t.Helper()
	id, _, err := s.AddPerson(t.Context(), e, now)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (s *Store) moment(t *testing.T, on, text string, with ...int64) int64 {
	t.Helper()
	id, _, err := s.AddMoment(t.Context(), MomentEdit{Day: &on, Text: &text, People: &with}, today, now)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// dump is everything the owner keeps, to compare before and after an Undo.
func dump(t *testing.T, s *Store) string {
	t.Helper()
	all := map[string]any{}
	for _, table := range append(slices.Clone(journaled), "found") {
		rows, err := s.rd.Query("SELECT * FROM " + table)
		if err != nil {
			t.Fatal(err)
		}
		names, _ := rows.Columns()
		var list []string
		for rows.Next() {
			v, to := make([]any, len(names)), make([]any, len(names))
			for i := range v {
				to[i] = &v[i]
			}
			if err := rows.Scan(to...); err != nil {
				t.Fatal(err)
			}
			im := image{}
			for i, n := range names {
				if n != "updated_at" && (table != "found" || n != "id") {
					im[n] = v[i]
				}
			}
			raw, _ := json.Marshal(im)
			list = append(list, string(raw))
		}
		_ = rows.Close()
		slices.Sort(list)
		all[table] = list
	}
	raw, _ := json.MarshalIndent(all, "", " ")
	return string(raw)
}

func TestEveryChangeCanBeUndone(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	friends, _, err := s.AddCircle(ctx, CircleEdit{Name: new("Friends"), Rhythm: new(30)}, now)
	if err != nil {
		t.Fatal(err)
	}
	shoe, _, err := s.AddField(ctx, FieldEdit{Name: new("Shoe size"), Kind: "number"}, now)
	if err != nil {
		t.Fatal(err)
	}
	marta := s.person(t, PersonEdit{Name: new("Marta Bianchi"), Circles: &[]int64{friends}, Ways: &[]Way{{Kind: "email", Value: "marta@example.com"}},
		Fields: &map[int64]string{shoe: "38"}, Birthday: new("1986-04-12"), Interests: &[]string{"jazz"}})
	luca := s.person(t, PersonEdit{Name: new("Luca Rossi"), Ways: &[]Way{{Kind: "phone", Value: "+39 333 1234567"}}})
	both := s.moment(t, "2026-12-20", "Dinner", marta, luca)
	alone := s.moment(t, "2026-12-10", "Coffee", marta)
	note, _, err := s.AddNote(ctx, marta, NoteEdit{Kind: new("promise"), Text: new("the book"), Day: new("2026-12-30")}, now)
	if err != nil {
		t.Fatal(err)
	}
	tie, _, err := s.AddTie(ctx, marta, luca, "manager", now)
	if err != nil {
		t.Fatal(err)
	}
	was := dump(t, s)
	for name, do := range map[string]func() (int64, error){
		"edit": func() (int64, error) {
			return s.EditPerson(ctx, marta, PersonEdit{Name: new("Marta Verdi"), Private: new(true), Circles: &[]int64{}, Ways: &[]Way{{Kind: "link", Value: "example.com"}},
				Fields: &map[int64]string{shoe: ""}, Birthday: new("--05-01"), Rhythm: new(7)}, now)
		},
		"remove":     func() (int64, error) { return s.RemovePerson(ctx, marta, now) },
		"merge":      func() (int64, error) { return s.Merge(ctx, luca, marta, now) },
		"merge back": func() (int64, error) { return s.Merge(ctx, marta, luca, now) },
		"moment":     func() (int64, error) { return s.RemoveMoment(ctx, both, now) },
		"moment edit": func() (int64, error) {
			return s.EditMoment(ctx, both, MomentEdit{People: &[]int64{luca}, Text: new("Lunch")}, now)
		},
		"circle":       func() (int64, error) { return s.RemoveCircle(ctx, friends, now) },
		"field":        func() (int64, error) { return s.RemoveField(ctx, shoe, now) },
		"note":         func() (int64, error) { return s.EditNote(ctx, note, NoteEdit{Done: new(true)}, now) },
		"note removed": func() (int64, error) { return s.RemoveNote(ctx, note, now) },
		"tie":          func() (int64, error) { return s.RemoveTie(ctx, tie, now) },
		"many": func() (int64, error) {
			return s.ChangeMany(ctx, Many{People: []int64{marta, luca}, Archived: new(true), Remove: friends}, now)
		},
		"many deleted":  func() (int64, error) { return s.ChangeMany(ctx, Many{People: []int64{marta, luca}, Delete: true}, now) },
		"rest":          func() (int64, error) { return s.Rest(ctx, marta, "2027-01-30", false, today, now) },
		"another alone": func() (int64, error) { return s.RemoveMoment(ctx, alone, now) },
	} {
		id, err := do()
		if err != nil || id == 0 {
			t.Fatalf("%s: %d, %v", name, id, err)
		}
		changed := dump(t, s)
		if changed == was {
			t.Errorf("%s changed nothing", name)
		}
		undo, err := s.Undo(ctx, id, now)
		if err != nil {
			t.Fatalf("undo %s: %v", name, err)
		}
		if got := dump(t, s); got != was {
			t.Fatalf("undo %s: got\n%s\nwant\n%s", name, got, was)
		}
		if _, err := s.Undo(ctx, id, now); !errors.Is(err, ErrUndone) {
			t.Errorf("%s was undone twice: %v", name, err)
		}
		// And what an Undo did can be undone.
		again, err := s.Undo(ctx, undo, now)
		if err != nil {
			t.Fatalf("redo %s: %v", name, err)
		}
		if got := dump(t, s); got != changed {
			t.Errorf("redo %s is not as it was", name)
		}
		if _, err := s.Undo(ctx, again, now); err != nil {
			t.Fatal(err)
		}
	}
}

func TestUndoNeverLosesWhatCameAfter(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	id := s.person(t, PersonEdit{Name: new("Marta")})
	first := must[int64](t)(s.EditPerson(ctx, id, PersonEdit{Place: new("Rome")}, now))
	must[int64](t)(s.EditPerson(ctx, id, PersonEdit{Place: new("Lisbon")}, now))
	if _, err := s.Undo(ctx, first, now); !errors.Is(err, ErrMoved) {
		t.Fatalf("%v", err)
	}
	// Adding someone cannot be undone once something was written about them: it would go too.
	other, change, err := s.AddPerson(ctx, PersonEdit{Name: new("Luca")}, now)
	if err != nil {
		t.Fatal(err)
	}
	s.moment(t, today, "Hi", other)
	if _, err := s.Undo(ctx, change, now); !errors.Is(err, ErrMoved) {
		t.Fatalf("%v", err)
	}
	// Nothing changed is not a change.
	if n := must[int64](t)(s.EditPerson(ctx, id, PersonEdit{Place: new("Lisbon")}, now)); n != 0 {
		t.Error("a line for nothing")
	}
}

func TestEraseLeavesNothing(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	id := s.person(t, PersonEdit{Name: new("Zebedee Quux"), About: new("a secret")})
	must[int64](t)(s.SetPhoto(ctx, id, "image/webp", []byte("picture"), now))
	s.moment(t, today, "Hi", id)
	for _, gone := range []bool{false, true} {
		if gone { // also of someone deleted before
			id = s.person(t, PersonEdit{Name: new("Zebedee Quux")})
			must[int64](t)(s.RemovePerson(ctx, id, now))
		}
		if err := s.Erase(ctx, id, now); err != nil {
			t.Fatal(err)
		}
		for _, table := range []string{"changes", "people", "moments", "photos", "found"} {
			var n int
			if err := s.rd.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 0 {
				t.Errorf("%s: %d left, %v", table, n, err)
			}
		}
	}
	if err := s.Erase(ctx, id, now); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
}

func TestWhatIsPrivateIsNotThereForOthers(t *testing.T) {
	s := open(t)
	me := t.Context()
	other := As(me, Actor{Name: "a script", Outside: true})
	marta := s.person(t, PersonEdit{Name: new("Marta")})
	secret := s.person(t, PersonEdit{Name: new("Zebedee"), Private: new(true), Birthday: new("1990-12-28")})
	s.moment(t, "2026-12-20", "with zebra", marta, secret)
	on, text := "2026-12-21", "my zebra"
	must2 := func(id, _ int64, err error) int64 {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	private := must2(s.AddMoment(me, MomentEdit{Day: &on, Text: &text, Private: new(true), People: &[]int64{marta}}, today, now))
	picture, _, err := s.AddMomentPhoto(me, private, "image/jpeg", []byte("whole zebra"), []byte("small zebra"), 4, 3, now)
	if err != nil {
		t.Fatal(err)
	}
	must2(s.AddMoment(me, MomentEdit{Kind: new("home"), Day: new("2019"), Text: new("to the zebras"), Private: new(true), People: &[]int64{marta}}, today, now))
	yearAgo := "2025-12-27"
	must2(s.AddMoment(me, MomentEdit{Day: &yearAgo, Text: new("zebra day"), Private: new(true), People: &[]int64{marta}}, today, now))
	note := must2(s.AddNote(me, marta, NoteEdit{Text: new("a zebra"), Private: new(true)}, now))
	must2(s.AddTie(me, marta, secret, "friend", now))
	if err := s.SaveTasks(me, []OpenTask{{ID: "t1", Title: "Ask Zebedee", Kind: "talk"}, {ID: "t2", Title: "With Marta", Kind: "waiting", Labels: []string{"zebedee"}}, {ID: "t3", Title: "A present", Kind: "do"}}); err != nil {
		t.Fatal(err)
	}
	must[int64](t)(s.LinkTask(me, secret, "t3", true, now))
	raw := func(ctx context.Context) string {
		all := []any{must[[]Dossier](t)(s.Dossiers(ctx)), must[[]Line](t)(s.History(ctx, 0, 0, 100)), must[*Found](t)(s.Find(ctx, "ze", today, 50)),
			must[[]Note](t)(s.Notes(ctx, NoteFilter{Done: true})), must[[]Coming](t)(s.ComingDates(ctx, today, 30)), must[*Today](t)(s.Today(ctx, today)),
			must[[]Moment](t)(s.AllMoments(ctx)), must[[]Pair](t)(s.Pairs(ctx)), must[[]Line](t)(s.ChangesSince(other, 0, 100)),
			must[[]OpenTask](t)(s.Tasks(ctx, TaskFilter{})), must[[]Matters](t)(s.Matters(ctx)), must[[]MaybeTie](t)(s.MaybeTies(ctx, marta)), must[[]Moment](t)(s.Memories(ctx, today, 9))}
		b, _ := json.Marshal(all)
		return string(b)
	}
	if !strings.Contains(raw(me), "Zebedee") || !strings.Contains(raw(me), "zebra") {
		t.Fatal("the owner does not see their own")
	}
	if got := strings.ToLower(raw(other)); strings.Contains(got, "zebedee") || strings.Contains(got, "zebra") {
		t.Errorf("an outsider sees what is private: %s", got)
	}
	if got := must[[]OpenTask](t)(s.Tasks(other, TaskFilter{})); len(got) != 0 {
		t.Errorf("an outsider sees tasks about someone private: %+v", got)
	}
	if got := must[[]Knot](t)(s.AllTies(other)); len(got) != 0 || len(must[[]Knot](t)(s.AllTies(me))) != 1 {
		t.Errorf("an outsider sees a tie with someone private: %+v", got)
	}
	if p := must[*Person](t)(s.PersonByID(other, marta)); p.Last != "" {
		t.Errorf("an outsider knows of a private moment: %s", p.Last)
	}
	for name, err := range map[string]error{
		"person": func() error { _, err := s.EditPerson(other, secret, PersonEdit{Place: new("x")}, now); return err }(),
		"remove": func() error { _, err := s.RemovePerson(other, secret, now); return err }(),
		"moment": func() error { _, err := s.EditMoment(other, private, MomentEdit{Text: new("x")}, now); return err }(),
		"note":   func() error { _, err := s.EditNote(other, note, NoteEdit{Text: new("x")}, now); return err }(),
		"task":   func() error { _, err := s.LinkTask(other, marta, "t3", true, now); return err }(),
		"photo":  func() error { _, err := s.RemoveMomentPhoto(other, picture, now); return err }(),
		"see":    func() error { _, _, err := s.Photo(other, hexHash([]byte("whole zebra"))); return err }(),
		"read":   func() error { _, err := s.Dossier(other, secret); return err }(),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: %v", name, err)
		}
	}
	lines := must[[]Line](t)(s.History(me, secret, 0, 10))
	if _, err := s.Undo(other, lines[0].ID, now); !errors.Is(err, ErrNotFound) {
		t.Errorf("an outsider undid what is private: %v", err)
	}
	if _, err := s.EditPerson(other, marta, PersonEdit{Private: new(false)}, now); err == nil {
		t.Error("an outsider said who is private")
	}
	// Becoming private hides what was written before.
	s.moment(t, today, "giraffe", marta)
	if f := must[*Found](t)(s.Find(other, "giraffe", today, 5)); len(f.Moments) != 1 {
		t.Errorf("%+v", f)
	}
	must[int64](t)(s.EditPerson(me, marta, PersonEdit{Private: new(true)}, now))
	if f := must[*Found](t)(s.Find(other, "giraffe", today, 5)); len(f.Moments) != 0 {
		t.Errorf("%+v", f)
	}
}

func TestTiesThatFollow(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	ada, bea, mum, son := s.person(t, PersonEdit{Name: new("Ada")}), s.person(t, PersonEdit{Name: new("Bea")}), s.person(t, PersonEdit{Name: new("Mum")}), s.person(t, PersonEdit{Name: new("Son")})
	for _, x := range []struct {
		a, b int64
		kind string
	}{{ada, bea, "sibling"}, {bea, mum, "parent"}, {bea, son, "child"}} {
		if _, _, err := s.AddTie(ctx, x.a, x.b, x.kind, now); err != nil {
			t.Fatal(err)
		}
	}
	got := ""
	for _, m := range must[[]MaybeTie](t)(s.MaybeTies(ctx, ada)) {
		got += m.Name + " " + m.Kind + " " + m.Through + ","
	}
	if got != "Mum parent Bea,Son niecenephew Bea," {
		t.Errorf("%s", got)
	}
	if got := must[[]MaybeTie](t)(s.MaybeTies(ctx, bea)); len(got) != 0 {
		t.Errorf("proposed again: %+v", got)
	}
}

func TestTasksFollowAMerge(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	a, b := s.person(t, PersonEdit{Name: new("Ada")}), s.person(t, PersonEdit{Name: new("Adele")})
	if err := s.SaveTasks(ctx, []OpenTask{{ID: "t", Title: "The keys", Kind: "do"}}); err != nil {
		t.Fatal(err)
	}
	must[int64](t)(s.LinkTask(ctx, b, "t", true, now))
	merged := must[int64](t)(s.Merge(ctx, a, b, now))
	if got := must[[]OpenTask](t)(s.Tasks(ctx, TaskFilter{Person: a})); len(got) != 1 {
		t.Errorf("merged: %+v", got)
	}
	must[int64](t)(s.Undo(ctx, merged, now))
	if got := must[[]OpenTask](t)(s.Tasks(ctx, TaskFilter{Person: b})); len(got) != 1 {
		t.Errorf("split again: %+v", got)
	}
}

func TestTodayEnds(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	close, _, err := s.AddCircle(ctx, CircleEdit{Name: new("Close"), Rhythm: new(14)}, now)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, n := range []string{"A", "B", "C", "D", "E"} {
		id := s.person(t, PersonEdit{Name: new(n), Circles: &[]int64{close}})
		s.moment(t, "2026-12-0"+string(rune('1'+len(ids))), "", id)
		ids = append(ids, id)
	}
	fresh := s.person(t, PersonEdit{Name: new("Fresh"), Circles: &[]int64{close}})
	s.moment(t, today, "", fresh)
	names := func(h []Hello) string {
		out := ""
		for _, x := range h {
			out += x.Name + ":" + x.State + " "
		}
		return strings.TrimSpace(out)
	}
	d := must[*Today](t)(s.Today(ctx, today))
	if got := names(d.Hellos); got != "A:open B:open C:open" || !d.More {
		t.Fatalf("%s %v", got, d.More)
	}
	must[int64](t)(s.Rest(ctx, ids[1], "2027-01-10", false, today, now))
	s.moment(t, today, "called", ids[0])
	d = must[*Today](t)(s.Today(ctx, today))
	if got := names(d.Hellos); got != "A:done B:later C:open" { // nobody takes their place
		t.Fatalf("%s", got)
	}
	h, more, err := s.Hellos(ctx, today, 3, 1)
	if err != nil || names(h) != "A:done B:later C:open D:open" || !more {
		t.Fatalf("%s %v %v", names(h), more, err)
	}
	// The next day those passed over come after who was not proposed yet.
	h, _, err = s.Hellos(ctx, "2026-12-28", 1, 0)
	if err != nil || names(h) != "E:open" {
		t.Fatalf("%s %v", names(h), err)
	}
	// Someone who died is not proposed, nor is their birthday unless asked.
	must[int64](t)(s.EditPerson(ctx, ids[2], PersonEdit{DiedOn: new("yes"), Birthday: new("1950-12-30")}, now))
	d = must[*Today](t)(s.Today(ctx, today))
	if got := names(d.Hellos); strings.Contains(got, "C") || len(d.Dates) != 0 {
		t.Fatalf("%s %+v", got, d.Dates)
	}
	dates := must[*Dossier](t)(s.Dossier(ctx, ids[2])).Dates
	must[int64](t)(s.EditDate(ctx, dates[0].ID, DateEdit{Before: new(7)}, now))
	if d = must[*Today](t)(s.Today(ctx, today)); len(d.Dates) != 1 || d.Dates[0].Turns != 76 || !d.Dates[0].Died {
		t.Fatalf("%+v", d.Dates)
	}
}

func TestNewcomersDoNotAllComeAtOnce(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	year, _, err := s.AddCircle(ctx, CircleEdit{Name: new("Everyone"), Rhythm: new(90)}, now)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 90 {
		s.person(t, PersonEdit{Name: new("P" + itoa(int64(i))), Circles: &[]int64{year}})
	}
	all := must[[]Person](t)(s.People(ctx))
	if n := len(due(all, today, nil)); n > 0 {
		t.Errorf("%d due on the day of the import", n)
	}
	if n := len(due(all, "2027-01-26", nil)); n < 15 || n > 45 {
		t.Errorf("%d of 90 due after a third of the time", n)
	}
}

func TestEventsBecomeMoments(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	marta := s.person(t, PersonEdit{Name: new("Marta Bianchi")})
	luca := s.person(t, PersonEdit{Name: new("Luca"), Ways: &[]Way{{Kind: "email", Value: "Luca@Example.com"}}})
	hidden := s.person(t, PersonEdit{Name: new("Zebedee"), Private: new(true)})
	_ = hidden
	events := []Event{
		{UID: "1", Day: "2026-12-26", Time: "13:00", Title: "Lunch with Marta", Place: "Da Gino", Emails: []string{"luca@example.com"}},
		{UID: "2", Day: "2026-12-26", Title: "Dentist"},
		{UID: "3", Day: "2026-12-25", Title: "Marta and Zebedee"},
		{UID: "4", Day: today, Time: "20:00", Title: "Dinner, Luca"},
	}
	if err := s.SaveEvents(ctx, "cal", "2026-12-01", "2027-01-31", events, now); err != nil {
		t.Fatal(err)
	}
	d := must[*Today](t)(s.Today(ctx, today))
	if len(d.Appointments) != 1 || len(d.Suggested) != 2 {
		t.Fatalf("%+v", d)
	}
	if o := must[*Today](t)(s.Today(As(ctx, Actor{Outside: true}), today)); len(o.Suggested) != 1 {
		t.Errorf("an outsider sees who is private: %+v", o.Suggested)
	}
	lunch := d.Suggested[1]
	if lunch.Title != "Lunch with Marta" || len(lunch.With) != 2 {
		t.Fatalf("%+v", lunch)
	}
	id, _, err := s.KeepEvent(ctx, lunch.ID, MomentEdit{}, now)
	if err != nil {
		t.Fatal(err)
	}
	m := must[*Moment](t)(s.MomentByID(ctx, id))
	if m.Day != "2026-12-26" || m.Time != "13:00" || m.Place != "Da Gino" || m.Origin != "calendar" || len(m.With) != 2 {
		t.Errorf("%+v", m)
	}
	if err := s.DropEvent(ctx, d.Suggested[0].ID); err != nil {
		t.Fatal(err)
	}
	// The calendar is read again: what was said stays, what is gone goes.
	if err := s.SaveEvents(ctx, "cal", "2026-12-01", "2027-01-31", events[:3], now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if d = must[*Today](t)(s.Today(ctx, today)); len(d.Appointments) != 0 || len(d.Suggested) != 0 {
		t.Errorf("%+v", d)
	}
	_, _ = marta, luca
}

func TestSearch(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	friends, _, _ := s.AddCircle(ctx, CircleEdit{Name: new("Friends"), Rhythm: new(30)}, now)
	size, _, _ := s.AddField(ctx, FieldEdit{Name: new("Shoe size"), Kind: "number"}, now)
	marta := s.person(t, PersonEdit{Name: new("Marta Bianchi"), Place: new("Lisbon, Portugal"), Circles: &[]int64{friends}, Interests: &[]string{"Jazz"}, Birthday: new("1986-04-12")})
	jose := s.person(t, PersonEdit{Name: new("José"), Work: new("Acme"), Starred: new(true), Fields: &map[int64]string{size: "42"}})
	s.moment(t, "2026-06-01", "She sails a boat", marta)
	s.moment(t, "2026-12-20", "Beer", jose)
	for q, want := range map[string]string{
		"marta": "Marta Bianchi", "jose": "José", "lisb": "Marta Bianchi", "circle:friends": "Marta Bianchi", "-circle:friends": "José",
		"place:lisbon quiet:3m": "Marta Bianchi", "quiet:3m": "Marta Bianchi", "met:2026": "José,Marta Bianchi", "met:2026-06": "Marta Bianchi", "is:starred": "José",
		"has:birthday": "Marta Bianchi", "born:4": "Marta Bianchi", `"shoe size":42`: "José", "lavoro:acme": "José", "interest:jazz marta": "Marta Bianchi", "is:due": "Marta Bianchi",
		"acme circle:friends": "", "nobody": "", `"`: "", "a:b": "",
	} {
		f, err := s.Find(ctx, q, today, 50)
		if err != nil {
			t.Errorf("%s: %v", q, err)
			continue
		}
		var got []string
		for _, p := range f.People {
			got = append(got, p.Name)
		}
		if strings.Join(got, ",") != want {
			t.Errorf("%s: %v, want %s", q, got, want)
		}
	}
	if f := must[*Found](t)(s.Find(ctx, "boat", today, 50)); len(f.Moments) != 1 || len(f.People) != 0 {
		t.Errorf("%+v", f)
	}
	if f := must[*Found](t)(s.Find(ctx, "boat -place:lisbon", today, 50)); len(f.Moments) != 0 {
		t.Errorf("%+v", f)
	}
	// A new name finds the old moments.
	must[int64](t)(s.EditPerson(ctx, marta, PersonEdit{Name: new("Ada Verdi")}, now))
	if f := must[*Found](t)(s.Find(ctx, "ada boat", today, 50)); len(f.Moments) != 1 {
		t.Errorf("%+v", f)
	}
	if _, err := s.Find(ctx, "quiet:soon", today, 5); err == nil {
		t.Error("quiet:soon")
	}
}

func TestPairsAndMerge(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	a := s.person(t, PersonEdit{Name: new("Marta Bianchi"), Place: new("Rome"), About: new("Plays the oboe"), Birthday: new("1986-04-12"), Ways: &[]Way{{Kind: "phone", Value: "+39 333 123 4567"}}})
	b := s.person(t, PersonEdit{Name: new("Bianchi Marta"), Place: new("Milan"), Work: new("Acme"), Birthday: new("--04-12"), Ways: &[]Way{{Kind: "phone", Value: "3331234567"}, {Kind: "email", Value: "m@example.com"}}})
	c := s.person(t, PersonEdit{Name: new("M. B."), Ways: &[]Way{{Kind: "email", Value: "M@example.com"}}})
	s.moment(t, today, "both", a, b)
	s.moment(t, today, "one", b)
	if _, _, err := s.AddTie(ctx, b, c, "sibling", now); err != nil {
		t.Fatal(err)
	}
	pairs := must[[]Pair](t)(s.Pairs(ctx))
	if len(pairs) != 2 || pairs[0].Why != "name" || pairs[1].Why != "email" {
		t.Fatalf("%+v", pairs)
	}
	if err := s.Apart(ctx, c, b); err != nil {
		t.Fatal(err)
	}
	must[int64](t)(s.Merge(ctx, a, b, now))
	if pairs = must[[]Pair](t)(s.Pairs(ctx)); len(pairs) != 1 { // a now has c's address
		t.Fatalf("%+v", pairs)
	}
	d := must[*Dossier](t)(s.Dossier(ctx, a))
	if d.Place != "Rome" || d.Work != "Acme" || d.About != "Plays the oboe\n\nMilan" || len(d.Ways) != 2 || len(d.Dates) != 1 || len(d.Ties) != 1 || d.Nickname != "" {
		t.Errorf("%+v", d)
	}
	if m, _, err := s.Moments(ctx, MomentFilter{Person: a}); err != nil || len(m) != 2 {
		t.Errorf("%v %v", m, err)
	}
}

func TestImportOnlyAdds(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	s.person(t, PersonEdit{Name: new("Marta Bianchi"), Place: new("Rome"), Ways: &[]Way{{Kind: "email", Value: "marta@example.com"}}})
	list := func() []Import {
		return []Import{
			{PersonEdit: PersonEdit{Name: new("Marta B."), Place: new("Milan"), Work: new("Acme"), Birthday: new("1986-04-12"), Ways: &[]Way{{Kind: "email", Value: "MARTA@example.com"}, {Kind: "email", Value: "not one"}}}, Circles: []string{"Friends"}},
			{PersonEdit: PersonEdit{Given: new("Luca"), Family: new("Rossi")}, Circles: []string{"friends"}, Ties: []ImportTie{{To: 0, Kind: "sibling"}},
				Moments: []MomentEdit{{Kind: new("call"), Day: new("2025-01-02"), Text: new("hi")}}, Notes: []NoteEdit{{Text: new("likes tea")}}},
			{},
		}
	}
	was := dump(t, s)
	r, err := s.ImportPeople(ctx, list(), "imported", true, now)
	if err != nil || r.Added != 1 || r.Filled != 1 || len(r.Skipped) != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	if dump(t, s) != was {
		t.Fatal("trying an import changed something")
	}
	r, err = s.ImportPeople(ctx, list(), "imported", false, now)
	if err != nil || r.Added != 1 || r.Filled != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	all := must[[]Dossier](t)(s.Dossiers(ctx))
	if len(all) != 2 || all[1].Name != "Marta Bianchi" || all[1].Place != "Rome" || all[1].Work != "Acme" || len(all[1].Ways) != 1 || len(all[1].Circles) != 1 || len(all[1].Ties) != 1 {
		t.Fatalf("%+v", all)
	}
	again, err := s.ImportPeople(ctx, list(), "imported", false, now)
	if err != nil || again.Same != 2 || again.Change != 0 {
		t.Fatalf("a second time: %+v %v", again, err)
	}
	if _, err := s.Undo(ctx, r.Change, now); err != nil {
		t.Fatal(err)
	}
	if dump(t, s) != was {
		t.Error("one Undo does not take the import back")
	}
}

func TestWhomToKeepClose(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	friends, _, err := s.AddCircle(ctx, CircleEdit{Name: new("Friends")}, now)
	if err != nil {
		t.Fatal(err)
	}
	s.person(t, PersonEdit{Name: new("Ada Placed"), Circles: &[]int64{friends}})
	s.person(t, PersonEdit{Name: new("Bea Kept"), Rhythm: new(0)})
	s.person(t, PersonEdit{Name: new("Cal Gone"), Archived: new(true)})
	s.person(t, PersonEdit{Name: new("Dan Nothing")})
	s.person(t, PersonEdit{Name: new("Eve Number"), Ways: &[]Way{{Kind: "phone", Value: "1"}}})
	fay := s.person(t, PersonEdit{Name: new("Fay Met"), Ways: &[]Way{{Kind: "email", Value: "fay@example.org"}}})
	s.person(t, PersonEdit{Name: new("Gus Hidden"), Private: new(true)})
	crowd := []string{"a@x.org", "b@x.org", "c@x.org", "d@x.org", "e@x.org", "f@x.org", "g@x.org", "h@x.org", "i@x.org"}
	if err := s.SaveEvents(ctx, "cal", "2026-12-01", "2027-01-31", []Event{
		{UID: "1", Day: "2026-12-30", Title: "Tea", Emails: []string{"fay@example.org", "Hal.Known@example.org", "noreply@example.org"}, Names: map[string]string{"hal.known@example.org": "Hal"}},
		{UID: "2", Day: "2026-12-20", Title: "Walk", Emails: []string{"hal.known@example.org", "ivy.lane+cal@example.org"}},
		{UID: "3", Day: "2026-12-20", Title: "Town hall", Emails: crowd},
	}, now); err != nil {
		t.Fatal(err)
	}
	called := func(ctx context.Context) string {
		list, all, err := s.LoosePeople(ctx, today, 50)
		if err != nil || all != len(list) {
			t.Fatal(err, all)
		}
		var names []string
		for _, l := range list {
			names = append(names, l.Name)
		}
		return strings.Join(names, ",")
	}
	if got := called(ctx); got != "Fay Met,Eve Number,Dan Nothing,Gus Hidden" {
		t.Errorf("the owner: %s", got)
	}
	if got := called(As(ctx, Actor{Outside: true})); strings.Contains(got, "Gus") {
		t.Errorf("an outsider: %s", got)
	}
	if list, _, _ := s.LoosePeople(ctx, today, 1); list[0].ID != fay || list[0].Next == nil || list[0].Next.Title != "Tea" {
		t.Errorf("%+v", list)
	}
	got := must[[]Stranger](t)(s.Strangers(ctx, today))
	if len(got) != 2 || got[0].Name != "Hal" || got[0].Times != 2 || got[1].Name != "Ivy Lane" {
		t.Errorf("strangers: %+v", got)
	}
	if got := must[[]Stranger](t)(s.Strangers(As(ctx, Actor{Outside: true}), today)); len(got) != 0 {
		t.Errorf("an outsider sees who is in the calendar: %+v", got)
	}
	if err := s.PassStranger(ctx, "Hal.Known@example.org"); err != nil {
		t.Fatal(err)
	}
	if got := must[[]Stranger](t)(s.Strangers(ctx, today)); len(got) != 1 {
		t.Errorf("proposed again: %+v", got)
	}
}
