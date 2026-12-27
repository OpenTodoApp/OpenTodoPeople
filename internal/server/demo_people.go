package server

import (
	"context"
	"strconv"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/photo"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// samplePeople gives a visitor of the demo some made-up people, with a life that is always up to today.
func samplePeople(ctx context.Context, st *store.Store, language string, now time.Time) error {
	it := language == "it"
	w := func(en, italian string) string {
		if it {
			return italian
		}
		return en
	}
	m := &sampler{ctx: ctx, st: st, now: now.AddDate(-1, 0, 0), today: day.Of(now)}
	c := store.Choices{Hellos: 3, Before: 14, Memories: true, Digest: "08:30", Sort: "name", Language: language, Page: store.Sections,
		Kinds: []store.Kind{{ID: "k-climb", Name: w("Climbed together", "Arrampicata")}}}
	if _, err := st.SetChoices(ctx, c); err != nil {
		return err
	}
	family := m.circle(w("Family", "Famiglia"), "red", 7)
	closest := m.circle(w("Close friends", "Amici stretti"), "orange", 21)
	friends := m.circle(w("Friends", "Amici"), "teal", 60)
	climbing := m.circle(w("Climbing", "Arrampicata"), "green", 30)
	work := m.circle(w("Work", "Lavoro"), "blue", 120)
	diet := m.field(w("Eats", "Mangia"), "choice", w("Everything", "Di tutto"), w("Vegetarian", "Vegetariano"), w("Vegan", "Vegano"))
	coffee := m.field(w("Coffee", "Caffè"), "text")

	marta := m.person(store.PersonEdit{Name: new("Marta Ferri"), Given: new("Marta"), Family: new("Ferri"), Pronouns: new(w("she/her", "lei")), Work: new("Studio Ferri"), Role: new(w("Potter", "Ceramista")),
		Place: new("Lisbon"), Timezone: new("Europe/Lisbon"), HowMet: new(w("Shared a flat at university", "Coinquilini all'università")), MetOn: new("2009"), Interests: new([]string{"jazz", w("sailing", "vela"), w("ceramics", "ceramica")}),
		Circles: new([]int64{closest}), Starred: new(true), Hue: new("orange"), Birthday: new(m.birthday(9, 1986)), Fields: new(map[int64]string{diet: w("Vegetarian", "Vegetariano"), coffee: w("Black, always", "Nero, sempre")}),
		Ways: new([]store.Way{{Kind: "phone", Label: "mobile", Value: "+39 02 5550 0142"}, {Kind: "email", Value: "marta@example.org"}, {Kind: "handle", Label: "signal", Value: "marta.42"}, {Kind: "address", Label: "home", Value: "Rua das Flores 12, Lisboa"}})})
	tom := m.person(store.PersonEdit{Name: new("Tom Okafor"), Pronouns: new(w("he/him", "lui")), Work: new("Bright Rail"), Role: new(w("Engineer", "Ingegnere")), Place: new("London"), Timezone: new("Europe/London"),
		HowMet: new(w("Sat next to each other on a night train to Vienna", "Vicini di posto su un treno notturno per Vienna")), MetOn: new("2016-08"), Interests: new([]string{w("trains", "treni"), w("photography", "fotografia")}),
		Circles: new([]int64{closest, climbing}), Starred: new(true), Hue: new("teal"), Birthday: new("--06-21"), Ways: new([]store.Way{{Kind: "phone", Label: "mobile", Value: "+44 20 7946 0018"}, {Kind: "email", Label: "work", Value: "tom@example.org"}})})
	giulia := m.person(store.PersonEdit{Name: new("Giulia"), Nickname: new("Giù"), Pronouns: new(w("she/her", "lei")), Role: new(w("Nurse", "Infermiera")), Place: new("Bologna"), Timezone: new("Europe/Rome"),
		Circles: new([]int64{family}), Starred: new(true), Hue: new("pink"), Birthday: new(m.birthday(2, 1991)), Interests: new([]string{w("gardening", "giardinaggio"), w("crime novels", "gialli")}), Ways: new([]store.Way{{Kind: "phone", Value: "+39 051 5550 0171"}})})
	elena := m.person(store.PersonEdit{Name: new(w("Mum", "Mamma")), Given: new("Elena"), Place: new("Bologna"), Timezone: new("Europe/Rome"), Circles: new([]int64{family}), Hue: new("violet"), Birthday: new("1956-03-02"), Interests: new([]string{w("gardening", "giardinaggio"), "opera"}),
		Ways: new([]store.Way{{Kind: "phone", Label: "home", Value: "+39 051 5550 0133"}})})
	rosa := m.person(store.PersonEdit{Name: new(w("Grandma Rosa", "Nonna Rosa")), Place: new("Ferrara"), Circles: new([]int64{family}), Hue: new("yellow"), Birthday: new("1931-05-14"), DiedOn: new("2021"),
		About: new(w("Taught me to make bread and to play briscola without mercy.", "Mi ha insegnato a fare il pane e a giocare a briscola senza pietà."))})
	priya := m.person(store.PersonEdit{Name: new("Priya Nair"), Pronouns: new(w("she/her", "lei")), Work: new("Open Harbour"), Role: new(w("Design lead", "Responsabile design")), Place: new("Berlin"), Timezone: new("Europe/Berlin"),
		HowMet: new(w("Worked together on the harbour project", "Colleghi nel progetto del porto")), MetOn: new("2018"), Interests: new([]string{w("typography", "tipografia"), w("bouldering", "boulder")}),
		Circles: new([]int64{friends, climbing}), Hue: new("violet"), Birthday: new(m.birthday(24, 1988)), Ways: new([]store.Way{{Kind: "email", Value: "priya@example.org"}, {Kind: "handle", Label: "mastodon", Value: "@priya@example.org"}})})
	jonas := m.person(store.PersonEdit{Name: new("Jonas Weber"), Work: new("Weber Holz"), Role: new(w("Carpenter", "Falegname")), Place: new("Berlin"), Timezone: new("Europe/Berlin"), Circles: new([]int64{climbing}), Hue: new("green"), Birthday: new("--11-30"),
		Interests: new([]string{w("climbing", "arrampicata"), w("bread", "pane")})})
	aisha := m.person(store.PersonEdit{Name: new("Aisha Rahman"), Pronouns: new(w("she/her", "lei")), Work: new("City Library"), Role: new(w("Librarian", "Bibliotecaria")), Place: new("Milan"), Timezone: new("Europe/Rome"), Circles: new([]int64{friends}), Hue: new("blue"),
		Interests: new([]string{w("poetry", "poesia"), w("chess", "scacchi")}), Birthday: new("--02-11"), HowMet: new(w("Introduced by Marta at a concert", "Presentata da Marta a un concerto")), MetOn: new("2022-10")})
	daniel := m.person(store.PersonEdit{Name: new("Daniel Kim"), Work: new("Bright Rail"), Role: new(w("Product manager", "Product manager")), Place: new("Seoul"), Timezone: new("Asia/Seoul"), Circles: new([]int64{work}), Hue: new("slate"),
		Ways: new([]store.Way{{Kind: "email", Label: "work", Value: "daniel@example.org"}})})
	sofia := m.person(store.PersonEdit{Name: new("Sofia Lindqvist"), Work: new("Norrsken Film"), Role: new(w("Film editor", "Montatrice")), Place: new("Stockholm"), Timezone: new("Europe/Stockholm"), Circles: new([]int64{friends}), Hue: new("red"),
		Interests: new([]string{w("cinema", "cinema"), w("skating", "pattinaggio")}), Birthday: new("1985-09-04")})
	nina := m.person(store.PersonEdit{Name: new("Nina Kowalska"), Work: new("Studio Kowalska"), Role: new(w("Architect", "Architetta")), Place: new("Milan"), Timezone: new("Europe/Rome"), Circles: new([]int64{friends, climbing}), Hue: new("yellow")})
	yusuf := m.person(store.PersonEdit{Name: new("Yusuf Demir"), Role: new(w("Cook", "Cuoco")), Place: new("Milan"), Timezone: new("Europe/Rome"), Circles: new([]int64{friends}), Hue: new("green"), HowMet: new(w("Neighbour on the third floor", "Vicino di casa del terzo piano")), Interests: new([]string{w("cooking", "cucina"), w("chess", "scacchi")})})
	lena := m.person(store.PersonEdit{Name: new("Lena Hoffmann"), Work: new("Open Harbour"), Role: new(w("Accountant", "Contabile")), Place: new("Hamburg"), Timezone: new("Europe/Berlin"), Circles: new([]int64{work}), Hue: new("teal")})
	carlo := m.person(store.PersonEdit{Name: new("Carlo Neri"), Place: new("Lisbon"), Timezone: new("Europe/Lisbon"), Circles: new([]int64{friends}), Hue: new("blue"), Interests: new([]string{w("sailing", "vela")})})
	m.person(store.PersonEdit{Name: new("Marta Ferri"), Hue: new("slate"), Ways: new([]store.Way{{Kind: "email", Value: "marta@example.org"}})}) // for Tidy
	// Of a contacts file, not yet in a circle.
	m.person(store.PersonEdit{Name: new("Elisa Brandt"), Work: new("Brandt & Co."), Place: new("Milan"), Timezone: new("Europe/Rome"), Hue: new("violet"), Ways: new([]store.Way{{Kind: "phone", Value: "+39 02 5550 0188"}})})
	m.person(store.PersonEdit{Name: new("Omar Haddad"), Role: new(w("Physiotherapist", "Fisioterapista")), Place: new("Milan"), Timezone: new("Europe/Rome"), Hue: new("blue"), Ways: new([]store.Way{{Kind: "email", Value: "omar@example.org"}})})

	m.tie(marta, carlo, "partner")
	m.tie(marta, aisha, "introduced")
	m.tie(giulia, elena, "parent")
	m.tie(elena, rosa, "parent")
	m.tie(tom, daniel, "colleague")
	m.tie(priya, lena, "colleague")
	m.tie(priya, jonas, "friend")

	m.moment(26, "call", w("She is moving the studio to a bigger place by the river. Worried about the kiln.", "Sposta lo studio in uno spazio più grande vicino al fiume. In pensiero per il forno."), "", marta)
	m.moment(61, "met", w("Dinner and two hours of records. She plays the sax again.", "Cena e due ore di dischi. Ha ripreso a suonare il sax."), "Lisbon", marta, carlo)
	m.moment(118, "message", w("Sent me the photos of the new glazes.", "Mi ha mandato le foto dei nuovi smalti."), "", marta)
	m.moment(240, "video", "", "", marta)
	m.moment(301, "met", w("Helped carry the wheel up four floors.", "L'ho aiutata a portare il tornio al quarto piano."), "Lisbon", marta)
	m.moment(47, "message", w("The exhibition is confirmed for spring.", "La mostra è confermata per la primavera."), "", tom)
	m.moment(95, "met", w("Coffee at the station between two trains.", "Un caffè in stazione tra due treni."), "London", tom)
	m.moment(150, "call", "", "", tom)
	m.moment(211, "met", w("Walked the canal end to end.", "A piedi lungo tutto il canale."), "London", tom)
	m.moment(3, "call", w("Night shifts until the end of the month. Tomatoes doing well.", "Turni di notte fino a fine mese. I pomodori vanno bene."), "", giulia)
	m.moment(10, "met", w("Sunday lunch. Mum's knee is better.", "Pranzo della domenica. Il ginocchio di mamma va meglio."), "Bologna", giulia, elena)
	m.moment(17, "call", "", "", giulia)
	m.moment(31, "message", "", "", giulia)
	m.moment(9, "call", w("Tickets for the opera in the spring?", "Biglietti per l'opera in primavera?"), "", elena)
	m.moment(24, "met", "", "Bologna", elena)
	m.moment(38, "call", "", "", elena)
	m.moment(74, "k-climb", w("New hall by the canal. She sent the blue one twice.", "Palestra nuova sul canale. Ha chiuso il blu due volte."), "Berlin", priya, jonas)
	m.moment(131, "video", w("Thinking about a studio of her own next year.", "Pensa a uno studio tutto suo l'anno prossimo."), "", priya)
	m.moment(220, "met", "", "Berlin", priya)
	m.moment(160, "message", w("His daughter started school.", "Sua figlia ha iniziato la scuola."), "", jonas)
	m.moment(12, "met", w("Reading group: she chose Szymborska.", "Gruppo di lettura: ha scelto Szymborska."), "Milan", aisha)
	m.moment(66, "met", w("Lost at chess, again.", "Perso a scacchi, di nuovo."), "Milan", aisha, yusuf)
	m.moment(188, "email", w("Asked about the new timetable tool.", "Mi ha chiesto del nuovo strumento per gli orari."), "", daniel)
	m.moment(255, "met", w("Two days at the festival.", "Due giorni al festival."), "Stockholm", sofia)
	m.moment(83, "message", w("Her short film got into Göteborg!", "Il suo corto è stato preso a Göteborg!"), "", sofia)
	m.moment(39, "met", w("Showed me the plans for the school.", "Mi ha mostrato i progetti della scuola."), "Milan", nina)
	m.moment(5, "met", w("Left me a pot of lentils on the doormat.", "Mi ha lasciato una pentola di lenticchie sullo zerbino."), "Milan", yusuf)
	m.moment(290, "call", "", "", lena)

	// What changed in their lives, and a few photos.
	years := func(n int, kind, text, place string, people ...int64) {
		m.life(m.today[:4], n, kind, text, place, people...)
	}
	m.moment(20, "home", w("The studio is by the river now", "Lo studio ora è sul fiume"), "Lisbon", marta)
	years(8, "home", w("From Bologna to Lisbon", "Da Bologna a Lisbona"), "Lisbon", marta)
	years(5, "milestone", w("Opened Studio Ferri", "Ha aperto lo Studio Ferri"), "", marta)
	years(3, "love", w("She and Carlo, on a boat of course", "Lei e Carlo, in barca naturalmente"), "Cascais", marta, carlo)
	m.moment(47, "job", w("Lead engineer on the night lines", "Capo progetto sulle linee notturne"), "", tom)
	years(6, "child", "Ada", "", jonas)
	years(2, "home", w("Bought the flat with the balcony", "Ha comprato la casa con il balcone"), "Bologna", giulia)
	m.photo(m.moment(172, "met", w("A weekend on Carlo's boat. Seasick, happy.", "Un weekend sulla barca di Carlo. Mal di mare, felici."), "Cascais", marta, carlo), "sea")
	m.photo(m.moment(44, "met", w("Planted the balcony together.", "Abbiamo piantato il balcone insieme."), "Bologna", giulia), "balcony")
	m.photo(m.moment(24, "k-climb", w("Outdoors for the first time this year. He led the last pitch.", "Prima volta in parete quest'anno. Ha tirato lui l'ultimo tiro."), "Portland", tom), "hills")
	m.photo(m.moment(366, "met", w("She showed me the river from the roof. We stayed until the lights came on.", "Mi ha mostrato il fiume dal tetto. Siamo rimasti finché si sono accese le luci."), "Lisbon", marta, tom), "river")

	due := func(n int) *string { return new(day.Add(m.today, n)) }
	m.note(marta, store.NoteEdit{Kind: new("promise"), Text: new(w("Send her the book about Lisbon tiles", "Mandarle il libro sugli azulejos")), Day: due(2)})
	m.note(marta, store.NoteEdit{Kind: new("next"), Text: new(w("How is the kiln in the new studio?", "Come va il forno nello studio nuovo?"))})
	m.note(marta, store.NoteEdit{Kind: new("next"), Text: new(w("The jazz festival in July: go together?", "Il festival jazz di luglio: ci andiamo insieme?"))})
	m.note(marta, store.NoteEdit{Kind: new("remember"), Topic: new(w("Food", "Cibo")), Text: new(w("Allergic to hazelnuts", "Allergica alle nocciole"))})
	m.note(marta, store.NoteEdit{Kind: new("remember"), Topic: new(w("Home", "Casa")), Text: new(w("Two cats, Monk and Mina", "Due gatti, Monk e Mina"))})
	m.note(marta, store.NoteEdit{Kind: new("gift"), Text: new(w("A first pressing of “Waltz for Debby”", "Una prima stampa di “Waltz for Debby”")), Topic: new(w("birthday", "compleanno"))})
	m.note(marta, store.NoteEdit{Kind: new("promise"), Who: new("them"), Text: new(w("A mug from the first firing", "Una tazza della prima infornata"))})
	m.note(tom, store.NoteEdit{Kind: new("next"), Text: new(w("Which photos made it into the exhibition?", "Quali foto sono entrate nella mostra?"))})
	m.note(tom, store.NoteEdit{Kind: new("promise"), Text: new(w("Book the hut for the May weekend", "Prenotare il rifugio per il weekend di maggio")), Day: due(9)})
	m.note(giulia, store.NoteEdit{Kind: new("gift"), Text: new(w("The new Camilla Läckberg", "L'ultimo di Camilla Läckberg")), Topic: new(w("birthday", "compleanno"))})
	m.note(giulia, store.NoteEdit{Kind: new("remember"), Text: new(w("Sleeps in the morning after night shifts: call after two", "Dorme la mattina dopo i turni di notte: chiamare dopo le due"))})
	m.note(elena, store.NoteEdit{Kind: new("promise"), Text: new(w("Look for the opera tickets", "Cercare i biglietti per l'opera")), Day: due(0)})
	m.note(yusuf, store.NoteEdit{Kind: new("next"), Text: new(w("A rematch, and at whose place?", "La rivincita: da chi giochiamo?"))})
	m.note(priya, store.NoteEdit{Kind: new("next"), Text: new(w("Has she decided about her own studio?", "Ha deciso per il suo studio?"))})
	m.note(priya, store.NoteEdit{Kind: new("remember"), Text: new(w("Partner is Sam, they have a dog called Kern", "Sta con Sam, hanno un cane di nome Kern"))})
	m.note(sofia, store.NoteEdit{Kind: new("next"), Text: new(w("Göteborg: how did the screening go?", "Göteborg: com'è andata la proiezione?"))})
	m.note(aisha, store.NoteEdit{Kind: new("promise"), Text: new(w("Lend her the chess clock", "Prestarle l'orologio per gli scacchi"))})
	m.date(tom, store.DateEdit{Kind: new("other"), Label: new(w("The night train", "Il treno notturno")), On: new("2016-08-19")})
	m.date(marta, store.DateEdit{Kind: new("anniversary"), On: new("--09-12")})
	if m.err != nil {
		return m.err
	}
	// What a calendar would say.
	from, to := day.Add(m.today, -14), day.Add(m.today, 60)
	if err := st.SaveEvents(ctx, "demo", from, to, []store.Event{
		{UID: "1", Day: day.Add(m.today, -1), Time: "13:00", Title: w("Lunch with Nina", "Pranzo con Nina"), Place: "Milan"},
		{UID: "2", Day: m.today, Time: "18:30", Title: w("Chess with Yusuf", "Scacchi con Yusuf"), Place: "Milan"},
		{UID: "3", Day: day.Add(m.today, 6), Time: "20:00", Title: w("Concert with Marta and Carlo", "Concerto con Marta e Carlo"), Place: "Lisbon"},
		{UID: "5", Day: day.Add(m.today, 3), Time: "12:30", Title: w("Lunch with Elisa Brandt", "Pranzo con Elisa Brandt"), Place: "Milan"},
		{UID: "6", Day: day.Add(m.today, -5), Time: "09:30", Title: w("Coffee, the choir", "Caffè, il coro"), Emails: []string{"ines.moreau@example.org"}, Names: map[string]string{"ines.moreau@example.org": "Inès Moreau"}},
		{UID: "4", Day: day.Add(m.today, 13), Time: "10:00", Title: w("Call with Priya", "Chiamata con Priya")},
	}, now); err != nil {
		return err
	}
	// What an OpenTodo linked to it would have.
	if err := st.SaveTasks(ctx, []store.OpenTask{
		{ID: "demo-1", Title: w("Send Yusuf the photos of the tournament", "Mandare a Yusuf le foto del torneo"), Kind: "do", Day: day.Add(m.today, 1)},
		{ID: "demo-2", Title: w("Yusuf: the name of his watchmaker", "Yusuf: il nome del suo orologiaio"), Kind: "waiting"},
		{ID: "demo-3", Title: w("The keys to the bike cellar", "Le chiavi della cantina delle bici"), Kind: "talk", Labels: []string{"Yusuf"}},
		{ID: "demo-4", Title: w("The address of the new studio", "L'indirizzo dello studio nuovo"), Kind: "waiting", Day: day.Add(m.today, 4), Labels: []string{"Marta Ferri"}},
		{ID: "demo-5", Title: w("Priya: her notes on the draft", "Priya: le sue note sulla bozza"), Kind: "waiting", Day: day.Add(m.today, 8)},
		{ID: "demo-6", Title: w("Water the plants on the landing", "Annaffiare le piante sul pianerottolo"), Kind: "do"},
	}); err != nil {
		return err
	}
	return st.Forget(ctx, now) // how it was made is not the visitor's history
}

type sampler struct {
	ctx   context.Context
	st    *store.Store
	now   time.Time
	today string
	err   error
}

func (m *sampler) keep(id int64, err error) int64 {
	if m.err == nil {
		m.err = err
	}
	return id
}

func (m *sampler) circle(name, hue string, rhythm int) int64 {
	id, _, err := m.st.AddCircle(m.ctx, store.CircleEdit{Name: &name, Hue: &hue, Rhythm: &rhythm}, m.now)
	return m.keep(id, err)
}

func (m *sampler) field(name, kind string, options ...string) int64 {
	e := store.FieldEdit{Name: &name, Kind: kind}
	if options != nil {
		e.Options = &options
	}
	id, _, err := m.st.AddField(m.ctx, e, m.now)
	return m.keep(id, err)
}

func (m *sampler) person(e store.PersonEdit) int64 {
	id, _, err := m.st.AddPerson(m.ctx, e, m.now)
	return m.keep(id, err)
}

func (m *sampler) tie(a, b int64, kind string) {
	id, _, err := m.st.AddTie(m.ctx, a, b, kind, m.now)
	m.keep(id, err)
}

func (m *sampler) moment(ago int, kind, text, place string, people ...int64) int64 {
	on := day.Add(m.today, -ago)
	id, _, err := m.st.AddMoment(m.ctx, store.MomentEdit{Kind: &kind, Day: &on, Text: &text, Place: &place, People: &people}, m.today, m.now)
	return m.keep(id, err)
}

// life is something of which only the year is known.
func (m *sampler) life(year string, ago int, kind, text, place string, people ...int64) {
	n, _ := strconv.Atoi(year)
	id, _, err := m.st.AddMoment(m.ctx, store.MomentEdit{Kind: &kind, Day: new(strconv.Itoa(n - ago)), Text: &text, Place: &place, People: &people}, m.today, m.now)
	m.keep(id, err)
}

func (m *sampler) photo(moment int64, name string) {
	p, ok := demoPictures()[name]
	if !ok || m.err != nil {
		return
	}
	id, _, err := m.st.AddMomentPhoto(m.ctx, moment, photo.Type, p.whole, p.small, p.width, p.height, m.now)
	m.keep(id, err)
}

func (m *sampler) note(person int64, e store.NoteEdit) {
	id, _, err := m.st.AddNote(m.ctx, person, e, m.now)
	m.keep(id, err)
}

func (m *sampler) date(person int64, e store.DateEdit) {
	id, _, err := m.st.AddDate(m.ctx, person, e, m.now)
	m.keep(id, err)
}

// birthday is one some days from today, so that the demo always has one coming.
func (m *sampler) birthday(in, year int) string {
	on := day.Add(m.today, in)
	if on[5:] == "02-29" {
		on = day.Add(on, 1)
	}
	return time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006") + on[4:]
}

// demoReading is what a Read could have kept, for the demo.
func demoReading(p *store.Person) []article {
	pages := map[string]article{
		"jazz":     {Title: "Bill Evans", URL: "https://en.wikipedia.org/wiki/Bill_Evans", Source: "Wikipedia"},
		"ceramics": {Title: "Azulejo", URL: "https://en.wikipedia.org/wiki/Azulejo", Source: "Wikipedia"},
		"ceramica": {Title: "Azulejo", URL: "https://it.wikipedia.org/wiki/Azulejo", Source: "Wikipedia"},
		"trains":   {Title: "Night train", URL: "https://en.wikipedia.org/wiki/Night_train", Source: "Wikipedia"},
		"treni":    {Title: "Treno notte", URL: "https://it.wikipedia.org/wiki/Treno_notte", Source: "Wikipedia"},
		"poetry":   {Title: "Wisława Szymborska", URL: "https://en.wikipedia.org/wiki/Wis%C5%82awa_Szymborska", Source: "Wikipedia"},
		"poesia":   {Title: "Wisława Szymborska", URL: "https://it.wikipedia.org/wiki/Wis%C5%82awa_Szymborska", Source: "Wikipedia"},
	}
	var found []article
	for _, i := range p.Interests {
		if a, ok := pages[i]; ok {
			a.Interest = i
			found = append(found, a)
		}
	}
	return found
}
