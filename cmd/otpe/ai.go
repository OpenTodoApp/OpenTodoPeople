package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// language is the owner's language for answers, from LANG: Italian or English.
func language() string {
	if strings.HasPrefix(strings.ToLower(os.Getenv("LANG")), "it") {
		return "it"
	}
	return "en"
}

func ask(c *command) error {
	words, err := c.flags(nil)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return c.usage("ask QUESTION")
	}
	var got struct {
		Answer  string
		Sources []struct {
			N      int
			Person named
		}
	}
	if printed, err := c.ask("POST", "/ask", map[string]any{"question": strings.Join(words, " "), "lang": language()}, &got); err != nil || printed {
		return err
	}
	_ = c.say("%s", got.Answer)
	for _, s := range got.Sources {
		_ = c.say("[%d] %s (id %d)", s.N, oneLine(s.Person.Name), s.Person.ID)
	}
	return nil
}

// about asks the AI for a text about someone.
func (c *command) about(what string, id int64, body map[string]any) error {
	var got struct{ Text string }
	body["lang"] = language()
	if printed, err := c.ask("POST", fmt.Sprintf("/people/%d/%s", id, what), body, &got); err != nil || printed {
		return err
	}
	return c.say("%s", got.Text)
}

func brief(c *command) error {
	words, err := c.flags(nil)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return c.usage("brief WHO")
	}
	id, _, err := c.whom(strings.Join(words, " "))
	if err != nil {
		return err
	}
	return c.about("brief", id, map[string]any{})
}

func draft(c *command) error {
	words, err := c.flags(nil)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return c.usage(`draft WHO ["about the move"]`)
	}
	id, _, err := c.whom(words[0])
	if err != nil {
		return err
	}
	return c.about("draft", id, map[string]any{"about": strings.Join(words[1:], " ")})
}

func reading(c *command) error {
	words, err := c.flags(nil)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return c.usage("reading WHO")
	}
	id, _, err := c.whom(strings.Join(words, " "))
	if err != nil {
		return err
	}
	var got struct {
		Articles []struct{ Title, URL, Source, Interest string }
		Problem  string
	}
	if printed, err := c.ask("GET", fmt.Sprintf("/people/%d/reading", id), nil, &got); err != nil || printed {
		return err
	}
	for _, a := range got.Articles {
		_ = c.say("%s: %s\n  %s", oneLine(a.Interest), oneLine(a.Title), oneLine(a.URL))
	}
	if got.Problem != "" {
		return c.say("%s", got.Problem)
	}
	if len(got.Articles) == 0 {
		return c.say("Nothing kept in OpenTodo Read about what they care about.")
	}
	return nil
}

func showAI(c *command) error {
	var wait int
	if _, err := c.flags(func(fs *flag.FlagSet) { fs.IntVar(&wait, "wait", 0, "") }); err != nil {
		return err
	}
	if wait != 0 {
		if printed, err := c.ask("PUT", "/ai/wait", map[string]int{"minutes": wait}, nil); err != nil || printed {
			return err
		}
	}
	var got struct{ Provider, Model string }
	if printed, err := c.ask("GET", "/ai", nil, &got); err != nil || printed {
		return err
	}
	if got.Provider == "" {
		_ = c.say("No AI is set up. Settings › AI in the app; everything else works without it.")
	} else {
		_ = c.say("%s, %s", got.Provider, got.Model)
	}
	var used struct {
		Used []struct {
			Month, Model      string
			Requests, In, Out int
		}
	}
	var w struct{ Minutes int }
	if err := c.call(c.ctx, "GET", "/api/v1/ai/wait", nil, &w); err != nil {
		return err
	}
	_ = c.say("Waits %d minutes for an answer", w.Minutes)
	if err := c.call(c.ctx, "GET", "/api/v1/ai/used", nil, &used); err != nil {
		return err
	}
	t := c.table()
	for _, u := range used.Used {
		row(t, u.Month, u.Model, fmt.Sprintf("%d requests", u.Requests), fmt.Sprintf("%d tokens in, %d out", u.In, u.Out))
	}
	return t.Flush()
}
