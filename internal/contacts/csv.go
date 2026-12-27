package contacts

import (
	"encoding/csv"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/names"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// Table is a CSV file, with what each column was taken for. The person can say otherwise.
type Table struct {
	Kind    string     `json:"kind"` // google, outlook, linkedin, csv
	Header  []string   `json:"header"`
	Columns []string   `json:"columns"` // one of Targets for each, "" to leave it out
	Sample  [][]string `json:"sample"`
	Rows    int        `json:"rows"`
	rows    [][]string
}

// Targets are what a column can be.
var Targets = []string{"name", "given", "family", "nickname", "pronouns", "work", "role", "place", "about", "howMet", "metOn", "birthday",
	"email", "phone", "address", "link", "circles", "interests", "remember", "lastMoment", "timezone"}

// ReadTable reads a CSV file, separated by commas, semicolons or tabs.
func ReadTable(data []byte) (*Table, error) {
	text := decode(data)
	// LinkedIn puts a few lines of notes before the table.
	if i := strings.Index(text, "First Name,Last Name,"); i > 0 && strings.HasPrefix(text, "Notes:") {
		text = text[i:]
	}
	first, _, _ := strings.Cut(text, "\n")
	comma := ','
	for _, c := range []rune{';', '\t'} {
		if strings.Count(first, string(c)) > strings.Count(first, string(comma)) {
			comma = c
		}
	}
	r := csv.NewReader(strings.NewReader(text))
	r.Comma, r.FieldsPerRecord, r.LazyQuotes = comma, -1, true
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("this is not a CSV file: %w", err)
	}
	rows = slices.DeleteFunc(rows, func(r []string) bool { return strings.TrimSpace(strings.Join(r, "")) == "" })
	if len(rows) < 2 {
		return nil, fmt.Errorf("the file has no rows")
	}
	if len(rows[0]) > 500 {
		return nil, fmt.Errorf("the file has too many columns")
	}
	t := &Table{Kind: "csv", Header: rows[0], Columns: make([]string, len(rows[0])), rows: rows[1:], Rows: len(rows) - 1}
	for i, h := range rows[0] {
		t.Header[i] = strings.TrimSpace(h)
		t.Columns[i] = target(t.Header[i])
	}
	t.Sample = t.rows[:min(3, len(t.rows))]
	has := func(h string) bool { return slices.Contains(t.Header, h) }
	switch {
	case has("Connected On"):
		t.Kind = "linkedin"
		for i, h := range t.Header {
			if h == "Connected On" {
				t.Columns[i] = "metOn"
			}
		}
	case has("Group Membership") || has("Labels") && has("E-mail 1 - Value"):
		t.Kind = "google"
	case has("E-mail Address") && has("First Name"):
		t.Kind = "outlook"
	}
	return t, nil
}

func decode(b []byte) string {
	if len(b) > 1 && (b[0] == 0xFF && b[1] == 0xFE || b[0] == 0xFE && b[1] == 0xFF) {
		var u []uint16
		for i := 2; i+1 < len(b); i += 2 {
			if b[0] == 0xFF {
				u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
			} else {
				u = append(u, uint16(b[i+1])|uint16(b[i])<<8)
			}
		}
		return string(utf16.Decode(u))
	}
	s := strings.TrimPrefix(string(b), "\ufeff")
	if !utf8.ValidString(s) {
		return latin1(b)
	}
	return s
}

var numbered = regexp.MustCompile(`^(e-?mail|phone|address|website|custom field|relation|event|organization)( address| number)? ?(\d+)?( - (value|formatted|name|title))?$`)

var headers = map[string]string{
	"name": "name", "full name": "name", "display name": "name", "nome completo": "name", "nominativo": "name", "contact": "name",
	"first name": "given", "given name": "given", "nome": "given", "firstname": "given",
	"last name": "family", "family name": "family", "surname": "family", "cognome": "family", "lastname": "family",
	"nickname": "nickname", "soprannome": "nickname", "pronouns": "pronouns", "pronomi": "pronouns",
	"company": "work", "organization name": "work", "organization 1 - name": "work", "organisation": "work", "azienda": "work", "employer": "work",
	"position": "role", "job title": "role", "title": "role", "organization title": "role", "organization 1 - title": "role", "ruolo": "role",
	"city": "place", "home city": "place", "address 1 - city": "place", "location": "place", "citta": "place", "place": "place",
	"notes": "about", "note": "about", "description": "about",
	"birthday": "birthday", "compleanno": "birthday", "date of birth": "birthday", "data di nascita": "birthday", "birthdate": "birthday",
	"email": "email", "e-mail": "email", "e-mail address": "email", "email address": "email", "e-mail 2 address": "email", "e-mail 3 address": "email",
	"phone": "phone", "mobile phone": "phone", "home phone": "phone", "business phone": "phone", "telefono": "phone", "cellulare": "phone", "mobile": "phone", "phone number": "phone",
	"address": "address", "home street": "address", "indirizzo": "address",
	"url": "link", "website": "link", "web page": "link", "sito": "link", "linkedin": "link",
	"labels": "circles", "group membership": "circles", "tags": "circles", "groups": "circles", "categories": "circles", "gruppi": "circles", "cerchie": "circles", "circles": "circles",
	"interests": "interests", "interessi": "interests", "hobbies": "interests",
	"met on": "metOn", "how we met": "howMet", "how you met": "howMet", "come vi siete conosciuti": "howMet",
	"last contacted": "lastMoment", "last contact": "lastMoment", "last spoke": "lastMoment", "ultimo contatto": "lastMoment", "time zone": "timezone",
}

func target(header string) string {
	h := names.Fold(header)
	if t := headers[h]; t != "" {
		return t
	}
	if m := numbered.FindStringSubmatch(h); m != nil && m[5] != "name" && m[5] != "title" {
		switch m[1] {
		case "email", "e-mail":
			return "email"
		case "phone":
			return "phone"
		case "website":
			return "link"
		case "address":
			if m[5] == "formatted" || m[5] == "" {
				return "address"
			}
		}
	}
	return ""
}

// People makes the people of a table, each column read as said.
func (t *Table) People(today string) []store.Import {
	all := make([]store.Import, 0, len(t.rows))
	for _, row := range t.rows {
		var c store.Import
		ways := []store.Way{}
		for i, v := range row {
			v = strings.TrimSpace(v)
			if i >= len(t.Columns) || v == "" || t.Columns[i] == "" {
				continue
			}
			set := func(to **string) {
				if *to == nil {
					*to = &v
				} else {
					both := **to + "\n" + v
					*to = &both
				}
			}
			many := func() []string {
				return strings.FieldsFunc(strings.ReplaceAll(v, " ::: ", ";"), func(r rune) bool { return r == ';' || r == ',' })
			}
			switch target := t.Columns[i]; target {
			case "name":
				set(&c.Name)
			case "given":
				set(&c.Given)
			case "family":
				set(&c.Family)
			case "nickname":
				set(&c.Nickname)
			case "pronouns":
				set(&c.Pronouns)
			case "work":
				if c.Work == nil {
					c.Work = &v
				}
			case "role":
				if c.Role == nil {
					c.Role = &v
				}
			case "place":
				if c.Place == nil {
					c.Place = &v
				}
			case "timezone":
				if _, err := time.LoadLocation(v); err == nil {
					c.Timezone = &v
				}
			case "about":
				set(&c.About)
			case "howMet":
				set(&c.HowMet)
			case "metOn":
				if on := readDay(v); on != "" {
					c.MetOn = &on
				}
			case "birthday":
				if on := readDay(v); on != "" {
					c.Birthday = &on
				}
			case "lastMoment":
				if on := readDay(v); len(on) == 10 && on[0] != '-' && on <= today {
					kind, none := "met", ""
					c.Moments = append(c.Moments, store.MomentEdit{Kind: &kind, Day: &on, Text: &none})
				}
			case "remember":
				c.Notes = append(c.Notes, store.NoteEdit{Text: &v})
			case "email", "phone", "link", "address":
				// Google writes several in one cell.
				for one := range strings.SplitSeq(v, " ::: ") {
					ways = append(ways, store.Way{Kind: target, Label: t.label(row, i), Value: one})
				}
			case "circles":
				for _, g := range many() {
					if g = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(g), "* ")); g != "" && !strings.EqualFold(g, "myContacts") {
						c.Circles = append(c.Circles, g)
					}
				}
			case "interests":
				list := many()
				c.Interests = &list
			}
		}
		c.Ways = &ways
		if c.Name == nil {
			n := strings.TrimSpace(or(c.Given) + " " + or(c.Family))
			if n == "" {
				n = or(c.Work)
			}
			if n == "" && len(ways) > 0 {
				n = ways[0].Value
			}
			c.Name = &n
		}
		all = append(all, c)
	}
	return all
}

// label is what Google writes in the column before: "Phone 1 - Type" or "Phone 1 - Label".
func (t *Table) label(row []string, i int) string {
	if i > 0 && (strings.HasSuffix(t.Header[i-1], " - Type") || strings.HasSuffix(t.Header[i-1], " - Label")) {
		return strings.ToLower(strings.TrimSpace(strings.TrimPrefix(row[i-1], "* ")))
	}
	h := strings.ToLower(t.Header[i])
	switch {
	case strings.HasPrefix(h, "mobile"), h == "cellulare":
		return "mobile"
	case strings.HasPrefix(h, "home "):
		return "home"
	case strings.HasPrefix(h, "business "):
		return "work"
	}
	return ""
}

// readDay reads a day as files write it: 2024-06-30, 30 Jun 2024, 30/06/2024, --06-30, 2024.
func readDay(s string) string {
	s = strings.TrimSpace(s)
	if y, m, d, err := store.ParseOn(strings.Replace(s, " --", "--", 1)); err == nil {
		return store.Date{Year: y, Month: m, Day: d}.On()
	}
	for _, layout := range []string{"02 Jan 2006", "2 January 2006", "Jan 2, 2006", "January 2, 2006", "02/01/2006", "2/1/2006", "1/2/2006", "02.01.2006", "2.1.2006", "2006/01/02", time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return ""
}
