package main

import (
	"flag"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// What is open with people, and the tasks of the owner's OpenTodo about them.

type aTask struct {
	ID, Title, Kind, Day string
	Done                 bool
	With                 []struct{ Name string }
}

type aMatter struct {
	Note *aNote
	Task *aTask
}

func matters(c *command) error {
	words, err := c.flags(nil)
	if err != nil {
		return err
	}
	q := url.Values{}
	if len(words) > 0 {
		id, _, err := c.whom(strings.Join(words, " "))
		if err != nil {
			return err
		}
		q.Set("person", strconv.FormatInt(id, 10))
	}
	var got struct {
		People []struct {
			Person              struct{ Name string }
			Waiting, Talk, Mine []aMatter
		}
	}
	if printed, err := c.ask("GET", "/matters?"+q.Encode(), nil, &got); err != nil || printed {
		return err
	}
	w := c.table()
	none := true
	for _, p := range got.People {
		for _, part := range []struct {
			name string
			list []aMatter
		}{{"you wait for", p.Waiting}, {"talk about", p.Talk}, {"on you", p.Mine}} {
			for _, m := range part.list {
				none = false
				if m.Note != nil {
					row(w, "", m.Note.ID, p.Person.Name, part.name, m.Note.Day, m.Note.Text)
				} else if m.Task != nil {
					row(w, "", "task "+m.Task.ID, p.Person.Name, part.name, m.Task.Day, m.Task.Title)
				}
			}
		}
	}
	if none {
		return c.say("Nothing open.")
	}
	return w.Flush()
}

func tasks(c *command) error {
	var about, done, undo bool
	var is, not string
	words, err := c.flags(func(fs *flag.FlagSet) {
		fs.BoolVar(&about, "about", false, "")
		fs.BoolVar(&done, "done", false, "")
		fs.BoolVar(&undo, "undo", false, "")
		fs.StringVar(&is, "for", "", "")
		fs.StringVar(&not, "not", "", "")
	})
	if err != nil {
		return err
	}
	if done || is != "" || not != "" {
		if len(words) != 1 {
			return c.usage("tasks -done ID, or tasks -for WHO ID, with an id of otpe tasks")
		}
		if done {
			return c.change("POST", "/tasks/"+url.PathEscape(words[0])+"/done", map[string]any{"done": !undo}, map[bool]string{false: "Done", true: "Open again"}[undo])
		}
		id, name, err := c.whom(is + not)
		if err != nil {
			return err
		}
		return c.change("POST", fmt.Sprintf("/people/%d/tasks", id), map[string]any{"task": words[0], "about": is != ""},
			map[bool]string{true: "It is about ", false: "It is not about "}[is != ""]+name)
	}
	var got struct{ Tasks []aTask }
	q := url.Values{"q": {strings.Join(words, " ")}, "about": {strconv.FormatBool(about)}}
	if printed, err := c.ask("GET", "/tasks?"+q.Encode(), nil, &got); err != nil || printed {
		return err
	}
	if len(got.Tasks) == 0 {
		return c.say("None. They come from an OpenTodo linked in Settings › OpenTodo.")
	}
	w := c.table()
	for _, t := range got.Tasks {
		var who []string
		for _, p := range t.With {
			who = append(who, p.Name)
		}
		row(w, "", t.ID, map[string]string{"waiting": "you wait for", "talk": "talk about"}[t.Kind], t.Day, strings.Join(who, ", "), t.Title)
	}
	return w.Flush()
}

func ties(c *command) error {
	if _, err := c.flags(nil); err != nil {
		return err
	}
	var got struct {
		Ties []struct {
			A, B int64
			Kind string
		}
	}
	if printed, err := c.ask("GET", "/ties", nil, &got); err != nil || printed {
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
	w := c.table()
	for _, t := range got.Ties {
		row(w, "", name[t.A], t.Kind, name[t.B])
	}
	return w.Flush()
}
