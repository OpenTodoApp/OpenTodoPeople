package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"
)

// Demo is the provider of the public demo: a model that is not one. It answers from what it is given, with the very
// words, reaches nothing and costs nothing, and says that it is a demo.
const Demo = "demo"

type demo struct{}

var (
	demoRecord = regexp.MustCompile(`(?s)<person([^>]*)>(.*?)</person>`)
	demoAttr   = regexp.MustCompile(`(\w+)="([^"]*)"`)
)

type demoPerson struct {
	n     int
	name  string
	lines []string
}

func demoPeople(data string) []demoPerson {
	var all []demoPerson
	for _, m := range demoRecord.FindAllStringSubmatch(data, -1) {
		p := demoPerson{}
		for _, a := range demoAttr.FindAllStringSubmatch(m[1], -1) {
			switch a[1] {
			case "n":
				_, _ = fmt.Sscan(a[2], &p.n)
			case "name":
				p.name = html.UnescapeString(a[2])
			}
		}
		for _, l := range strings.Split(html.UnescapeString(m[2]), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				p.lines = append(p.lines, l)
			}
		}
		all = append(all, p)
	}
	return all
}

func (demo) ask(_ context.Context, p Prompt) (string, Tokens, error) {
	it := strings.Contains(p.System, "Italian")
	say := func(en, italian string) string {
		if it {
			return italian
		}
		return en
	}
	people := demoPeople(p.Data)
	var b strings.Builder
	switch p.Task {
	case TaskAsk:
		b.WriteString(say("This is the demo: the AI is pretend, and answers with what is written.", "Questa è la demo: l'AI è finta, e risponde con quello che c'è scritto.") + "\n\n")
		for _, x := range people[:min(3, len(people))] {
			if len(x.lines) > 0 {
				fmt.Fprintf(&b, "%s: %s [%d]\n", x.name, x.lines[0], x.n)
			}
		}
	case TaskBrief:
		for _, x := range people[:min(1, len(people))] {
			for _, l := range x.lines[:min(5, len(x.lines))] {
				b.WriteString("- " + strings.TrimPrefix(l, "- ") + "\n")
			}
		}
		b.WriteString("- " + say("(Demo: a real AI would choose and join these.)", "(Demo: una vera AI sceglierebbe e unirebbe queste cose.)"))
	case TaskDraft:
		name := ""
		if len(people) > 0 {
			name, _, _ = strings.Cut(people[0].name, " ")
		}
		b.WriteString(say("Hi "+name+", it has been a while and I thought of you. How are you? Shall we talk this week?",
			"Ciao "+name+", è un po' che non ci sentiamo e ti ho pensato. Come stai? Ci sentiamo in settimana?"))
	case TaskCapture:
		raw, err := json.Marshal([]map[string]any{{"kind": "remember", "people": []string{}, "text": strings.TrimSpace(strings.TrimPrefix(p.Ask, "Sentence: "))}})
		return string(raw), Tokens{}, err
	default:
		b.WriteString("OK")
	}
	return strings.TrimSpace(b.String()), Tokens{}, nil
}
