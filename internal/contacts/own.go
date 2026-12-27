package contacts

import (
	"encoding/json"
	"errors"
	"slices"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// ReadOwn reads the JSON that People exports: everything there was, for another People. The photos it names are asked of
// photo by their hash, and are not there when it answers nothing.
func ReadOwn(data []byte, photo func(hash string) []byte) (*store.Archive, error) {
	var file struct {
		App     string            `json:"app"`
		Cards   map[int64]string  `json:"cards"`
		Circles []store.Circle    `json:"circles"`
		Fields  []store.Field     `json:"fields"`
		People  []json.RawMessage `json:"people"`
		Moments []store.Moment    `json:"moments"`
		Kinds   []store.Kind      `json:"kinds"`
	}
	if err := json.Unmarshal(data, &file); err != nil || file.App != "OpenTodo People" || len(file.People) == 0 {
		return nil, errors.New("this is not an export of People")
	}
	a := &store.Archive{Circles: file.Circles, Fields: file.Fields, Kinds: file.Kinds}
	circle := map[int64]string{}
	for _, c := range file.Circles {
		circle[c.ID] = c.Name
	}
	at := map[int64]int{}
	ties := make([][]store.Tie, 0, len(file.People))
	for _, raw := range file.People {
		var d store.Dossier
		if json.Unmarshal(raw, &d) != nil || d.Name == "" {
			continue
		}
		// What someone is is what changes them, by the same names.
		im := store.Import{UID: file.Cards[d.ID]}
		im.PersonEdit = store.PersonEdit{Name: &d.Name, Given: &d.Given, Family: &d.Family, Nickname: &d.Nickname, Pronouns: &d.Pronouns, Work: &d.Work, Role: &d.Role, Place: &d.Place,
			Timezone: &d.Timezone, About: &d.About, HowMet: &d.HowMet, MetOn: &d.MetOn, Interests: &d.Interests, Hue: &d.Hue, Starred: &d.Starred, Archived: &d.Archived, DiedOn: &d.DiedOn,
			Rhythm: d.Rhythm, RestUntil: &d.RestUntil, Ways: &d.Ways, Fields: &d.Fields}
		if d.Private { // whoever cannot say so leaves it unsaid
			im.Private = &d.Private
		}
		for _, id := range d.Circles {
			if name := circle[id]; name != "" {
				im.Circles = append(im.Circles, name)
			}
		}
		for _, x := range d.Dates {
			im.Dates = append(im.Dates, store.DateEdit{Kind: &x.Kind, Label: &x.Label, On: new(x.On()), Before: x.Before})
		}
		for _, n := range d.Notes {
			e := store.NoteEdit{Kind: &n.Kind, Text: &n.Text, URL: &n.URL, Topic: &n.Topic, Who: &n.Who, Day: &n.Day, Done: new(n.Done != nil)}
			if n.Private {
				e.Private = &n.Private
			}
			im.Notes = append(im.Notes, e)
		}
		if d.Photo != "" {
			im.Photo = photo(d.Photo)
		}
		at[d.ID] = len(a.People)
		a.People, ties = append(a.People, im), append(ties, d.Ties)
	}
	for i, all := range ties {
		for _, t := range all {
			// Each tie is on both pages: once is enough.
			if to, ok := at[t.Person]; ok && i < to {
				a.People[i].Ties = append(a.People[i].Ties, store.ImportTie{To: to, Kind: t.Kind})
			}
		}
	}
	for _, m := range slices.Backward(file.Moments) { // the first first, as they were written
		k := store.ArchivedMoment{MomentEdit: store.MomentEdit{Kind: &m.Kind, Day: &m.Day, Time: &m.Time, Text: &m.Text, Place: &m.Place}}
		if m.Private {
			k.Private = &m.Private
		}
		for _, w := range m.With {
			if i, ok := at[w.ID]; ok {
				k.With = append(k.With, i)
			}
		}
		for _, p := range m.Photos {
			if data := photo(p.Photo); data != nil {
				k.Photos = append(k.Photos, store.MadePhoto{Whole: data})
			}
		}
		if len(k.With) > 0 {
			a.Moments = append(a.Moments, k)
		}
	}
	return a, nil
}
