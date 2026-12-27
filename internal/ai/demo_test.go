package ai

import (
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	m, err := New(Config{Provider: Demo}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	data := Record{Tag: "person", N: 1, Attrs: [][2]string{{"name", "Marta <Rossi>"}}, Text: "Last spoke in March\nRemember: likes \"jazz\""}.String()
	ask, _ := m.Complete(t.Context(), Prompt{System: "Answer in Italian.", Data: data, Ask: "Question: who?", Task: TaskAsk})
	if !strings.HasPrefix(ask, "Questa è la demo") || !strings.Contains(ask, "Marta <Rossi>: Last spoke in March [1]") {
		t.Errorf("ask %q", ask)
	}
	if brief, _ := m.Complete(t.Context(), Prompt{Data: data, Task: TaskBrief}); !strings.HasPrefix(brief, "- Last spoke in March\n- Remember: likes \"jazz\"\n") {
		t.Errorf("brief %q", brief)
	}
	if draft, _ := m.Complete(t.Context(), Prompt{Data: data, Task: TaskDraft}); !strings.HasPrefix(draft, "Hi Marta,") {
		t.Errorf("draft %q", draft)
	}
	if ok, _ := m.Complete(t.Context(), Prompt{Task: TaskTest}); ok != "OK" {
		t.Errorf("test %q", ok)
	}
}
