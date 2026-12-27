package store

import (
	"context"
	"encoding/hex"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

func hexHash(data []byte) string { return hex.EncodeToString(hash(string(data)))[:32] }

// Import is someone read from a file or an address book, with what it says of them.
type Import struct {
	PersonEdit
	UID       string
	PhotoType string
	Photo     []byte
	Circles   []string // by name; made when there are none
	Dates     []DateEdit
	Notes     []NoteEdit
	Moments   []MomentEdit // People is not read: they are with this person, and with those in With
	Ties      []ImportTie
}

// ImportTie is a tie with another of the same import, by its place there.
type ImportTie struct {
	To   int
	Kind string
}

// Archive is everything another People kept: its people, and what is not of one of them alone.
type Archive struct {
	People  []Import
	Circles []Circle
	// Fields are those the Fields of its people speak of, by their id there.
	Fields  []Field
	Moments []ArchivedMoment
	// Kinds are the owner's own kinds of moment, for whoever imports it to add first.
	Kinds []Kind
}

// ArchivedMoment is a moment with people of the same archive, by their place there.
type ArchivedMoment struct {
	MomentEdit
	With   []int
	Photos []MadePhoto
}

// MadePhoto is a photo of a moment as it is kept, twice. One without Small is not made yet, and is not kept.
type MadePhoto struct {
	Type          string
	Whole, Small  []byte
	Width, Height int
}

// Imported says what an import did, or would do.
type Imported struct {
	Added int `json:"added"`
	// Filled are the people already there that it said something new about.
	Filled int `json:"filled"`
	Same   int `json:"same"`
	// Skipped are those that could not be kept, with why, at most twenty.
	Skipped []string `json:"skipped"`
	Change  int64    `json:"change,omitempty"`
}

var errDry = errors.New("only trying")

// ImportPeople adds the people of an import as one change, which one Undo takes back. Someone already there (the same
// card, email address, or name when nothing says otherwise) only gains what they did not have: nothing is overwritten.
// When dry, nothing is kept and only the count is told.
func (s *Store) ImportPeople(ctx context.Context, list []Import, what string, dry bool, now time.Time) (*Imported, error) {
	return s.ImportArchive(ctx, &Archive{People: list}, what, dry, now)
}

// ImportArchive is ImportPeople with the circles, the fields and the moments of all of them.
func (s *Store) ImportArchive(ctx context.Context, a *Archive, what string, dry bool, now time.Time) (*Imported, error) {
	list := a.People
	images := make([]image, len(a.Moments))
	for i, m := range a.Moments {
		if im, err := s.momentColumns(ctx, m.MomentEdit); err == nil && m.Kind != nil && m.Day != nil && (len(*m.Day) == 10 || IsLife(*m.Kind)) {
			images[i] = im // one that cannot be read is left out
		}
	}
	done := &Imported{Skipped: []string{}}
	if len(list) > 20_000 {
		return nil, invalid("at most 20000 people at once")
	}
	people, err := s.Dossiers(As(ctx, Actor{})) // someone private is there too, and is not added again
	if err != nil {
		return nil, err
	}
	byUID, byMail, byName := map[string]*Dossier{}, map[string]*Dossier{}, map[string][]*Dossier{}
	for i := range people {
		d := &people[i]
		byUID[d.UID] = d
		for _, w := range d.Ways {
			if w.Kind == "email" {
				byMail[strings.ToLower(w.Value)] = d
			}
		}
		byName[nameKey(d.Name)] = append(byName[nameKey(d.Name)], d)
	}
	done.Change, err = s.change(ctx, now, what, func(c *Change) error {
		circles := map[string]int64{}
		fields, err := c.importOrder(a, circles)
		if err != nil {
			return err
		}
		ids := make([]int64, len(list))
		for i := range list {
			im := &list[i]
			im.Fields = translated(im.Fields, fields)
			rows := len(c.rows)
			known := match1(im, byUID, byMail, byName)
			id, err := c.importOne(im, known, circles)
			var bad Invalid
			if errors.As(err, &bad) && len(c.rows) == rows {
				if len(done.Skipped) < 20 {
					done.Skipped = append(done.Skipped, strings.TrimSpace(deref(im.Name)+": "+bad.Error()))
				}
				continue
			} else if err != nil {
				return err
			}
			ids[i] = id
			switch {
			case known == nil:
				done.Added++
			case len(c.rows) > rows:
				done.Filled++
			default:
				done.Same++
			}
		}
		for i, im := range list {
			for _, t := range im.Ties {
				if t.To >= 0 && t.To < len(ids) && ids[i] != 0 && ids[t.To] != 0 && ids[i] != ids[t.To] {
					if _, err := c.addTie(ids[i], ids[t.To], t.Kind); err != nil {
						return err
					}
				}
			}
		}
		if err := c.importMoments(a, images, ids, dry); err != nil {
			return err
		}
		c.label = strconv.Itoa(done.Added + done.Filled)
		if dry {
			return errDry
		}
		return nil
	})
	if errors.Is(err, errDry) {
		err = nil
	}
	return done, err
}

// importOrder makes the circles and the fields of an archive that are not here, and says which field here each one is.
func (c *Change) importOrder(a *Archive, circles map[string]int64) (map[int64]int64, error) {
	for _, x := range a.Circles {
		had := len(c.rows)
		id, err := c.circleNamed(x.Name, circles)
		if err != nil {
			return nil, err
		}
		if len(c.rows) == had || id == 0 {
			continue // it was here: it stays as it is
		}
		im, err := CircleEdit{Hue: &x.Hue, Rhythm: &x.Rhythm}.columns()
		if err != nil {
			return nil, err
		}
		if err := c.update("circles", id, im); err != nil {
			return nil, err
		}
	}
	fields := map[int64]int64{}
	for _, f := range a.Fields {
		ids, err := c.ids("SELECT id FROM fields WHERE name = ? AND kind = ?", f.Name, f.Kind)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			taken, err := c.ids("SELECT id FROM fields WHERE name = ?", f.Name)
			if err != nil {
				return nil, err
			}
			if len(taken) > 0 || !slices.Contains(FieldKinds, f.Kind) {
				continue // the same name for something else: it is left out
			}
			im, err := FieldEdit{Name: &f.Name, Options: &f.Options}.columns()
			if err != nil {
				return nil, err
			}
			im["kind"] = f.Kind
			var position int
			if err := c.tx.QueryRowContext(c.ctx, "SELECT coalesce(max(position), -1) + 1 FROM fields").Scan(&position); err != nil {
				return nil, err
			}
			im["position"] = position
			id, err := c.insert("fields", im)
			if err != nil {
				return nil, err
			}
			ids = []int64{id}
		}
		fields[f.ID] = ids[0]
	}
	return fields, nil
}

func translated(has *map[int64]string, fields map[int64]int64) *map[int64]string {
	if has == nil {
		return nil
	}
	out := map[int64]string{}
	for id, v := range *has {
		if here, ok := fields[id]; ok {
			out[here] = v
		}
	}
	return &out
}

// importMoments writes the moments of an archive that are not here, with their photos, once whoever is in them is.
func (c *Change) importMoments(a *Archive, images []image, ids []int64, dry bool) error {
	what := c.what
	for i, m := range a.Moments {
		var with []int64
		for _, i := range m.With {
			if i >= 0 && i < len(ids) && ids[i] != 0 {
				with = append(with, ids[i])
			}
		}
		if len(with) == 0 || images[i] == nil {
			continue
		}
		had, err := c.ids("SELECT m.id FROM moments m JOIN moment_people x ON x.moment_id = m.id WHERE x.person_id = ? AND m.day = ? AND m.text = ?", with[0], *m.Day, strings.TrimSpace(deref(m.Text)))
		if err != nil {
			return err
		}
		if len(had) > 0 {
			continue
		}
		id, err := c.addMoment(images[i], with, "import")
		if err != nil {
			return err
		}
		for _, p := range m.Photos[:min(len(m.Photos), MostPhotos)] {
			if dry || len(p.Small) == 0 {
				continue
			}
			if _, err := c.photoOf(id, p.Type, p.Whole, p.Small, p.Width, p.Height); err != nil {
				return err
			}
		}
	}
	c.what = what
	return nil
}

func match1(im *Import, byUID, byMail map[string]*Dossier, byName map[string][]*Dossier) *Dossier {
	if d := byUID[im.UID]; d != nil && im.UID != "" {
		return d
	}
	mails := false
	if im.Ways != nil {
		for _, w := range *im.Ways {
			if w.Kind == "email" {
				mails = true
				if d := byMail[strings.ToLower(strings.TrimSpace(w.Value))]; d != nil {
					return d
				}
			}
		}
	}
	name := deref(im.Name)
	if name == "" {
		name = deref(im.Given) + " " + deref(im.Family)
	}
	same := byName[nameKey(name)]
	if len(same) != 1 || nameKey(name) == "" {
		return nil
	}
	// The same name with another address may be another person.
	if mails && slices.ContainsFunc(same[0].Ways, func(w Way) bool { return w.Kind == "email" }) {
		return nil
	}
	return same[0]
}

func (c *Change) circleNamed(name string, known map[string]int64) (int64, error) {
	name, err := line("The circle", name)
	if err != nil || name == "" {
		return 0, err
	}
	if id := known[strings.ToLower(name)]; id != 0 {
		return id, nil
	}
	ids, err := c.ids("SELECT id FROM circles WHERE name = ?", name)
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		var position int
		if err := c.tx.QueryRowContext(c.ctx, "SELECT coalesce(max(position), -1) + 1 FROM circles").Scan(&position); err != nil {
			return 0, err
		}
		id, err := c.insert("circles", image{"name": name, "hue": hueOf(name), "position": position})
		if err != nil {
			return 0, err
		}
		ids = []int64{id}
	}
	known[strings.ToLower(name)] = ids[0]
	return ids[0], nil
}

func (c *Change) importOne(im *Import, known *Dossier, circles map[string]int64) (int64, error) {
	// A way that cannot be read is left out: a file from elsewhere says all sorts of things.
	if im.Ways != nil {
		good := []Way{}
		for _, w := range *im.Ways {
			if w, err := cleanWay(w); err == nil && w.Value != "" {
				good = append(good, w)
			}
		}
		im.Ways = &good
	}
	if im.Birthday != nil && *im.Birthday != "" {
		if _, _, _, err := ParseOn(*im.Birthday); err != nil {
			im.Birthday = nil
		}
	}
	e := im.PersonEdit
	var id int64
	var err error
	if known == nil {
		if id, err = c.addPerson(e, im.UID); err != nil {
			return 0, err
		}
	} else {
		id = known.ID
		if err := c.editPerson(id, onlyNew(e, known)); err != nil {
			return 0, err
		}
	}
	if len(im.Photo) > 0 && (known == nil || known.Photo == "") {
		h, err := c.keepPhoto(im.PhotoType, im.Photo)
		if err != nil {
			return 0, err
		}
		if err := c.update("people", id, image{"photo": h}); err != nil {
			return 0, err
		}
	}
	if len(im.Circles) > 0 {
		var all []int64
		if known != nil {
			all = slices.Clone(known.Circles)
		}
		for _, name := range im.Circles {
			circle, err := c.circleNamed(name, circles)
			if err != nil {
				return 0, err
			}
			if circle != 0 {
				all = append(all, circle)
			}
		}
		if err := c.setCircles(id, all); err != nil {
			return 0, err
		}
	}
	for _, d := range im.Dates {
		cols, err := d.columns()
		if err != nil || d.On == nil {
			continue
		}
		cols["person_id"] = id
		if known != nil && slices.ContainsFunc(known.Dates, func(k Date) bool { return k.Kind == cols["kind"] && k.Month == cols["month"] && k.Day == cols["day"] }) {
			continue
		}
		if _, err := c.insert("dates", cols); err != nil {
			return 0, err
		}
	}
	what := c.what
	for _, n := range im.Notes {
		if known != nil && slices.ContainsFunc(known.Notes, func(k Note) bool { return k.Text == strings.TrimSpace(deref(n.Text)) }) {
			continue
		}
		if _, err := c.addNote(id, n); err != nil && !errors.As(err, new(Invalid)) {
			return 0, err
		}
	}
	c.what = what
	for _, m := range im.Moments {
		if known != nil { // not again
			var n int
			if err := c.tx.QueryRowContext(c.ctx, "SELECT count(*) FROM moments m JOIN moment_people x ON x.moment_id = m.id WHERE x.person_id = ? AND m.day = ? AND m.text = ?", id, deref(m.Day), deref(m.Text)).Scan(&n); err != nil {
				return 0, err
			}
			if n > 0 {
				continue
			}
		}
		cols := image{"kind": deref(m.Kind), "day": deref(m.Day), "text": deref(m.Text), "place": deref(m.Place)}
		if _, err := c.addMoment(cols, []int64{id}, "import"); err != nil {
			return 0, err
		}
	}
	return id, nil
}

// onlyNew leaves in an edit only what the person has not.
func onlyNew(e PersonEdit, d *Dossier) PersonEdit {
	keep := func(v *string, has string) *string {
		if v == nil || has != "" || strings.TrimSpace(*v) == "" {
			return nil
		}
		return v
	}
	n := PersonEdit{
		Given: keep(e.Given, d.Given), Family: keep(e.Family, d.Family), Nickname: keep(e.Nickname, d.Nickname), Pronouns: keep(e.Pronouns, d.Pronouns),
		Work: keep(e.Work, d.Work), Role: keep(e.Role, d.Role), Place: keep(e.Place, d.Place), About: keep(e.About, d.About),
		HowMet: keep(e.HowMet, d.HowMet), MetOn: keep(e.MetOn, d.MetOn), Timezone: keep(e.Timezone, d.Timezone),
	}
	if e.Birthday != nil && !slices.ContainsFunc(d.Dates, func(x Date) bool { return x.Kind == "birthday" }) {
		n.Birthday = e.Birthday
	}
	if e.Interests != nil && len(*e.Interests) > 0 {
		all := append(slices.Clone(d.Interests), *e.Interests...)
		n.Interests = &all
	}
	if e.Ways != nil {
		all := slices.Clone(d.Ways)
		for _, w := range *e.Ways {
			if !slices.ContainsFunc(all, func(o Way) bool {
				return o.Kind == w.Kind && (strings.EqualFold(o.Value, w.Value) || w.Kind == "phone" && PhoneKey(o.Value) == PhoneKey(w.Value))
			}) {
				all = append(all, w)
			}
		}
		if len(all) > len(d.Ways) {
			n.Ways = &all
		}
	}
	return n
}

// AllMoments reads every moment, for the export.
func (s *Store) AllMoments(ctx context.Context) ([]Moment, error) {
	all := []Moment{}
	before := ""
	for {
		page, next, err := s.Moments(ctx, MomentFilter{Before: before, Most: 500})
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		if next == "" {
			return all, nil
		}
		before = next
	}
}

// PersonByUID reads the person of a card.
func (s *Store) PersonByUID(ctx context.Context, uid string) (*Dossier, error) {
	all, err := s.people(ctx, " AND p.uid = ?", uid)
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, ErrNotFound
	}
	return s.Dossier(ctx, all[0].ID)
}

// AddCard adds someone from an address book, with the card's own identifier.
func (s *Store) AddCard(ctx context.Context, uid string, e PersonEdit, now time.Time) (id int64, err error) {
	_, err = s.change(ctx, now, "person.added", func(c *Change) error {
		id, err = c.addPerson(e, uid)
		return unique(err, "this card is already someone's")
	})
	return id, err
}
