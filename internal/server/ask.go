package server

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/ai"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/capture"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/names"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// What the AI does (OpenSpec: assistant): it answers a question from what is written here, prepares for seeing someone,
// drafts a message and reads a note. It only reads and writes text back: nothing is kept, and nothing is ever sent. What is
// private does not exist for it, whoever asks.

const (
	askWhole = 12  // people given with everything known of them
	askLines = 400 // and others in a line each
)

// forAI is ctx as the AI sees: nothing private.
func forAI(ctx context.Context) context.Context {
	return store.As(ctx, store.Actor{Name: "AI", Outside: true})
}

var errKept = &failure{http.StatusConflict, "private", "This person is kept from the AI."}

var citation = regexp.MustCompile(`\[(\d{1,3})\]`)

type askSource struct {
	N      int       `json:"n"`
	Person store.Who `json:"person"`
}

func (s *Server) ask(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Question string `json:"question"`
		Lang     string `json:"lang"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	in.Question = strings.TrimSpace(in.Question)
	if in.Question == "" || len([]rune(in.Question)) > 500 {
		return errQuestion
	}
	m, _, err := s.model(r.Context(), v)
	if err != nil {
		return err
	}
	ctx := forAI(r.Context())
	records, who, err := s.material(ctx, in.Question)
	if err != nil {
		return err
	}
	if len(who) == 0 {
		return errNobody
	}
	answer, err := s.complete(r.Context(), m, ai.Prompt{
		System: "You help someone remember the people in their life, using only the material given, which is what they wrote themselves. " +
			"Cite every claim with the number of its person in square brackets, such as [2]. If the material does not answer the question, say so in one sentence. " +
			"Never rank or judge people or friendships. Be brief and warm: a few short sentences or a short list, plain text without headings. " +
			"Today is " + s.today(ctx) + ". Answer in " + languageName[lang(in.Lang)] + ".",
		Data: records,
		Ask:  "Question: " + in.Question,
		Task: ai.TaskAsk,
	})
	if err != nil {
		return err
	}
	used, seen := []askSource{}, map[int]bool{}
	for _, m := range citation.FindAllStringSubmatch(answer, -1) {
		if n, _ := strconv.Atoi(m[1]); n > 0 && n <= len(who) && !seen[n] {
			seen[n] = true
			used = append(used, askSource{n, who[n-1]})
		}
	}
	s.answer(w, http.StatusOK, map[string]any{"answer": answer, "sources": used})
	return nil
}

var errNobody = &failure{http.StatusUnprocessableEntity, "nobody", "There is nobody here yet to answer about."}

// material is what a question is answered from: everything of the people it names or whose notes have its words, and a line
// for each of the others.
func (s *Server) material(ctx context.Context, question string) (string, []store.Who, error) {
	known, people, err := s.Store.Known(ctx)
	if err != nil {
		return "", nil, err
	}
	var first []int64
	add := func(id int64) {
		if _, ok := people[id]; ok && !slices.Contains(first, id) {
			first = append(first, id)
		}
	}
	for _, m := range known.Find(question) {
		add(m.ID)
		for _, o := range m.Others {
			add(o)
		}
	}
	today := s.today(ctx)
	for _, word := range strings.FieldsFunc(question, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len([]rune(word)) < 4 || len(first) > 3*askWhole {
			continue
		}
		found, err := s.Store.Find(ctx, word, today, askWhole)
		if err != nil {
			return "", nil, err
		}
		for _, p := range found.People {
			add(p.ID)
		}
		for _, n := range found.Notes {
			add(n.Person)
		}
		for _, m := range found.Moments {
			for _, w := range m.With {
				add(w.ID)
			}
		}
	}
	circles, err := s.circleNames(ctx)
	if err != nil {
		return "", nil, err
	}
	var data strings.Builder
	var who []store.Who
	for _, id := range first[:min(len(first), askWhole)] {
		p := people[id]
		who = append(who, store.Who{ID: id, Name: p.Name, Photo: p.Photo, Hue: p.Hue})
		rec, err := s.whole(ctx, id, len(who), 12, circles)
		if err != nil {
			return "", nil, err
		}
		data.WriteString(rec.String())
	}
	var rest []store.Person
	for id, p := range people {
		if !slices.Contains(first[:min(len(first), askWhole)], id) {
			rest = append(rest, p)
		}
	}
	slices.SortFunc(rest, func(a, b store.Person) int { return cmp.Or(cmp.Compare(b.Last, a.Last), cmp.Compare(a.ID, b.ID)) })
	for _, p := range rest[:min(len(rest), askLines)] {
		who = append(who, store.Who{ID: p.ID, Name: p.Name, Photo: p.Photo, Hue: p.Hue})
		data.WriteString(brief(p, len(who), circles).String())
	}
	return data.String(), who, nil
}

func (s *Server) circleNames(ctx context.Context) (map[int64]string, error) {
	list, err := s.Store.Circles(ctx)
	name := map[int64]string{}
	for _, c := range list {
		name[c.ID] = c.Name
	}
	return name, err
}

// brief is someone in a line.
func brief(p store.Person, n int, circles map[int64]string) ai.Record {
	return ai.Record{Tag: "person", N: n, Attrs: [][2]string{{"name", p.Name}, {"pronouns", p.Pronouns}, {"circles", strings.Join(circleList(p.Circles, circles), ", ")},
		{"work", strings.TrimSpace(p.Role + " " + p.Work)}, {"place", p.Place}, {"interests", strings.Join(p.Interests, ", ")}, {"last", p.Last}, {"died", p.DiedOn}}}
}

// whole is someone with everything the AI may know.
func (s *Server) whole(ctx context.Context, id int64, n, moments int, circles map[int64]string) (ai.Record, error) {
	d, err := s.Store.Dossier(ctx, id)
	if err != nil {
		return ai.Record{}, err
	}
	rec := brief(d.Person, n, circles)
	var b strings.Builder
	line := func(label, text string) {
		if text != "" {
			b.WriteString(label + ": " + shorten(text, 600) + "\n")
		}
	}
	line("About", d.About)
	line("How they met", strings.TrimSpace(d.HowMet+" "+d.MetOn))
	for _, x := range d.Dates {
		line(cmp.Or(x.Label, x.Kind), x.On())
	}
	for _, t := range d.Ties {
		line(t.Kind, t.Name)
	}
	label := map[string]string{"remember": "Remember", "next": "To talk about next time", "gift": "Gift idea"}
	for _, x := range d.Notes {
		if x.Done != nil {
			continue
		}
		l := label[x.Kind]
		if x.Kind == "promise" {
			l = "I promised"
			if x.Who == "them" {
				l = "They promised"
			}
		}
		line(l, strings.TrimSpace(x.Text+" "+x.Day))
	}
	fields, err := s.Store.Fields(ctx)
	if err != nil {
		return rec, err
	}
	for _, f := range fields {
		line(f.Name, d.Fields[f.ID])
	}
	life, _, err := s.Store.Moments(ctx, store.MomentFilter{Person: id, Life: new(true), Most: 30})
	if err != nil {
		return rec, err
	}
	for _, m := range life {
		line("In their life, "+m.Day+" "+lifeWords[m.Kind], strings.TrimSpace(m.Text+" "+m.Place)+".")
	}
	list, _, err := s.Store.Moments(ctx, store.MomentFilter{Person: id, Life: new(false), Most: moments})
	if err != nil {
		return rec, err
	}
	for _, m := range list {
		line(m.Day+" "+m.Kind, cmp.Or(strings.TrimSpace(m.Text+" "+m.Place), "nothing written"))
	}
	rec.Text = b.String()
	return rec, nil
}

// lifeWords say to the AI what the kinds of someone's life are.
var lifeWords = map[string]string{"home": "moved", "job": "work", "study": "studies", "love": "love", "child": "a child", "loss": "a loss", "milestone": "a milestone"}

// aboutOne is the material about one person, for whom the AI is asked.
func (s *Server) aboutOne(r *http.Request) (string, error) {
	id, err := pathID(r)
	if err != nil {
		return "", err
	}
	if _, err := s.Store.PersonByID(r.Context(), id); err != nil {
		return "", err
	}
	ctx := forAI(r.Context())
	circles, err := s.circleNames(ctx)
	if err != nil {
		return "", err
	}
	rec, err := s.whole(ctx, id, 1, 15, circles)
	if errors.Is(err, store.ErrNotFound) {
		return "", errKept
	}
	return rec.String(), err
}

// brief prepares the owner for seeing or calling someone.
func (s *Server) brief(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Lang string `json:"lang"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	data, err := s.aboutOne(r)
	if err != nil {
		return err
	}
	m, _, err := s.model(r.Context(), v)
	if err != nil {
		return err
	}
	out, err := s.complete(r.Context(), m, ai.Prompt{
		System: "You prepare someone who is about to see or call a person they know, using only the material given. Write three to six lines, each starting with “- ”: " +
			"what they last spoke of, what was promised either way, what to ask about, dates coming up. Nothing that is not in the material, no advice on the relationship, no headings. " +
			"Today is " + s.today(r.Context()) + ". Write in " + languageName[lang(in.Lang)] + ".",
		Data: data, Ask: "Prepare me.", Quick: true, Task: ai.TaskBrief,
	})
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]string{"brief": out})
	return nil
}

// draft writes a message for the owner to send themselves, or not.
func (s *Server) draft(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		// About is what the message is for, in the owner's words; empty is only to say hello.
		About string `json:"about"`
		Lang  string `json:"lang"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	in.About = strings.TrimSpace(in.About)
	if len([]rune(in.About)) > 500 {
		return errQuestion
	}
	data, err := s.aboutOne(r)
	if err != nil {
		return err
	}
	m, _, err := s.model(r.Context(), v)
	if err != nil {
		return err
	}
	out, err := s.complete(r.Context(), m, ai.Prompt{
		System: "You draft a short personal message that someone will read, change and send themselves to a person they know. Two to four sentences, in the plain words of a friend: " +
			"no flattery, no clichés, no subject line, no placeholders, no signature. Use at most one or two things from the material, only those natural to mention, and never say that notes are kept. " +
			"Answer with the message only, in " + languageName[lang(in.Lang)] + " unless the request names another language. Today is " + s.today(r.Context()) + ".",
		Data: data, Ask: "The message is: " + cmp.Or(in.About, "to say hello after a while"), Quick: true, Task: ai.TaskDraft,
	})
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]string{"draft": out})
	return nil
}

var errUnread = &failure{http.StatusBadGateway, "ai_unread", "The AI answered something that could not be read. Write it yourself, or try again."}

// captureWithAI reads a note with the owner's AI. It is given the note and today's date only: names are found here.
func (s *Server) captureWithAI(ctx context.Context, text string, known *names.Known, with []int64, today string) ([]capture.Item, error) {
	m, _, err := s.model(ctx, nil)
	if err != nil {
		return nil, err
	}
	out, err := s.complete(ctx, m, ai.Prompt{
		System: `You read a note someone wrote about people they know, and split it into things to keep. Answer with a JSON array only, no other text:
[{"kind": "moment" | "promise" | "remember" | "next" | "gift" | "birthday", "people": ["names as written"], "text": "", "day": "YYYY-MM-DD" or "", "time": "HH:MM" or "", "moment": "met" | "call" | "video" | "message" | "email" | "letter" | "gift" | "other" | "home" | "job" | "study" | "love" | "child" | "loss" | "milestone", "who": "me" | "them", "on": "YYYY-MM-DD" or "--MM-DD"}]
"moment" is something that happened together; or, with "home" (moved), "job", "study", "love" (together, married), "child", "loss" or "milestone", something that changed in their life; "promise" something to do for them, or that they will do ("who" says which); "remember" a fact about them; "next" something to talk about next time; "gift" an idea for a present; "birthday" gives "on".
Keep the person's own words and language in "text", short. Leave "day" out when the note has none. Never invent. Today is ` + today + " (" + day.Weekday(today).String() + ").",
		Ask: "Sentence: " + text, Quick: true, Task: ai.TaskCapture,
	})
	if err != nil {
		return nil, err
	}
	var read []struct {
		Kind, Text, Day, Time, Moment, Who, On string
		People                                 []string
	}
	start, end := strings.Index(out, "["), strings.LastIndex(out, "]")
	if start < 0 || end < start || json.Unmarshal([]byte(out[start:end+1]), &read) != nil {
		return nil, errUnread
	}
	var items []capture.Item
	for _, x := range read[:min(len(read), 20)] {
		if !slices.Contains([]string{"moment", "promise", "remember", "next", "gift", "birthday"}, x.Kind) {
			continue
		}
		it := capture.Item{Kind: x.Kind, People: []int64{}, Unsure: []capture.Choice{}, New: []string{}, Text: strings.TrimSpace(x.Text)}
		for _, name := range x.People {
			found := known.Find(name)
			switch {
			case len(found) == 0:
				if name = strings.TrimSpace(name); name != "" {
					it.New = append(it.New, name)
				}
			case len(found[0].Others) > 0:
				it.Unsure = append(it.Unsure, capture.Choice{Word: name, IDs: append([]int64{found[0].ID}, found[0].Others...)})
			case !slices.Contains(it.People, found[0].ID):
				it.People = append(it.People, found[0].ID)
			}
		}
		if len(it.People)+len(it.New)+len(it.Unsure) == 0 {
			it.People = append(it.People, with...)
		}
		if day.Valid(x.Day) {
			it.Day = x.Day
		}
		if len(x.Time) == 5 {
			it.Time = x.Time
		}
		switch x.Kind {
		case "moment":
			it.Moment = "met"
			if slices.Contains(store.Kinds, x.Moment) || store.IsLife(x.Moment) {
				it.Moment = x.Moment
			}
			it.Day = cmp.Or(it.Day, today)
		case "promise":
			it.Who = "me"
			if x.Who == "them" {
				it.Who = "them"
			}
		case "birthday":
			if _, _, _, err := store.ParseOn(x.On); err != nil {
				continue
			}
			it.On = x.On
		}
		items = append(items, it)
	}
	return items, nil
}
