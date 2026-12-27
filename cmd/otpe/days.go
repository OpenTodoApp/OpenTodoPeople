package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Every day: today, writing things down, moments, notes and dates.

func today(c *command) error {
	var more bool
	if _, err := c.flags(func(fs *flag.FlagSet) { fs.BoolVar(&more, "more", false, "") }); err != nil {
		return err
	}
	var d struct {
		Day    string
		Hellos []struct {
			someone
			State  string
			Moment *aMoment
			Life   *aMoment
			Next   []aNote
		}
		More                    bool
		Dates                   []aDate
		Promises                []aNote
		Appointments, Suggested []struct {
			ID               int64
			Day, Time, Title string
		}
		Memories []aMoment
	}
	method, path := "GET", "/today"
	if more {
		method, path = "POST", "/today/more"
	}
	if printed, err := c.ask(method, path, nil, &d); err != nil || printed {
		return err
	}
	quiet := true
	head := func(title string, n int) bool {
		if n > 0 {
			if !quiet {
				_ = c.say("")
			}
			quiet = false
			_ = c.say("%s", title)
		}
		return n > 0
	}
	if head("With people you know today", len(d.Appointments)) {
		for _, a := range d.Appointments {
			_ = c.say("  %s %s", cmp.Or(a.Time, "all day"), oneLine(a.Title))
		}
	}
	if head("Say hello", len(d.Hellos)) {
		for _, h := range d.Hellos {
			state := map[string]string{"done": " (done)", "later": " (not now)"}[h.State]
			since := "nothing written yet"
			if h.Last != "" {
				since = "last " + h.Last
			}
			_ = c.say("  %d  %s%s, %s", h.ID, oneLine(h.Name), state, since)
			if h.Moment != nil && h.Moment.Text != "" {
				_ = c.say("       %s", oneLine(h.Moment.Text))
			}
			if h.Life != nil {
				_ = c.say("       %s, in their life: %s", h.Life.Day, oneLine(strings.TrimSpace(h.Life.Kind+" "+h.Life.Text)))
			}
			for _, n := range h.Next {
				_ = c.say("       ask: %s", oneLine(n.Text))
			}
		}
	}
	if head("Coming up", len(d.Dates)) {
		c.listDates(d.Dates)
	}
	if head("You said you would", len(d.Promises)) {
		if err := c.listNotes(d.Promises, true); err != nil {
			return err
		}
	}
	if head("Did these happen? otpe appointments -keep ID, or -drop ID", len(d.Suggested)) {
		for _, a := range d.Suggested {
			_ = c.say("  %d  %s %s", a.ID, a.Day, oneLine(a.Title))
		}
	}
	if head("In other years", len(d.Memories)) {
		if err := c.listMoments(d.Memories); err != nil {
			return err
		}
	}
	if quiet {
		return c.say("Nothing today. Have a good one.")
	}
	return nil
}

type item struct {
	Kind   string   `json:"kind"`
	People []int64  `json:"people"`
	New    []string `json:"new"`
	Text   string   `json:"text"`
	Day    string   `json:"day,omitempty"`
	Time   string   `json:"time,omitempty"`
	Moment string   `json:"moment,omitempty"`
	Who    string   `json:"who,omitempty"`
	On     string   `json:"on,omitempty"`
}

func add(c *command) error {
	var with []string
	var look, ai bool
	words, err := c.flags(func(fs *flag.FlagSet) {
		fs.Func("with", "", func(v string) error { with = append(with, v); return nil })
		fs.BoolVar(&look, "look", false, "")
		fs.BoolVar(&ai, "ai", false, "")
	})
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return c.usage(`add "Coffee with Marta yesterday, she is moving to Lisbon"`)
	}
	ids, _, err := c.everyone(with)
	if err != nil {
		return err
	}
	var got struct {
		Items []struct {
			item
			Unsure []struct {
				Word string
				IDs  []int64
			}
		}
	}
	in := map[string]any{"text": strings.Join(words, " "), "with": ids, "ai": ai, "lang": language()}
	if look && c.json {
		_, err := c.ask("POST", "/capture", in, nil)
		return err
	}
	if err := c.call(c.ctx, "POST", "/api/v1/capture", in, &got); err != nil {
		return err
	}
	var all struct{ People []someone }
	if err := c.call(c.ctx, "GET", "/api/v1/people", nil, &all); err != nil {
		return err
	}
	name := map[int64]string{}
	for _, p := range all.People {
		name[p.ID] = p.Name
	}
	var items []item
	var unclear []string
	for _, it := range got.Items {
		for _, u := range it.Unsure {
			// Whoever was named with -with settles a name of several.
			settled := false
			for _, id := range u.IDs {
				for _, w := range ids {
					if id == w && !settled {
						it.People, settled = append(it.People, id), true
					}
				}
			}
			if !settled {
				var each []string
				for _, id := range u.IDs {
					each = append(each, fmt.Sprintf("%d (%s)", id, name[id]))
				}
				unclear = append(unclear, fmt.Sprintf("%q may be %s: say which with -with", u.Word, strings.Join(each, " or ")))
			}
		}
		if len(it.People)+len(it.New)+len(it.Unsure) == 0 {
			unclear = append(unclear, "it names nobody: say who with -with")
		}
		items = append(items, it.item)
	}
	if !c.json || look || len(unclear) > 0 {
		for _, it := range items {
			who := append([]string{}, it.New...)
			for i := range who {
				who[i] += " (new)"
			}
			for _, id := range it.People {
				who = append(who, name[id])
			}
			_ = c.say("%-8s %s  %s", cmp.Or(it.Moment, it.Kind), oneLine(strings.Join(who, ", ")), oneLine(strings.TrimSpace(cmp.Or(it.On, it.Day)+" "+it.Text)))
		}
	}
	if len(unclear) > 0 {
		return fmt.Errorf("not saved: %s", strings.Join(unclear, "; "))
	}
	if look || len(items) == 0 {
		return nil
	}
	return c.change("POST", "/capture/save", map[string]any{"items": items}, "Saved")
}

func rest(c *command) error {
	var days int
	var until string
	var never bool
	words, err := c.flags(func(fs *flag.FlagSet) {
		fs.IntVar(&days, "days", 0, "")
		fs.StringVar(&until, "until", "", "")
		fs.BoolVar(&never, "never", false, "")
	})
	if err != nil {
		return err
	}
	if len(words) == 0 || (days == 0 && until == "" && !never) {
		return c.usage("rest WHO -days N | -until DAY | -never")
	}
	id, name, err := c.whom(strings.Join(words, " "))
	if err != nil {
		return err
	}
	return c.change("POST", fmt.Sprintf("/people/%d/rest", id), map[string]any{"days": days, "until": until, "never": never}, "Not proposing "+name)
}

func (c *command) listMoments(list []aMoment) error {
	if len(list) == 0 {
		return c.say("None.")
	}
	w := c.table()
	for _, m := range list {
		var with []string
		for _, p := range m.With {
			with = append(with, p.Name)
		}
		row(w, m.ID, m.Day, m.Kind, strings.Join(with, ", "), strings.TrimSpace(m.Text+inWords(" · ", m.Place)+photos(len(m.Photos))))
	}
	return w.Flush()
}

func photos(n int) string {
	switch n {
	case 0:
		return ""
	case 1:
		return " · 1 photo"
	}
	return fmt.Sprintf(" · %d photos", n)
}

func memories(c *command) error {
	var on string
	if _, err := c.flags(func(fs *flag.FlagSet) { fs.StringVar(&on, "day", "", "") }); err != nil {
		return err
	}
	var got struct{ Moments []aMoment }
	if printed, err := c.ask("GET", "/memories?day="+url.QueryEscape(on), nil, &got); err != nil || printed {
		return err
	}
	return c.listMoments(got.Moments)
}

func moments(c *command) error {
	var from, to string
	var life, seen bool
	var n int
	words, err := c.flags(func(fs *flag.FlagSet) {
		fs.StringVar(&from, "from", "", "")
		fs.StringVar(&to, "to", "", "")
		fs.IntVar(&n, "n", 20, "")
		fs.BoolVar(&life, "life", false, "")
		fs.BoolVar(&seen, "photos", false, "")
	})
	if err != nil {
		return err
	}
	q := url.Values{"limit": {strconv.Itoa(n)}, "from": {from}, "to": {to}}
	if life {
		q.Set("life", "1")
	}
	if seen {
		q.Set("photos", "1")
	}
	if len(words) > 0 {
		id, _, err := c.whom(strings.Join(words, " "))
		if err != nil {
			return err
		}
		q.Set("person", strconv.FormatInt(id, 10))
	}
	var got struct{ Moments []aMoment }
	if printed, err := c.ask("GET", "/moments?"+q.Encode(), nil, &got); err != nil || printed {
		return err
	}
	return c.listMoments(got.Moments)
}

func moment(c *command) error {
	body := map[string]any{}
	var edit, rm int64
	var photo string
	words, err := c.flags(func(fs *flag.FlagSet) {
		fs.StringVar(&photo, "photo", "", "")
		for _, name := range []string{"kind", "day", "time", "text", "place"} {
			fs.Func(name, "", func(v string) error { body[name] = v; return nil })
		}
		fs.Int64Var(&edit, "edit", 0, "")
		fs.Int64Var(&rm, "rm", 0, "")
	})
	if err != nil {
		return err
	}
	if rm != 0 {
		return c.change("DELETE", fmt.Sprintf("/moments/%d", rm), nil, "Removed")
	}
	names := ""
	if len(words) > 0 {
		if body["people"], names, err = c.everyone(words); err != nil {
			return err
		}
	}
	if edit != 0 && len(body) > 0 {
		if err := c.change("PATCH", fmt.Sprintf("/moments/%d", edit), body, "Changed"); err != nil || photo == "" {
			return err
		}
	}
	if edit != 0 && photo != "" {
		return c.addPhoto(edit, photo)
	}
	if edit != 0 || len(words) == 0 {
		return c.usage("moment WHO… [-kind call] [-day 2026-12-31] [-text TEXT]")
	}
	if photo == "" {
		return c.change("POST", "/moments", body, "Written down, with "+names)
	}
	var made struct{ ID int64 }
	if err := c.call(c.ctx, "POST", "/api/v1/moments", body, &made); err != nil {
		return err
	}
	if err := c.say("Written down, with %s (id %d)", names, made.ID); err != nil {
		return err
	}
	return c.addPhoto(made.ID, photo)
}

func (c *command) addPhoto(moment int64, name string) error {
	var a struct{ Change, ID int64 }
	if err := c.upload(c.ctx, fmt.Sprintf("/api/v1/moments/%d/photos", moment), name, &a); err != nil {
		return err
	}
	return c.say("Added the photo. To take it back: otpe undo %d", a.Change)
}

func (c *command) listNotes(list []aNote, names bool) error {
	if len(list) == 0 {
		return c.say("None.")
	}
	w := c.table()
	for _, n := range list {
		kind := map[string]string{"next": "ask", "promise": "promised"}[n.Kind]
		if n.Kind == "promise" && n.Who == "them" {
			kind = "they promised"
		}
		text := inWords("", n.Topic)
		if text != "" {
			text += ": "
		}
		text += n.Text + inWords(" ", n.URL)
		if n.Done != nil {
			text += " (done)"
		}
		who := ""
		if names {
			who = n.Name
		}
		row(w, "", n.ID, cmp.Or(kind, n.Kind), who, n.Day, text)
	}
	return w.Flush()
}

func notes(c *command) error {
	var kind, of string
	var done bool
	words, err := c.flags(func(fs *flag.FlagSet) {
		fs.StringVar(&kind, "kind", "", "")
		fs.StringVar(&of, "of", "", "")
		fs.BoolVar(&done, "done", false, "")
	})
	if err != nil {
		return err
	}
	q := url.Values{"kind": {kind}, "who": {of}, "done": {strconv.FormatBool(done)}}
	if len(words) > 0 {
		id, _, err := c.whom(strings.Join(words, " "))
		if err != nil {
			return err
		}
		q.Set("person", strconv.FormatInt(id, 10))
	}
	var got struct{ Notes []aNote }
	if printed, err := c.ask("GET", "/notes?"+q.Encode(), nil, &got); err != nil || printed {
		return err
	}
	return c.listNotes(got.Notes, true)
}

func note(c *command) error {
	body := map[string]any{"kind": "remember"}
	var rm int64
	words, err := c.flags(func(fs *flag.FlagSet) {
		for name, key := range map[string]string{"kind": "kind", "day": "day", "topic": "topic", "url": "url", "of": "who"} {
			fs.Func(name, "", func(v string) error { body[key] = v; return nil })
		}
		fs.Int64Var(&rm, "rm", 0, "")
	})
	if err != nil {
		return err
	}
	if rm != 0 {
		return c.change("DELETE", fmt.Sprintf("/notes/%d", rm), nil, "Removed")
	}
	if len(words) < 2 {
		return c.usage(`note WHO "Allergic to hazelnuts" [-kind remember|next|promise|gift]`)
	}
	id, name, err := c.whom(words[0])
	if err != nil {
		return err
	}
	body["text"] = strings.Join(words[1:], " ")
	return c.change("POST", fmt.Sprintf("/people/%d/notes", id), body, "Noted for "+name)
}

func done(c *command) error {
	var undo bool
	words, err := c.flags(func(fs *flag.FlagSet) { fs.BoolVar(&undo, "undo", false, "") })
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return c.usage("done ID…, with the ids of otpe notes")
	}
	for _, w := range words {
		id, err := strconv.ParseInt(w, 10, 64)
		if err != nil {
			return c.usage("done ID…, with the ids of otpe notes")
		}
		if err := c.change("PATCH", fmt.Sprintf("/notes/%d", id), map[string]any{"done": !undo}, map[bool]string{false: "Done", true: "Open again"}[undo]); err != nil {
			return err
		}
	}
	return nil
}

func (c *command) listDates(list []aDate) {
	w := c.table()
	for _, d := range list {
		turns := ""
		if d.Turns > 0 {
			turns = strconv.Itoa(d.Turns)
		}
		row(w, "", d.ID, d.Next, d.Name, cmp.Or(d.Label, d.Kind), turns)
	}
	_ = w.Flush()
}

func dates(c *command) error {
	var within int
	if _, err := c.flags(func(fs *flag.FlagSet) { fs.IntVar(&within, "within", 60, "") }); err != nil {
		return err
	}
	var got struct{ Dates []aDate }
	if printed, err := c.ask("GET", fmt.Sprintf("/dates?within=%d", within), nil, &got); err != nil || printed {
		return err
	}
	if len(got.Dates) == 0 {
		return c.say("None in the next %d days.", within)
	}
	c.listDates(got.Dates)
	return nil
}

func date(c *command) error {
	body := map[string]any{}
	var edit, rm int64
	words, err := c.flags(func(fs *flag.FlagSet) {
		for _, name := range []string{"label", "kind", "on"} {
			fs.Func(name, "", func(v string) error { body[name] = v; return nil })
		}
		fs.Func("before", "", func(v string) error { n, err := strconv.Atoi(v); body["before"] = n; return err })
		fs.Int64Var(&edit, "edit", 0, "")
		fs.Int64Var(&rm, "rm", 0, "")
	})
	switch {
	case err != nil:
		return err
	case rm != 0:
		return c.change("DELETE", fmt.Sprintf("/dates/%d", rm), nil, "Removed")
	case edit != 0 && len(body) > 0:
		return c.change("PATCH", fmt.Sprintf("/dates/%d", edit), body, "Changed")
	case len(words) != 2:
		return c.usage("date WHO 1986-04-12 [-label TEXT] [-kind birthday|anniversary|other]")
	}
	id, name, err := c.whom(words[0])
	if err != nil {
		return err
	}
	body["on"] = words[1]
	if body["kind"] == nil {
		body["kind"] = "birthday"
		if body["label"] != nil {
			body["kind"] = "other"
		}
	}
	return c.change("POST", fmt.Sprintf("/people/%d/dates", id), body, "Added to "+name)
}

func appointments(c *command) error {
	var from, to, text string
	var keep, drop int64
	if _, err := c.flags(func(fs *flag.FlagSet) {
		fs.StringVar(&from, "from", "", "")
		fs.StringVar(&to, "to", "", "")
		fs.StringVar(&text, "text", "", "")
		fs.Int64Var(&keep, "keep", 0, "")
		fs.Int64Var(&drop, "drop", 0, "")
	}); err != nil {
		return err
	}
	switch {
	case keep != 0:
		body := map[string]any{}
		if text != "" {
			body["text"] = text
		}
		return c.change("POST", fmt.Sprintf("/appointments/%d/keep", keep), body, "Written down")
	case drop != 0:
		return c.change("DELETE", fmt.Sprintf("/appointments/%d", drop), nil, "Not proposed any more")
	}
	var got struct {
		Appointments []struct {
			ID                      int64
			Day, Time, Title, Place string
			With                    []named
		}
	}
	if printed, err := c.ask("GET", "/appointments?"+url.Values{"from": {from}, "to": {to}}.Encode(), nil, &got); err != nil || printed {
		return err
	}
	if len(got.Appointments) == 0 {
		return c.say("None with people you know.")
	}
	w := c.table()
	for _, a := range got.Appointments {
		var with []string
		for _, p := range a.With {
			with = append(with, p.Name)
		}
		row(w, a.ID, a.Day, a.Time, a.Title, strings.Join(with, ", "), a.Place)
	}
	return w.Flush()
}

// calendar finds one that can be written in by its name or id; without a name, there must be only one.
func (c *command) calendar(name string) (id, called string, err error) {
	var got struct {
		Calendars []struct{ ID, Name, Login string }
	}
	if err := c.call(c.ctx, "GET", "/api/v1/calendars", nil, &got); err != nil {
		return "", "", err
	}
	var names []string
	for _, k := range got.Calendars {
		if k.Login == "" {
			continue
		}
		if k.ID == name || strings.EqualFold(k.Name, name) {
			return k.ID, k.Name, nil
		}
		names = append(names, k.Name)
	}
	if len(names) == 0 {
		return "", "", errors.New("no calendar can be written in: connect an account in Settings › Links, or use -o FILE")
	}
	return "", "", fmt.Errorf("no such calendar: there is %s", strings.Join(names, ", "))
}

func plan(c *command) error {
	var title, on, at, place, name, file, cancel string
	var minutes int
	words, err := c.flags(func(fs *flag.FlagSet) {
		fs.StringVar(&title, "title", "", "")
		fs.StringVar(&on, "day", "", "")
		fs.StringVar(&at, "time", "", "")
		fs.IntVar(&minutes, "minutes", 60, "")
		fs.StringVar(&place, "place", "", "")
		fs.StringVar(&name, "calendar", "", "")
		fs.StringVar(&file, "o", "", "")
		fs.StringVar(&cancel, "cancel", "", "")
	})
	if err != nil {
		return err
	}
	if (cancel == "" && (len(words) == 0 || on == "")) || (cancel != "" && name == "") || (name == "") == (file == "") {
		return c.usage("plan WHO… -day DAY [-time 18:30] [-title TEXT] -calendar NAME | -o FILE")
	}
	var id, called string
	if name != "" {
		if id, called, err = c.calendar(name); err != nil {
			return err
		}
	}
	if cancel != "" {
		return c.change("DELETE", "/plans/"+url.PathEscape(cancel)+"?calendar="+url.QueryEscape(id), nil, "Taken out of "+called)
	}
	people, _, err := c.everyone(words)
	if err != nil {
		return err
	}
	var made struct{ UID, File string }
	body := map[string]any{"people": people, "title": title, "day": on, "time": at, "minutes": minutes, "place": place, "calendar": id}
	if printed, err := c.ask("POST", "/plans", body, &made); err != nil || printed && file == "" {
		return err
	}
	if file == "" {
		return c.say("In %s. Take it back with: otpe plan -cancel %s -calendar %q", called, made.UID, called)
	}
	if err := os.WriteFile(file, []byte(made.File), 0o600); err != nil {
		return err
	}
	return c.say("Written to %s", file)
}
