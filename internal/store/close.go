package store

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"unicode"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
)

// Choosing whom to keep close: people with no circle and no rhythm, one by one, and those the calendar knows and People does not
// (OpenSpec: closeness).

// Loose is someone who is here and nothing more: in no circle, without a rhythm of their own, not even "none".
type Loose struct {
	Person
	// Next is an appointment with them around these days, if there is one, and Times how many there are.
	Next  *Appointment `json:"next,omitempty"`
	Times int          `json:"times"`
}

func (p Person) loose() bool {
	return len(p.Circles) == 0 && p.Rhythm == nil && !p.Archived && p.DiedOn == ""
}

// LoosePeople lists them, those who seem to matter first: whom the owner meets, then of whom more is known. It says how many
// there are in all.
func (s *Store) LoosePeople(ctx context.Context, today string, most int) ([]Loose, int, error) {
	all, err := s.Dossiers(ctx)
	if err != nil {
		return nil, 0, err
	}
	met, err := s.Appointments(ctx, day.Add(today, -14), day.Add(today, 60))
	if err != nil {
		return nil, 0, err
	}
	list, known := []Loose{}, map[int64]int{}
	for _, d := range all {
		if !d.loose() {
			continue
		}
		l := Loose{Person: d.Person}
		for _, a := range met {
			if slices.ContainsFunc(a.With, func(w Who) bool { return w.ID == d.ID }) {
				l.Times++
				if l.Next == nil || l.Next.Day < today {
					l.Next = &a
				}
			}
		}
		weigh := func(yes bool, n int) {
			if yes {
				known[d.ID] += n
			}
		}
		weigh(true, 5*l.Times+len(d.Ways)+2*len(d.Notes)+2*len(d.Ties))
		weigh(d.Starred, 10)
		weigh(d.Last != "", 5)
		weigh(len(d.Dates) > 0, 3)
		weigh(d.Photo != "", 2)
		list = append(list, l)
	}
	slices.SortStableFunc(list, func(a, b Loose) int { return cmp.Compare(known[b.ID], known[a.ID]) })
	return list[:min(len(list), most)], len(list), nil
}

// Stranger is someone the owner has appointments with, who is not in People.
type Stranger struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Times int    `json:"times"`
	Day   string `json:"day"`
	Title string `json:"title"`
}

// strangersMost is how many guests make an appointment too large to say that the owner knows them.
const strangersMost = 8

// Strangers lists them, whom the owner meets most first. They are only the owner's to see.
func (s *Store) Strangers(ctx context.Context, today string) ([]Stranger, error) {
	if Outside(ctx) {
		return []Stranger{}, nil
	}
	known, _, err := s.Known(ctx)
	if err != nil {
		return nil, err
	}
	not := map[string]bool{}
	err = each(ctx, s.rd, "SELECT lower(value) FROM ways WHERE kind = 'email' UNION SELECT lower(email) FROM owner UNION SELECT lower(login) FROM calendars UNION SELECT email FROM passed", nil, func(scan func(...any) error) error {
		var v string
		err := scan(&v)
		not[v] = true
		return err
	})
	if err != nil {
		return nil, err
	}
	at := map[string]int{}
	list := []Stranger{}
	err = each(ctx, s.rd, "SELECT day, title, emails, names FROM events WHERE emails != '[]' ORDER BY day, time", nil, func(scan func(...any) error) error {
		var on, title, rawMails, rawNames string
		if err := scan(&on, &title, &rawMails, &rawNames); err != nil {
			return err
		}
		var mails []string
		called := map[string]string{}
		if err := json.Unmarshal([]byte(rawMails), &mails); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(rawNames), &called); err != nil {
			return err
		}
		if len(mails) > strangersMost {
			return nil
		}
		for _, m := range mails {
			if m = strings.ToLower(m); not[m] || nobody(m) {
				continue
			}
			i, ok := at[m]
			if !ok {
				name := nameOf(m, called[m])
				if name == "" || len(known.Sure(name)) > 0 {
					not[m] = true
					continue
				}
				i = len(list)
				at[m], list = i, append(list, Stranger{Email: m, Name: name})
			}
			if given := strings.TrimSpace(called[m]); given != "" && !strings.Contains(given, "@") {
				list[i].Name = nameOf(m, given)
			}
			list[i].Times++
			if list[i].Day < today {
				list[i].Day, list[i].Title = on, title
			}
		}
		return nil
	})
	slices.SortStableFunc(list, func(a, b Stranger) int { return cmp.Compare(b.Times, a.Times) })
	return list[:min(len(list), 20)], err
}

// PassStranger says that someone the calendar knows is not to be proposed.
func (s *Store) PassStranger(ctx context.Context, email string) error {
	if email = strings.ToLower(strings.TrimSpace(email)); !strings.Contains(email, "@") || len(email) > 320 {
		return invalid("say which address")
	}
	_, err := s.db.ExecContext(ctx, "INSERT OR IGNORE INTO passed (email) VALUES (?)", email)
	return err
}

// nobody says whether an address is of a room, a calendar or a machine.
func nobody(mail string) bool {
	who, at, _ := strings.Cut(mail, "@")
	return at == "" || strings.HasSuffix(at, "calendar.google.com") || strings.Contains(who, "noreply") || strings.Contains(who, "no-reply")
}

// nameOf is the name an invitation gives, or the one that can be read in the address: marta.ferri is Marta Ferri.
func nameOf(mail, called string) string {
	if called = strings.TrimSpace(called); called != "" && !strings.Contains(called, "@") {
		return clip(called, 200)
	}
	who, _, _ := strings.Cut(mail, "@")
	who, _, _ = strings.Cut(who, "+")
	words := strings.FieldsFunc(who, func(r rune) bool { return !unicode.IsLetter(r) })
	for i, w := range words {
		r := []rune(w)
		words[i] = string(unicode.ToUpper(r[0])) + string(r[1:])
	}
	return strings.Join(words, " ")
}
