package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// In order: circles, fields, tidying, history, files, links and the server.

func circles(c *command) error {
	var added string
	var edit, rm int64
	body := map[string]any{}
	if _, err := c.flags(func(fs *flag.FlagSet) {
		fs.StringVar(&added, "add", "", "")
		fs.Int64Var(&edit, "edit", 0, "")
		fs.Int64Var(&rm, "rm", 0, "")
		fs.Func("name", "", func(v string) error { body["name"] = v; return nil })
		fs.Func("colour", "", func(v string) error { body["hue"] = v; return nil })
		fs.Func("every", "", func(v string) error { n, err := strconv.Atoi(v); body["rhythm"] = n; return err })
	}); err != nil {
		return err
	}
	switch {
	case added != "":
		body["name"] = added
		return c.change("POST", "/circles", body, "Made "+added)
	case edit != 0:
		return c.change("PATCH", fmt.Sprintf("/circles/%d", edit), body, "Changed")
	case rm != 0:
		return c.change("DELETE", fmt.Sprintf("/circles/%d", rm), nil, "Removed; its people stay")
	}
	var got struct {
		Circles []struct {
			ID             int64
			Name, Hue      string
			Rhythm, People int
		}
	}
	if printed, err := c.ask("GET", "/circles", nil, &got); err != nil || printed {
		return err
	}
	w := c.table()
	for _, x := range got.Circles {
		every := "no rhythm"
		if x.Rhythm > 0 {
			every = fmt.Sprintf("every %d days", x.Rhythm)
		}
		row(w, x.ID, x.Name, fmt.Sprintf("%d people", x.People), every, x.Hue)
	}
	return w.Flush()
}

func fields(c *command) error {
	var added, name, kind, options string
	var rename, rm int64
	if _, err := c.flags(func(fs *flag.FlagSet) {
		fs.StringVar(&added, "add", "", "")
		fs.StringVar(&name, "name", "", "")
		fs.StringVar(&kind, "kind", "text", "")
		fs.StringVar(&options, "options", "", "")
		fs.Int64Var(&rename, "rename", 0, "")
		fs.Int64Var(&rm, "rm", 0, "")
	}); err != nil {
		return err
	}
	switch {
	case added != "":
		body := map[string]any{"name": added, "kind": kind}
		if options != "" {
			body["options"] = splitList(options)
		}
		return c.change("POST", "/fields", body, "Added "+added)
	case rename != 0:
		body := map[string]any{}
		if name != "" {
			body["name"] = name
		}
		if options != "" {
			body["options"] = splitList(options)
		}
		return c.change("PATCH", fmt.Sprintf("/fields/%d", rename), body, "Changed")
	case rm != 0:
		return c.change("DELETE", fmt.Sprintf("/fields/%d", rm), nil, "Removed")
	}
	var got struct {
		Fields []struct {
			ID         int64
			Name, Kind string
			Options    []string
		}
	}
	if printed, err := c.ask("GET", "/fields", nil, &got); err != nil || printed {
		return err
	}
	w := c.table()
	for _, f := range got.Fields {
		row(w, f.ID, f.Name, f.Kind, strings.Join(f.Options, ", "))
	}
	return w.Flush()
}

func tidy(c *command) error {
	var apart bool
	words, err := c.flags(func(fs *flag.FlagSet) { fs.BoolVar(&apart, "apart", false, "") })
	if err != nil {
		return err
	}
	if apart {
		if len(words) != 2 {
			return c.usage("tidy -apart ID ID")
		}
		ids, names, err := c.everyone(words)
		if err != nil {
			return err
		}
		return c.change("POST", "/tidy/apart", map[string]any{"a": ids[0], "b": ids[1]}, names+" are two")
	}
	var got struct {
		Pairs []struct {
			A, B someone
			Why  string
		}
	}
	if printed, err := c.ask("GET", "/tidy", nil, &got); err != nil || printed {
		return err
	}
	if len(got.Pairs) == 0 {
		return c.say("Nobody is there twice.")
	}
	for _, p := range got.Pairs {
		_ = c.say("%d %s and %d %s: the same %s", p.A.ID, oneLine(p.A.Name), p.B.ID, oneLine(p.B.Name), p.Why)
	}
	return c.say("\notpe merge ID ID makes one of two; otpe tidy -apart ID ID says they are two.")
}

func merge(c *command) error {
	words, err := c.flags(nil)
	if err != nil {
		return err
	}
	if len(words) != 2 {
		return c.usage("merge WHO WHO: the second goes into the first")
	}
	ids, _, err := c.everyone(words)
	if err != nil {
		return err
	}
	return c.change("POST", fmt.Sprintf("/people/%d/merge", ids[0]), map[string]any{"from": ids[1]}, fmt.Sprintf("Now one: %d", ids[0]))
}

type change struct {
	ID              int64
	At              time.Time
	By, What, Label string
	Undone          bool
}

func history(c *command) error {
	var n int
	if _, err := c.flags(func(fs *flag.FlagSet) { fs.IntVar(&n, "n", 20, "") }); err != nil {
		return err
	}
	var got struct{ History []change }
	if printed, err := c.ask("GET", fmt.Sprintf("/history?limit=%d", n), nil, &got); err != nil || printed {
		return err
	}
	w := c.table()
	for _, x := range got.History {
		undone := ""
		if x.Undone {
			undone = "undone"
		}
		row(w, x.ID, x.At.Local().Format("2006-01-02 15:04"), x.What, x.Label, inWords("by ", x.By), undone)
	}
	return w.Flush()
}

func undo(c *command) error {
	words, err := c.flags(nil)
	if err != nil {
		return err
	}
	var last change
	if len(words) > 0 {
		if last.ID, err = strconv.ParseInt(words[0], 10, 64); err != nil {
			return c.usage("undo [ID], with an id of otpe history")
		}
	} else {
		var got struct{ History []change }
		if err := c.call(c.ctx, "GET", "/api/v1/history?limit=50", nil, &got); err != nil {
			return err
		}
		i := slices.IndexFunc(got.History, func(x change) bool { return !x.Undone && x.What != "undone" })
		if i < 0 {
			return errors.New("there is nothing to take back")
		}
		last = got.History[i]
	}
	if printed, err := c.ask("POST", fmt.Sprintf("/history/%d/undo", last.ID), nil, nil); err != nil || printed {
		return err
	}
	return c.say("Taken back: %d %s %s", last.ID, last.What, oneLine(last.Label))
}

func importFile(c *command) error {
	var preview bool
	var columns string
	words, err := c.flags(func(fs *flag.FlagSet) {
		fs.BoolVar(&preview, "preview", false, "")
		fs.StringVar(&columns, "columns", "", "")
	})
	if err != nil {
		return err
	}
	if len(words) != 1 {
		return c.usage("import FILE [-preview]")
	}
	q := url.Values{}
	if preview {
		q.Set("preview", "1")
	}
	if columns != "" {
		q.Set("columns", columns)
	}
	var raw json.RawMessage
	if err := c.upload(c.ctx, "/api/v1/import?"+q.Encode(), words[0], &raw); err != nil {
		return err
	}
	if c.json {
		return c.say("%s", bytes.TrimSpace(raw))
	}
	var got struct {
		People int
		Done   struct {
			Added, Filled, Same int
			Skipped             []string
			Change              int64
		}
		Table *struct{ Header, Columns []string }
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		return err
	}
	if t := got.Table; t != nil && preview {
		for i, h := range t.Header {
			_ = c.say("%s is %s", oneLine(h), cmpEmpty(t.Columns[i], "left out"))
		}
		_ = c.say("(-columns says it otherwise, one word for each)\n")
	}
	verb := "Added"
	if preview {
		verb = "It would add"
	}
	_ = c.say("%d people in the file. %s %d, complete %d already here; %d are the same.", got.People, verb, got.Done.Added, got.Done.Filled, got.Done.Same)
	for _, s := range got.Done.Skipped {
		_ = c.say("  left out: %s", oneLine(s))
	}
	if got.Done.Change != 0 {
		return c.say("To take it back: otpe undo %d", got.Done.Change)
	}
	return nil
}

func cmpEmpty(s, otherwise string) string {
	if s == "" {
		return otherwise
	}
	return s
}

func export(c *command) error {
	var format, to string
	if _, err := c.flags(func(fs *flag.FlagSet) {
		fs.StringVar(&format, "format", "", "")
		fs.StringVar(&to, "o", "", "")
	}); err != nil {
		return err
	}
	if format == "" {
		format = "vcf"
		for _, f := range []string{"csv", "json", "zip"} {
			if strings.HasSuffix(to, "."+f) {
				format = f
			}
		}
	}
	if to == "" {
		to = "people-" + time.Now().Format("2006-01-02") + "." + format
	}
	n, err := c.download(c.ctx, "/api/v1/export?format="+url.QueryEscape(format), to)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s is there already: choose another with -o", to)
	} else if err != nil {
		return err
	}
	return c.say("%s, %d bytes. What is private is not in it: export that in the app.", to, n)
}

func links(c *command) error {
	var now bool
	if _, err := c.flags(func(fs *flag.FlagSet) { fs.BoolVar(&now, "now", false, "") }); err != nil {
		return err
	}
	if now {
		if err := c.call(c.ctx, "POST", "/api/v1/links/read", nil, nil); err != nil {
			return err
		}
	}
	type link struct {
		Name, Problem string
		Checked       time.Time
	}
	var all struct {
		Calendars, Books []link
	}
	var read struct {
		Linked bool
		URL    string
	}
	for path, out := range map[string]any{"calendars": &all, "books": &all, "read": &read} {
		if err := c.call(c.ctx, "GET", "/api/v1/"+path, nil, out); err != nil {
			return err
		}
	}
	if c.json {
		raw, err := json.Marshal(map[string]any{"calendars": all.Calendars, "books": all.Books, "read": read})
		if err != nil {
			return err
		}
		return c.say("%s", raw)
	}
	w := c.table()
	show := func(kind string, list []link) {
		for _, l := range list {
			state := "not read yet"
			if !l.Checked.IsZero() {
				state = "read " + l.Checked.Local().Format("2006-01-02 15:04")
			}
			if l.Problem != "" {
				state = "PROBLEM: " + l.Problem
			}
			row(w, kind, l.Name, state)
		}
	}
	show("calendar", all.Calendars)
	show("address book", all.Books)
	if read.Linked {
		row(w, "OpenTodo Read", read.URL, "linked")
	}
	if len(all.Calendars)+len(all.Books) == 0 && !read.Linked {
		return c.say("Nothing is linked. Settings › Links in the app.")
	}
	return w.Flush()
}

func openTodo(c *command) error {
	var sync, projects bool
	var set string
	if _, err := c.flags(func(fs *flag.FlagSet) {
		fs.BoolVar(&sync, "sync", false, "")
		fs.BoolVar(&projects, "projects", false, "")
		fs.StringVar(&set, "set", "", "")
	}); err != nil {
		return err
	}
	if projects {
		var got struct {
			Projects, Labels []struct{ ID, Name string }
		}
		if printed, err := c.ask("GET", "/opentodo/projects", nil, &got); err != nil || printed {
			return err
		}
		w := c.table()
		for _, p := range got.Projects {
			row(w, "project", p.ID, p.Name)
		}
		for _, l := range got.Labels {
			row(w, "label", l.ID, l.Name)
		}
		return w.Flush()
	}
	if sync {
		if printed, err := c.ask("POST", "/opentodo/sync", nil, nil); err != nil || printed {
			return err
		}
	}
	var got struct {
		Linked                bool
		URL, Account, Problem string
		CheckedAt             time.Time
		Choices               map[string]any
		Open                  int
	}
	if set != "" {
		if err := c.call(c.ctx, "GET", "/api/v1/opentodo", nil, &got); err != nil {
			return err
		}
		for _, p := range splitList(set) {
			k, v, _ := strings.Cut(p, "=")
			if _, ok := got.Choices[k]; !ok || k == "labels" {
				return fmt.Errorf("there is no choice %q: promises, hellos, dates, datesAhead, calendar, tasks, beside, waitingLabel, talkLabel, project", k)
			}
			got.Choices[k] = valueOf(v)
		}
		return c.change("PUT", "/opentodo/choices", got.Choices, "Changed")
	}
	if printed, err := c.ask("GET", "/opentodo", nil, &got); err != nil || printed {
		return err
	}
	if !got.Linked {
		return c.say("OpenTodo is not linked. Settings › OpenTodo in the app.")
	}
	_ = c.say("Linked to %s as %s, %d tasks open", got.URL, got.Account, got.Open)
	if got.Problem != "" {
		_ = c.say("PROBLEM: %s", got.Problem)
	}
	return c.showMap(got.Choices)
}

// valueOf reads a value of NAME=VALUE: on or off, a number, or text.
func valueOf(v string) any {
	switch v {
	case "on", "true", "yes":
		return true
	case "off", "false", "no":
		return false
	}
	if n, err := strconv.Atoi(v); err == nil {
		return n
	}
	return v
}

func (c *command) showMap(m map[string]any) error {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	w := c.table()
	for _, k := range keys {
		v := m[k]
		if b, ok := v.(bool); ok {
			v = map[bool]string{true: "on", false: "off"}[b]
		} else if _, ok := v.(string); !ok {
			raw, _ := json.Marshal(v)
			v = string(raw)
		}
		row(w, k, v)
	}
	return w.Flush()
}

func choices(c *command) error {
	var set string
	if _, err := c.flags(func(fs *flag.FlagSet) { fs.StringVar(&set, "set", "", "") }); err != nil {
		return err
	}
	if set != "" {
		body := map[string]any{}
		for _, p := range splitList(set) {
			k, v, _ := strings.Cut(p, "=")
			body[k] = valueOf(v)
		}
		if printed, err := c.ask("PATCH", "/choices", body, nil); err != nil || printed {
			return err
		}
	}
	got := map[string]any{}
	if printed, err := c.ask("GET", "/choices", nil, &got); err != nil || printed {
		return err
	}
	for _, k := range []string{"sections", "moments", "services", "ties", "hues"} { // what there is to choose from
		delete(got, k)
	}
	return c.showMap(got)
}

func backups(c *command) error {
	if _, err := c.flags(nil); err != nil {
		return err
	}
	var got struct {
		Backups []struct {
			Name string
			Size int64
			At   time.Time
		}
	}
	if printed, err := c.ask("GET", "/backups", nil, &got); err != nil || printed {
		return err
	}
	w := c.table()
	for _, b := range got.Backups {
		row(w, b.Name, fmt.Sprintf("%.1f MB", float64(b.Size)/(1<<20)))
	}
	return w.Flush()
}

func backup(c *command) error {
	if _, err := c.flags(nil); err != nil {
		return err
	}
	if printed, err := c.ask("POST", "/backups", nil, nil); err != nil || printed {
		return err
	}
	return c.say("Backed up. otpe backups lists them.")
}
