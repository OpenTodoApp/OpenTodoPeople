package contacts

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

func TestReadCards(t *testing.T) {
	var pic bytes.Buffer
	if err := png.Encode(&pic, image.NewRGBA(image.Rect(0, 0, 10, 10))); err != nil {
		t.Fatal(err)
	}
	cards, err := ReadCards([]byte(strings.ReplaceAll(`BEGIN:VCARD
VERSION:3.0
UID:abc-1
N:Bianchi;Marta;;;
FN:Marta Bianchi
NICKNAME:Marti,La Bionda
ORG:Acme\, Inc.;Research;
TITLE:Chemist
item1.EMAIL;type=INTERNET:marta@example.com
item1.X-ABLabel:_$!<School>!$_
TEL;type=CELL;type=VOICE:+39 333 1234567
ADR;type=HOME:;;Via Roma 1;Torino;TO;10121;Italia
BDAY;X-APPLE-OMIT-YEAR=1604:1604-04-12
item2.X-ABDATE;type=pref:2015-06-30
item2.X-ABLabel:_$!<Anniversary>!$_
NOTE:Likes tea\nand very long lines that are
  folded
CATEGORIES:Friends,myContacts
IMPP;X-SERVICE-TYPE=Signal:x-apple:marta.1
X-SOCIALPROFILE;type=linkedin:https://linkedin.com/in/marta
PHOTO;ENCODING=b;TYPE=PNG:`+base64.StdEncoding.EncodeToString(pic.Bytes())+`
END:VCARD
BEGIN:VCARD
VERSION:2.1
N;CHARSET=UTF-8;ENCODING=QUOTED-PRINTABLE:P=C3=A9rez;Jos=C3=A9;;;
TEL;HOME:12345678
END:VCARD
BEGIN:VCARD
VERSION:4.0
FN:Ada
BDAY:--0229
EMAIL:ada@example.com
END:VCARD
`, "\n", "\r\n")))
	if err != nil || len(cards) != 3 {
		t.Fatalf("%d %v", len(cards), err)
	}
	m := cards[0]
	if m.UID != "abc-1" || *m.Name != "Marta Bianchi" || *m.Given != "Marta" || *m.Family != "Bianchi" || *m.Nickname != "Marti, La Bionda" || *m.Work != "Acme, Inc., Research" ||
		*m.Role != "Chemist" || *m.Birthday != "--04-12" || *m.About != "Likes tea\nand very long lines that are folded" || *m.Place != "Torino, Italia" || m.PhotoType != "image/jpeg" ||
		!reflect.DeepEqual(m.Circles, []string{"Friends"}) || len(m.Dates) != 1 || *m.Dates[0].Kind != "anniversary" || *m.Dates[0].On != "2015-06-30" {
		t.Errorf("%+v", m)
	}
	want := []store.Way{{Kind: "email", Label: "school", Value: "marta@example.com"}, {Kind: "phone", Label: "mobile", Value: "+39 333 1234567"},
		{Kind: "address", Label: "home", Value: "Via Roma 1\n10121 Torino\nTO\nItalia"}, {Kind: "handle", Label: "signal", Value: "marta.1"},
		{Kind: "link", Label: "linkedin", Value: "https://linkedin.com/in/marta"}}
	if !reflect.DeepEqual(*m.Ways, want) {
		t.Errorf("%+v", *m.Ways)
	}
	if *cards[1].Name != "José Pérez" || (*cards[1].Ways)[0].Label != "home" || *cards[2].Birthday != "--02-29" {
		t.Errorf("%s %+v", *cards[1].Name, cards[2])
	}
	if _, err := ReadCards([]byte("hello")); err == nil {
		t.Error("read a card where there is none")
	}
}

func TestACardComesBackAsItWas(t *testing.T) {
	d := &store.Dossier{Person: store.Person{UID: "u;1", Name: "Zoë, van der Berg", Given: "Zoë", Family: "van der Berg", Work: "A; B", Role: "Boss", About: strings.Repeat("è una riga lunga, ", 30) + "\nfine", Timezone: "Europe/Rome", Updated: time.Now()},
		Ways:  []store.Way{{Kind: "email", Label: "home", Value: "z@example.com"}, {Kind: "phone", Label: "at the sea", Value: "+31 6"}, {Kind: "handle", Label: "signal", Value: "zoe.1"}, {Kind: "link", Value: "https://z.example/a,b"}, {Kind: "address", Value: "Street 1\nCity"}},
		Dates: []store.Date{{Kind: "birthday", Month: 2, Day: 29}, {Kind: "other", Label: "Moved", Month: 1, Day: 2, Year: 2020}}}
	var w bytes.Buffer
	WriteCard(&w, d, []string{"Friends, close"}, nil)
	for l := range strings.SplitSeq(w.String(), "\r\n") {
		if len(l) > 75 {
			t.Errorf("a line of %d", len(l))
		}
	}
	back, err := ReadCards(w.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	c := back[0]
	if c.UID != d.UID || *c.Name != d.Name || *c.Given != d.Given || *c.Family != d.Family || *c.Work != d.Work || *c.About != strings.TrimSpace(d.About) || *c.Timezone != d.Timezone ||
		!reflect.DeepEqual(*c.Ways, d.Ways) || *c.Birthday != "--02-29" || len(c.Dates) != 1 || *c.Dates[0].Label != "Moved" || !reflect.DeepEqual(c.Circles, []string{"Friends, close"}) {
		t.Errorf("%s\n%+v %+v", w.String(), c, *c.Ways)
	}
}

func TestReadTables(t *testing.T) {
	const today = "2026-12-27"
	for name, c := range map[string]struct{ file, kind, name, birthday, met string }{
		"linkedin": {"Notes:\n\"When exporting your connection data, you may notice\"\n\nFirst Name,Last Name,URL,Email Address,Company,Position,Connected On\nMarta,Bianchi,https://www.linkedin.com/in/marta,,Acme,Chemist,12 Apr 2021\n", "linkedin", "Marta Bianchi", "", "2021-04-12"},
		"google":   {"First Name,Last Name,Labels,Birthday,E-mail 1 - Label,E-mail 1 - Value,Phone 1 - Label,Phone 1 - Value\nMarta,Bianchi,Friends ::: * myContacts, --04-12,* Work,m@example.com ::: m2@example.com,Mobile,333\n", "google", "Marta Bianchi", "--04-12", ""},
		"outlook":  {"First Name,Last Name,E-mail Address,Mobile Phone,Birthday\nMarta,Bianchi,m@example.com,333,1986/04/12\n", "outlook", "Marta Bianchi", "1986-04-12", ""},
		"italian":  {"Nome;Cognome;Compleanno;Città;Ultimo contatto\nMarta;Bianchi;12/04/1986;Torino;01/12/2026\n", "csv", "Marta Bianchi", "1986-04-12", ""},
	} {
		tb, err := ReadTable([]byte(c.file))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		p := tb.People(today)
		if tb.Kind != c.kind || len(p) != 1 || *p[0].Name != c.name || or(p[0].Birthday) != c.birthday || or(p[0].MetOn) != c.met {
			t.Errorf("%s: %s %+v", name, tb.Kind, p)
		}
		switch name {
		case "google":
			if !reflect.DeepEqual(p[0].Circles, []string{"Friends"}) || len(*p[0].Ways) != 3 || (*p[0].Ways)[0].Label != "work" {
				t.Errorf("%+v %+v", p[0].Circles, *p[0].Ways)
			}
		case "italian":
			if len(p[0].Moments) != 1 || *p[0].Moments[0].Day != "2026-12-01" || *p[0].Place != "Torino" {
				t.Errorf("%+v", p[0])
			}
		}
	}
	if _, err := ReadTable([]byte("just one line")); err == nil {
		t.Error("a table of nothing")
	}
}

func TestReadMonica(t *testing.T) {
	all, err := ReadMonica([]byte(`{"version":"1.0","app_version":"4.1.2","account":{"uuid":"x","data":[
	 {"count":2,"type":"contact","values":[
	  {"uuid":"a","properties":{"first_name":"Marta","last_name":"Bianchi","tags":["Friends"],"job":"Chemist","birthdate":{"uuid":"d","properties":{"is_age_based":false,"is_year_unknown":true,"date":"2026-04-12T00:00:00Z"}}},
	   "data":[{"count":1,"type":"note","values":[{"uuid":"n","properties":{"body":"Likes tea"}}]},{"count":1,"type":"call","values":[{"uuid":"c","properties":{"called_at":"2024-01-02T10:00:00Z","content":"Long talk"}}]},
	    {"count":1,"type":"contact_field","values":[{"uuid":"f","properties":{"data":"m@example.com"}}]}]},
	  {"uuid":"b","properties":{"first_name":"Luca","is_dead":true}}]},
	 {"count":1,"type":"relationship","values":[{"uuid":"r","properties":{"type":"parent","contact_is":"b","of_contact":"a"}}]},
	 {"count":1,"type":"activity","values":[{"uuid":"y","properties":{"summary":"Dinner","happened_at":"2024-03-04","contacts":["a","b"]}}]}]}}`))
	if err != nil || len(all) != 2 {
		t.Fatalf("%v %v", all, err)
	}
	a := all[0]
	if *a.Name != "Marta Bianchi" || *a.Birthday != "--04-12" || len(a.Notes) != 1 || len(a.Moments) != 2 || (*a.Ways)[0].Kind != "email" || len(a.Ties) != 1 || a.Ties[0].Kind != "parent" || a.Ties[0].To != 1 {
		t.Errorf("%+v", a)
	}
	if *all[1].DiedOn != "yes" {
		t.Errorf("%+v", all[1])
	}
	if _, err := ReadMonica([]byte(`{"a":1}`)); err == nil {
		t.Error("read something else")
	}
}
