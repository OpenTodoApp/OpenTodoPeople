package names

import (
	"reflect"
	"testing"
)

func TestFind(t *testing.T) {
	k := New([]Person{
		{ID: 1, Name: "Marta Bianchi", Given: "Marta", Family: "Bianchi", Nicknames: "Marti, La Bionda"},
		{ID: 2, Name: "Luca Rossi"}, {ID: 3, Name: "Luca Verdi"}, {ID: 4, Name: "José Ángel"}, {ID: 5, Name: "Will Stone"},
		{ID: 6, Name: "Marie-Claire"},
	})
	for text, want := range map[string][]int64{
		"Coffee with Marta":                    {1},
		"coffee with marta":                    nil, // one word is a name only with a capital
		"marta bianchi called":                 {1}, // two are, however written
		"Bianchi Marta - dentist":              {1},
		"cena con la bionda e Jose Angel":      {1, 4},
		"I will go":                            nil,
		"Will and Marta’s dinner, Marta again": {5, 1},
		"Lunch with Luca":                      nil, // which one?
		"Lunch with Luca Verdi":                {3},
		"Marie-Claire’s birthday":              {6},
		"Martana":                              nil,
	} {
		if got := k.Sure(text); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
	m := k.Find("Ho visto Luca ieri")
	if len(m) != 1 || m[0].ID != 2 || !reflect.DeepEqual(m[0].Others, []int64{3}) || "Ho visto Luca ieri"[m[0].Start:m[0].End] != "Luca" {
		t.Errorf("%+v", m)
	}
}

func TestNamed(t *testing.T) {
	k := New([]Person{{ID: 1, Name: "Marta Ferri", Nicknames: "Mart"}, {ID: 2, Name: "Tom Okafor"}, {ID: 3, Name: "Tom Baker"}})
	for label, want := range map[string]int64{"@marta": 1, "marta_ferri": 1, "MART": 1, "Marta home": 0, "tom": 0, "tom baker": 3, "": 0, "waiting": 0} {
		if got, _ := k.Named(label); got != want {
			t.Errorf("%q is %d, want %d", label, got, want)
		}
	}
}
