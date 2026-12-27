package server

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// The few words the server itself writes, in the owner's language: the notification of a day, the calendar of dates, and
// the tasks it makes in OpenTodo.

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func dateTitle(language string, d store.Coming) string {
	it := language == "it"
	switch d.Kind {
	case "birthday":
		if it {
			return "Compleanno di " + d.Name
		}
		return d.Name + "’s birthday"
	case "anniversary":
		if it {
			return "Anniversario di " + d.Name
		}
		return d.Name + "’s anniversary"
	}
	return d.Label + " (" + d.Name + ")"
}

func helloTitle(language, name string) string {
	if language == "it" {
		return "Un saluto a " + name
	}
	return "Say hello to " + name
}

func presentTitle(language string, d store.Coming) string {
	if language == "it" {
		return "Un pensiero per: " + strings.ToLower(dateTitle(language, d)[:1]) + dateTitle(language, d)[1:]
	}
	return "Think of something for " + dateTitle(language, d)
}

// digestOf is the notification of a day; empty when the day has nothing to say.
func digestOf(language string, t *store.Today) (title, body string) {
	it := language == "it"
	var hellos, lines []string
	for _, h := range t.Hellos {
		if h.State == "open" {
			hellos = append(hellos, h.Name)
		}
	}
	for _, d := range t.Dates {
		if d.Died {
			continue
		}
		when := ""
		if d.Next == t.Day {
			when = map[bool]string{true: "oggi", false: "today"}[it]
		}
		lines = append(lines, strings.TrimSpace(dateTitle(language, d)+" "+when))
	}
	if n := len(t.Appointments); n > 0 {
		lines = append(lines, t.Appointments[0].Time+" "+t.Appointments[0].Title)
	}
	mine := 0
	for _, p := range t.Promises {
		if p.Who == "me" && p.Day != "" && p.Day <= t.Day {
			mine++
		}
	}
	switch {
	case mine == 1 && it:
		lines = append(lines, "Una promessa per oggi")
	case mine == 1:
		lines = append(lines, "One promise for today")
	case mine > 1 && it:
		lines = append(lines, fmt.Sprintf("%d promesse per oggi", mine))
	case mine > 1:
		lines = append(lines, fmt.Sprintf("%d promises for today", mine))
	}
	if len(hellos) == 0 && len(lines) == 0 {
		return "", ""
	}
	title = "Today"
	if it {
		title = "Oggi"
	}
	if len(hellos) > 0 {
		title = "Say hello to " + strings.Join(hellos, ", ")
		if it {
			title = "Un saluto a " + strings.Join(hellos, ", ")
		}
	}
	return title, strings.TrimSpace(strings.Join(lines[:min(3, len(lines))], "\n"))
}

// meetingOf is the notification before an appointment: the first things open with those in it.
func meetingOf(language string, a store.Appointment, open []store.Matters) (title, body string) {
	var lines []string
	add := func(en, it string, list []store.Matter) {
		if language == "it" {
			en = it
		}
		for _, m := range list {
			if m.Note != nil {
				lines = append(lines, en+m.Note.Text)
			} else if !m.Task.Done {
				lines = append(lines, en+m.Task.Title)
			}
		}
	}
	for _, m := range open {
		add("Talk about: ", "Parlare di: ", m.Talk)
		add("You wait for: ", "Aspetti: ", m.Waiting)
		add("On you: ", "Tocca a te: ", m.Mine)
	}
	for i := range lines {
		lines[i] = shorten(lines[i], 100)
	}
	return a.Time + " " + shorten(a.Title, 100), strings.Join(lines[:min(3, len(lines))], "\n")
}

// shorten cuts a text to at most n characters, at a word when it can.
func shorten(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	cut := string(r[:n])
	if i := strings.LastIndexByte(cut, ' '); i > len(cut)*2/3 {
		cut = cut[:i]
	}
	return cut + "…"
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func nonNil[T any](l []T) []T {
	if l == nil {
		return []T{}
	}
	return l
}
