package capture

import (
	"fmt"
	"strings"
	"testing"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/names"
)

// 27 December 2026 is a Sunday.
func TestRead(t *testing.T) {
	known := names.New([]names.Person{{ID: 1, Name: "Marta Bianchi"}, {ID: 2, Name: "Luca Rossi"}, {ID: 3, Name: "Luca Verdi"}, {ID: 4, Name: "Zoë", Nicknames: "Zozo"}})
	show := func(items []Item) string {
		var out []string
		for _, i := range items {
			who := fmt.Sprint(i.People)
			for _, u := range i.Unsure {
				who += "?" + u.Word
			}
			for _, n := range i.New {
				who += "+" + n
			}
			out = append(out, strings.Join(strings.Fields(strings.Join([]string{i.Kind, i.Moment, i.Who, who, i.Day, i.Time, i.On, "'" + i.Text + "'"}, " ")), " "))
		}
		return strings.Join(out, " | ")
	}
	for text, want := range map[string]string{
		"Coffee with Marta yesterday, she is moving to Lisbon; remind me to send her the book on Friday": "moment met [1] 2026-12-26 'Coffee with Marta, she is moving to Lisbon' | promise me [1] 2027-01-01 'Send her the book'",
		"Coffee with Marta yesterday, and remind me to call her in two weeks":                            "moment met [1] 2026-12-26 'Coffee with Marta' | promise me [1] 2027-01-10 'Call her'",
		"Ieri sera cena con Marta e Zoë alle 20:30":                                                      "moment met [1 4] 2026-12-26 20:30 'Cena con Marta e Zoë'",
		"Ho chiamato Marta venerdì, ricordami di mandarle le foto entro il 3 gennaio":                    "moment call [1] 2026-12-25 'Ho chiamato Marta' | promise me [1] 2027-01-03 'Mandarle le foto'",
		"Visto Marta venerdì scorso":                                                                     "moment met [1] 2026-12-25 'Visto Marta'",
		"Lunch with Luca":                                                                                "moment met []?Luca 2026-12-27 'Lunch with Luca'",
		"Lunch with Ada Lovelace and Marta last Friday at 1pm":                                           "moment met [1]+Ada Lovelace 2026-12-25 13:00 'Lunch with Ada Lovelace and Marta'",
		"met Bob, Carol and Dan 3 days ago":                                                              "moment met []+Bob+Carol+Dan 2026-12-24 'Met Bob, Carol and Dan'",
		"Marta's birthday is April 12":                                                                   "birthday [1] --04-12 ''",
		"Il compleanno di Marta è il 12 aprile 1986":                                                     "birthday [1] 1986-04-12 ''",
		"Gift idea for Marta: a sailing course":                                                          "gift [1] 'A sailing course'",
		"Next time ask Marta about the new job":                                                          "next [1] 'Marta about the new job'",
		"Remember that Marta is allergic to nuts":                                                        "remember [1] 'Marta is allergic to nuts'",
		"Marta promised me a recipe":                                                                     "promise them [1] 'A recipe'",
		"video call with Zozo on 3 December":                                                             "moment video [4] 2026-12-03 'Video call with Zozo'",
		"Emailed Marta 24/12":                                                                            "moment email [1] 2026-12-24 'Emailed Marta'",
		"Dinner with Marta on March 3":                                                                   "moment met [1] 2026-03-03 'Dinner with Marta'",
		"nothing about anyone":                                                                           "moment met [9] 2026-12-27 'Nothing about anyone'",
		"Coffee with Marta yesterday. I will send her the photos by Friday. Next time ask about the marathon": "moment met [1] 2026-12-26 'Coffee with Marta' | promise me [1] 2027-01-01 'Send her the photos' | next [1] 'The marathon'",
		"I’ll lend Marta the tent":                              "promise me [1] 'Lend Marta the tent'",
		"Caffè con Marta ieri, le mando il libro entro venerdì": "moment met [1] 2026-12-26 'Caffè con Marta' | promise me [1] 2027-01-01 'Le mando il libro'",
		"Porterò il vino a Marta sabato":                        "promise me [1] 2027-01-02 'Porterò il vino a Marta'",
		"  ;\n ":                                                "",
	} {
		if got := show(Read(text, known, []int64{9}, "2026-12-27")); got != want {
			t.Errorf("%s\n got  %s\n want %s", text, got, want)
		}
	}
}
