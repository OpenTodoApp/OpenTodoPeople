package main

import (
	"cmp"
	"flag"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"
)

type someone struct {
	ID                                                                      int64
	Name, Nickname, Pronouns, Work, Role, Place, About, HowMet, MetOn, Last string
	LastKind, DiedOn, RestUntil                                             string
	Interests                                                               []string
	Circles                                                                 []int64
	Every                                                                   int
	Starred, Archived                                                       bool
}

type named struct {
	ID   int64
	Name string
}

type aMoment struct {
	ID                           int64
	Kind, Day, Time, Text, Place string
	With                         []named
	Life                         bool
	Photos                       []struct{ ID int64 }
}

type aNote struct {
	ID, Person                                 int64
	Name, Kind, Text, URL, Topic, Who, Day, On string
	Done                                       *time.Time
}

type aDate struct {
	ID, Person              int64
	Kind, Label, Name, Next string
	Month, Day, Year, Turns int
}

// oneLine keeps words on one line of the terminal, without control characters: they can come from a calendar or a card.
func oneLine(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
}

func (c *command) table() *tabwriter.Writer { return tabwriter.NewWriter(c.out, 0, 0, 2, ' ', 0) }

// row prints a line of a table.
func row(w *tabwriter.Writer, cells ...any) {
	for i, x := range cells {
		if i > 0 {
			_, _ = fmt.Fprint(w, "\t")
		}
		_, _ = fmt.Fprint(w, oneLine(fmt.Sprint(x)))
	}
	_, _ = fmt.Fprintln(w)
}

// whom finds the person meant by a name or an id. A name of several is asked for again, with the ids to choose from.
func (c *command) whom(who string) (int64, string, error) {
	var got struct{ People []someone }
	if err := c.call(c.ctx, "GET", "/api/v1/people", nil, &got); err != nil {
		return 0, "", err
	}
	if id, err := strconv.ParseInt(who, 10, 64); err == nil {
		for _, p := range got.People {
			if p.ID == id {
				return id, p.Name, nil
			}
		}
		return 0, "", fmt.Errorf("there is nobody with the id %d", id)
	}
	var exact, close []someone
	want := strings.ToLower(who)
	for _, p := range got.People {
		names := append(strings.Split(p.Nickname, ","), p.Name)
		if slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(strings.TrimSpace(n), who) }) {
			exact = append(exact, p)
		} else if slices.ContainsFunc(names, func(n string) bool {
			n = strings.ToLower(strings.TrimSpace(n))
			return strings.HasPrefix(n, want) || strings.Contains(n, " "+want)
		}) {
			close = append(close, p)
		}
	}
	found := exact
	if len(found) == 0 {
		found = close
	}
	switch len(found) {
	case 0:
		return 0, "", fmt.Errorf("there is nobody called %q: otpe people lists everyone", who)
	case 1:
		return found[0].ID, found[0].Name, nil
	}
	var each []string
	for _, p := range found[:min(len(found), 8)] {
		each = append(each, fmt.Sprintf("%d is %s%s", p.ID, p.Name, inWords(" in ", p.Place)))
	}
	return 0, "", fmt.Errorf("%q is several people, use an id: %s", who, strings.Join(each, "; "))
}

// everyone finds each of some people.
func (c *command) everyone(words []string) (ids []int64, names string, err error) {
	var all []string
	for _, w := range words {
		id, name, err := c.whom(w)
		if err != nil {
			return nil, "", err
		}
		ids, all = append(ids, id), append(all, name)
	}
	return ids, strings.Join(all, ", "), nil
}

func inWords(before, s string) string {
	if s == "" {
		return ""
	}
	return before + s
}

func splitList(v string) []string {
	out := []string{}
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (c *command) circleNames() (map[int64]string, error) {
	var got struct{ Circles []named }
	err := c.call(c.ctx, "GET", "/api/v1/circles", nil, &got)
	out := map[int64]string{}
	for _, x := range got.Circles {
		out[x.ID] = x.Name
	}
	return out, err
}

func (c *command) circle(name string) (int64, error) {
	all, err := c.circleNames()
	if err != nil {
		return 0, err
	}
	for id, n := range all {
		if strings.EqualFold(n, name) || strconv.FormatInt(id, 10) == name {
			return id, nil
		}
	}
	return 0, fmt.Errorf("there is no circle %q: otpe circles lists them", name)
}

func people(c *command) error {
	words, err := c.flags(nil)
	if err != nil {
		return err
	}
	var got struct{ People []someone }
	path := "/people"
	if len(words) > 0 {
		path += "?" + url.Values{"q": {strings.Join(words, " ")}}.Encode()
	}
	if printed, err := c.ask("GET", path, nil, &got); err != nil || printed {
		return err
	}
	circles, err := c.circleNames()
	if err != nil {
		return err
	}
	return c.listPeople(got.People, circles)
}

func (c *command) listPeople(list []someone, circles map[int64]string) error {
	if len(list) == 0 {
		return c.say("Nobody.")
	}
	w := c.table()
	for _, p := range list {
		var in []string
		for _, id := range p.Circles {
			in = append(in, circles[id])
		}
		last := "no moments yet"
		if p.Last != "" {
			last = "last " + p.Last
		}
		row(w, p.ID, p.Name, strings.Join(in, ", "), p.Place, last)
	}
	return w.Flush()
}

func person(c *command) error {
	words, err := c.flags(nil)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return c.usage("person WHO")
	}
	id, _, err := c.whom(strings.Join(words, " "))
	if err != nil {
		return err
	}
	var got struct {
		Person struct {
			someone
			Ways   []struct{ Kind, Label, Value string }
			Dates  []aDate
			Notes  []aNote
			Ties   []struct{ Kind, Name string }
			Fields map[int64]string
		}
		Moments      []aMoment
		Appointments []struct{ Day, Time, Title string }
	}
	if printed, err := c.ask("GET", fmt.Sprintf("/people/%d", id), nil, &got); err != nil || printed {
		return err
	}
	circles, err := c.circleNames()
	if err != nil {
		return err
	}
	p := got.Person
	line := func(label, s string) {
		if s != "" {
			_, _ = fmt.Fprintf(c.out, "%-12s %s\n", label, oneLine(s))
		}
	}
	_ = c.say("%s%s  (id %d)", oneLine(p.Name), inWords(", ", oneLine(p.Pronouns)), p.ID)
	var in []string
	for _, x := range p.Circles {
		in = append(in, circles[x])
	}
	line("Circles", strings.Join(in, ", "))
	line("Work", strings.Join(slices.DeleteFunc([]string{p.Role, p.Work}, func(s string) bool { return s == "" }), ", "))
	line("Lives in", p.Place)
	line("Met", strings.TrimSpace(p.HowMet+inWords(" · ", p.MetOn)))
	line("Cares about", strings.Join(p.Interests, ", "))
	line("About", p.About)
	for _, x := range p.Ways {
		line(cmp.Or(x.Label, x.Kind), x.Value)
	}
	for _, d := range p.Dates {
		on := fmt.Sprintf("%02d-%02d", d.Month, d.Day)
		if d.Year > 0 {
			on = fmt.Sprintf("%d-%s", d.Year, on)
		}
		line(cmp.Or(d.Label, d.Kind), on)
	}
	for _, t := range p.Ties {
		line(t.Kind, t.Name)
	}
	if len(p.Fields) > 0 {
		var f struct{ Fields []named }
		if err := c.call(c.ctx, "GET", "/api/v1/fields", nil, &f); err != nil {
			return err
		}
		for _, x := range f.Fields {
			line(x.Name, p.Fields[x.ID])
		}
	}
	if open := slices.DeleteFunc(p.Notes, func(n aNote) bool { return n.Done != nil }); len(open) > 0 {
		_ = c.say("\nNotes")
		if err := c.listNotes(open, false); err != nil {
			return err
		}
	}
	for _, a := range got.Appointments {
		line("Planned", strings.TrimSpace(a.Day+" "+a.Time)+" "+a.Title)
	}
	if len(got.Moments) > 0 {
		_ = c.say("\nMoments")
		return c.listMoments(got.Moments[:min(10, len(got.Moments))])
	}
	return nil
}

// personFlags are the flags of new and set, and what they say.
type personFlags struct {
	body    map[string]any
	circles []string
	ways    []map[string]string
	fields  map[string]string
}

func (f *personFlags) set(fs *flag.FlagSet) {
	f.body = map[string]any{}
	for name, key := range map[string]string{"name": "name", "given": "given", "family": "family", "nickname": "nickname", "pronouns": "pronouns", "work": "work", "role": "role",
		"place": "place", "timezone": "timezone", "about": "about", "met": "howMet", "since": "metOn", "birthday": "birthday", "died": "diedOn"} {
		fs.Func(name, "", func(v string) error { f.body[key] = v; return nil })
	}
	fs.Func("interests", "", func(v string) error { f.body["interests"] = splitList(v); return nil })
	fs.Func("circles", "", func(v string) error { f.circles = splitList(v); return nil })
	fs.Func("rhythm", "", func(v string) error { n, err := strconv.Atoi(v); f.body["rhythm"] = n; return err })
	for _, kind := range []string{"email", "phone", "address", "link"} {
		fs.Func(kind, "", func(v string) error {
			f.ways = append(f.ways, map[string]string{"kind": kind, "value": v})
			return nil
		})
	}
	fs.Func("field", "", func(v string) error {
		name, value, ok := strings.Cut(v, "=")
		if !ok {
			return fmt.Errorf("-field is NAME=VALUE")
		}
		if f.fields == nil {
			f.fields = map[string]string{}
		}
		f.fields[name] = value
		return nil
	})
	for _, name := range []string{"starred", "archived"} {
		fs.BoolFunc(name, "", func(v string) error { b, err := strconv.ParseBool(v); f.body[name] = b; return err })
	}
}

// finish turns the names of circles and fields into their ids, and adds the ways to those already there.
func (f *personFlags) finish(c *command, ways []map[string]string) error {
	if f.circles != nil {
		ids := []int64{}
		for _, n := range f.circles {
			id, err := c.circle(n)
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
		f.body["circles"] = ids
	}
	if f.ways != nil {
		f.body["ways"] = append(ways, f.ways...)
	}
	if f.fields == nil {
		return nil
	}
	var got struct{ Fields []named }
	if err := c.call(c.ctx, "GET", "/api/v1/fields", nil, &got); err != nil {
		return err
	}
	by := map[string]string{}
	for name, v := range f.fields {
		i := slices.IndexFunc(got.Fields, func(x named) bool { return strings.EqualFold(x.Name, name) })
		if i < 0 {
			return fmt.Errorf("there is no field %q: otpe fields lists them", name)
		}
		by[strconv.FormatInt(got.Fields[i].ID, 10)] = v
	}
	f.body["fields"] = by
	return nil
}

func newPerson(c *command) error {
	var f personFlags
	words, err := c.flags(f.set)
	if err != nil {
		return err
	}
	if len(words) > 0 {
		f.body["name"] = strings.Join(words, " ")
	}
	if f.body["name"] == nil {
		return c.usage("new NAME [-place CITY] [-birthday 1986-04-12]…")
	}
	if err := f.finish(c, nil); err != nil {
		return err
	}
	return c.change("POST", "/people", f.body, fmt.Sprintf("Added %s", f.body["name"]))
}

func setPerson(c *command) error {
	var f personFlags
	words, err := c.flags(f.set)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return c.usage("set WHO -place CITY…")
	}
	id, name, err := c.whom(strings.Join(words, " "))
	if err != nil {
		return err
	}
	var now struct {
		Person struct{ Ways []map[string]string }
	}
	if f.ways != nil { // the list is replaced whole: those there are sent too
		if err := c.call(c.ctx, "GET", fmt.Sprintf("/api/v1/people/%d", id), nil, &now); err != nil {
			return err
		}
	}
	if err := f.finish(c, now.Person.Ways); err != nil {
		return err
	}
	if len(f.body) == 0 {
		return c.usage("set WHO -place CITY…")
	}
	return c.change("PATCH", fmt.Sprintf("/people/%d", id), f.body, "Changed "+name)
}

func removePerson(c *command) error {
	words, err := c.flags(nil)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return c.usage("rm WHO")
	}
	id, name, err := c.whom(strings.Join(words, " "))
	if err != nil {
		return err
	}
	return c.change("DELETE", fmt.Sprintf("/people/%d", id), nil, "Removed "+name)
}

func many(c *command) error {
	var into, from string
	var star, archive, rm bool
	words, err := c.flags(func(fs *flag.FlagSet) {
		fs.StringVar(&into, "into", "", "")
		fs.StringVar(&from, "out", "", "")
		fs.BoolVar(&star, "star", false, "")
		fs.BoolVar(&archive, "archive", false, "")
		fs.BoolVar(&rm, "rm", false, "")
	})
	if err != nil {
		return err
	}
	body := map[string]any{}
	for name, key := range map[string]string{into: "addCircle", from: "removeCircle"} {
		if name != "" {
			if body[key], err = c.circle(name); err != nil {
				return err
			}
		}
	}
	for key, on := range map[string]bool{"starred": star, "archived": archive, "delete": rm} {
		if on {
			body[key] = true
		}
	}
	if len(words) == 0 || len(body) == 0 {
		return c.usage("many WHO WHO… -into CIRCLE | -out CIRCLE | -star | -archive | -rm")
	}
	ids, names, err := c.everyone(words)
	if err != nil {
		return err
	}
	body["people"] = ids
	return c.change("POST", "/people/many", body, "Changed "+names)
}

func tie(c *command) error {
	var rm int64
	words, err := c.flags(func(fs *flag.FlagSet) { fs.Int64Var(&rm, "rm", 0, "") })
	if err != nil {
		return err
	}
	if rm != 0 {
		return c.change("DELETE", fmt.Sprintf("/ties/%d", rm), nil, "Removed")
	}
	if len(words) != 3 {
		return c.usage("tie WHO KIND WHO, such as: otpe tie marta partner carlo")
	}
	ids, names, err := c.everyone([]string{words[0], words[2]})
	if err != nil {
		return err
	}
	return c.change("POST", fmt.Sprintf("/people/%d/ties", ids[0]), map[string]any{"person": ids[1], "kind": words[1]}, "Tied "+names)
}

func search(c *command) error {
	words, err := c.flags(nil)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return c.usage("search WORDS")
	}
	var got struct {
		People  []someone
		Moments []aMoment
		Notes   []aNote
	}
	if printed, err := c.ask("GET", "/search?"+url.Values{"q": {strings.Join(words, " ")}}.Encode(), nil, &got); err != nil || printed {
		return err
	}
	circles, err := c.circleNames()
	if err != nil {
		return err
	}
	if len(got.People)+len(got.Moments)+len(got.Notes) == 0 {
		return c.say("Nothing.")
	}
	if len(got.People) > 0 {
		if err := c.listPeople(got.People, circles); err != nil {
			return err
		}
	}
	if len(got.Moments) > 0 {
		_ = c.say("\nMoments")
		if err := c.listMoments(got.Moments); err != nil {
			return err
		}
	}
	if len(got.Notes) > 0 {
		_ = c.say("\nNotes")
		return c.listNotes(got.Notes, true)
	}
	return nil
}
