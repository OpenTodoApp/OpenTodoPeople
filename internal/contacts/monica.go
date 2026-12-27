package contacts

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// Monica's export (version 4: Settings › Export as JSON) holds, inside account.data, lists of a type each with its values;
// a contact holds its own in the same way. What People has no place for is left out.
type monicaList struct {
	Type   string            `json:"type"`
	Count  int               `json:"count"`
	Values []json.RawMessage `json:"values"`
}

type monicaThing struct {
	UUID       string                     `json:"uuid"`
	Properties map[string]json.RawMessage `json:"properties"`
	Data       json.RawMessage            `json:"data"`
}

func (t monicaThing) text(name string) string {
	var s string
	_ = json.Unmarshal(t.Properties[name], &s)
	return strings.TrimSpace(s)
}

func (t monicaThing) lists() []monicaList {
	var all []monicaList
	_ = json.Unmarshal(t.Data, &all)
	return all
}

type monicaDate struct {
	Date       string `json:"date"`
	IsAge      bool   `json:"is_age_based"`
	IsNoYear   bool   `json:"is_year_unknown"`
	Properties *struct {
		Date     string `json:"date"`
		IsAge    bool   `json:"is_age_based"`
		IsNoYear bool   `json:"is_year_unknown"`
	} `json:"properties"`
}

func (t monicaThing) day(name string) string {
	var d monicaDate
	if json.Unmarshal(t.Properties[name], &d) != nil {
		return ""
	}
	if d.Properties != nil {
		d.Date, d.IsAge, d.IsNoYear = d.Properties.Date, d.Properties.IsAge, d.Properties.IsNoYear
	}
	if len(d.Date) < 10 || d.IsAge { // an age is not a day
		return ""
	}
	if d.IsNoYear {
		return "-" + d.Date[4:10]
	}
	return d.Date[:10]
}

// ReadMonica reads Monica's JSON export.
func ReadMonica(data []byte) ([]store.Import, error) {
	var file struct {
		Account *struct {
			Data json.RawMessage `json:"data"`
		} `json:"account"`
	}
	if err := json.Unmarshal(data, &file); err != nil || file.Account == nil {
		return nil, errors.New("this is not Monica's export")
	}
	at := map[string]int{}
	var all []store.Import
	var ties []monicaThing
	var activities []monicaThing
	for _, l := range (monicaThing{Data: file.Account.Data}).lists() {
		for _, raw := range l.Values {
			var t monicaThing
			if json.Unmarshal(raw, &t) != nil {
				continue
			}
			switch l.Type {
			case "contact":
				at[t.UUID] = len(all)
				all = append(all, monicaContact(t))
			case "relationship":
				ties = append(ties, t)
			case "activity":
				activities = append(activities, t)
			}
		}
	}
	for _, t := range ties {
		from, ok1 := at[t.text("contact_is")]
		to, ok2 := at[t.text("of_contact")]
		kind, ok3 := map[string]string{"partner": "partner", "spouse": "spouse", "ex": "ex", "ex_husband": "ex", "ex_wife": "ex", "parent": "parent", "child": "child", "sibling": "sibling",
			"grandparent": "grandparent", "grandchild": "grandchild", "uncle": "auntuncle", "nephew": "niecenephew", "cousin": "cousin",
			"friend": "friend", "bestfriend": "friend", "colleague": "colleague", "boss": "manager", "subordinate": "report", "mentor": "mentor", "protege": "mentee"}[t.text("type")]
		if ok1 && ok2 && ok3 {
			all[to].Ties = append(all[to].Ties, store.ImportTie{To: from, Kind: kind}) // contact_is the kind of of_contact
		}
	}
	for _, a := range activities {
		on := a.text("happened_at")
		if len(on) < 10 {
			continue
		}
		on = on[:10]
		kind, text := "met", strings.TrimSpace(a.text("summary")+"\n"+a.text("description"))
		var with []string
		_ = json.Unmarshal(a.Properties["contacts"], &with)
		for _, id := range with {
			if i, ok := at[id]; ok {
				all[i].Moments = append(all[i].Moments, store.MomentEdit{Kind: &kind, Day: &on, Text: &text})
			}
		}
	}
	if len(all) == 0 {
		return nil, errors.New("there is no contact in this file")
	}
	return all, nil
}

// monicaLife are Monica's life events under the kinds there are here; the others are milestones.
var monicaLife = map[string]string{"new_job": "job", "retirement": "job", "new_school": "study", "study_abroad": "study", "new_relationship": "love", "engagement": "love", "marriage": "love",
	"expecting_a_baby": "child", "new_child": "child", "loss_of_a_loved_one": "loss", "moved": "home", "bought_a_home": "home"}

func monicaContact(t monicaThing) store.Import {
	c := store.Import{UID: t.UUID}
	set := func(to **string, v string) {
		if v != "" {
			*to = &v
		}
	}
	name := strings.Join(strings.Fields(t.text("first_name")+" "+t.text("middle_name")+" "+t.text("last_name")), " ")
	c.Name = &name
	set(&c.Given, strings.TrimSpace(t.text("first_name")+" "+t.text("middle_name")))
	set(&c.Family, t.text("last_name"))
	set(&c.Nickname, t.text("nickname"))
	set(&c.About, t.text("description"))
	set(&c.Role, t.text("job"))
	set(&c.Work, t.text("company"))
	set(&c.HowMet, t.text("first_met_additional_info"))
	set(&c.MetOn, strings.TrimPrefix(t.day("first_met_date"), "-"))
	if c.MetOn != nil && len(*c.MetOn) != 10 {
		c.MetOn = nil
	}
	set(&c.Birthday, t.day("birthdate"))
	var dead bool
	_ = json.Unmarshal(t.Properties["is_dead"], &dead)
	if dead {
		died := t.day("deceased_date")
		if len(died) != 10 {
			died = "yes"
		}
		c.DiedOn = &died
	}
	var tags []string
	_ = json.Unmarshal(t.Properties["tags"], &tags)
	c.Circles = tags
	ways := []store.Way{}
	note := func(kind, text string) {
		if text != "" {
			c.Notes = append(c.Notes, store.NoteEdit{Kind: &kind, Text: &text})
		}
	}
	for _, l := range t.lists() {
		for _, raw := range l.Values {
			var v monicaThing
			if json.Unmarshal(raw, &v) != nil {
				continue
			}
			switch l.Type {
			case "contact_field":
				value := v.text("data")
				kind := "handle"
				if strings.Contains(value, "@") && strings.Contains(value, ".") {
					kind = "email"
				} else if strings.Trim(value, "+0123456789 ()-./") == "" {
					kind = "phone"
				} else if strings.Contains(value, "://") {
					kind = "link"
				}
				ways = append(ways, store.Way{Kind: kind, Value: value})
			case "address":
				lines := []string{v.text("street"), strings.TrimSpace(v.text("postal_code") + " " + v.text("city")), v.text("province"), v.text("country")}
				ways = append(ways, store.Way{Kind: "address", Label: v.text("name"), Value: strings.TrimSpace(strings.Join(strings.FieldsFunc(strings.Join(lines, "\n"), func(r rune) bool { return r == '\n' }), "\n"))})
				if c.Place == nil {
					set(&c.Place, v.text("city"))
				}
			case "note":
				note("remember", v.text("body"))
			case "gift":
				note("gift", strings.TrimSpace(v.text("name")+" "+v.text("comment")))
			case "debt":
				note("remember", v.text("reason"))
			case "life_event":
				if on := v.text("happened_at"); len(on) >= 10 {
					on, text := on[:10], strings.TrimSpace(v.text("name")+"\n"+v.text("note"))
					kind, known := monicaLife[v.text("type")]
					if !known {
						kind = "milestone"
					}
					c.Moments = append(c.Moments, store.MomentEdit{Kind: &kind, Day: &on, Text: &text})
				}
			case "call":
				if on := v.text("called_at"); len(on) >= 10 {
					on, kind, text := on[:10], "call", v.text("content")
					c.Moments = append(c.Moments, store.MomentEdit{Kind: &kind, Day: &on, Text: &text})
				}
			}
		}
	}
	c.Ways = &ways
	return c
}
