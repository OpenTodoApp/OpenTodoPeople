package server

import (
	"fmt"
	"testing"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// Moments and notes (OpenSpec: moments, notes).
func TestMomentsAndNotes(t *testing.T) {
	_, b := owned(t)
	marta := b.add("/api/v1/people", map[string]any{"name": "Marta"})
	tom := b.add("/api/v1/people", map[string]any{"name": "Tom"})
	first := b.add("/api/v1/moments", map[string]any{"kind": "met", "day": "2026-11-02", "text": "Coffee", "place": "Lisbon", "people": []int64{num(marta), num(tom)}})
	b.add("/api/v1/moments", map[string]any{"kind": "call", "people": []int64{num(marta)}})
	if m := b.must(200, "GET", "/api/v1/moments?limit=1", nil); at(m, "moments", 0, "day") != "2026-12-17" || m["next"] == "" {
		t.Fatalf("today by itself: %v", m)
	} else if m = b.must(200, "GET", "/api/v1/moments?limit=1&before="+m["next"].(string), nil); at(m, "moments", 0, "text") != "Coffee" {
		t.Fatalf("the next page: %v", m)
	}
	if n := count(b.must(200, "GET", "/api/v1/moments?person="+tom+"&from=2026-11-01&to=2026-11-30", nil)["moments"]); n != 1 {
		t.Errorf("Tom in November: %d", n)
	}
	b.must(200, "PATCH", "/api/v1/moments/"+first, map[string]any{"text": "Tea"})
	if m := b.must(200, "GET", "/api/v1/moments/"+first, nil); at(m, "moment", "text") != "Tea" || count(at(m, "moment", "with")) != 2 {
		t.Errorf("changed: %v", m)
	}
	if p := b.must(200, "GET", "/api/v1/people/"+marta, nil); at(p, "person", "last") != "2026-12-17" || count(p["moments"]) != 2 || at(p, "months", "2026-11") != 1.0 {
		t.Errorf("last: %v", p)
	}
	b.must(200, "DELETE", "/api/v1/moments/"+first, nil)
	b.must(400, "POST", "/api/v1/moments", map[string]any{"text": "with nobody"})
	b.must(400, "POST", "/api/v1/moments", map[string]any{"people": []int64{num(tom)}, "day": "2026-13-01"})

	n := b.add("/api/v1/people/"+marta+"/notes", map[string]any{"kind": "promise", "text": "Send the book", "day": "2026-12-18"})
	b.add("/api/v1/people/"+marta+"/notes", map[string]any{"kind": "remember", "text": "Allergic to hazelnuts", "topic": "Food"})
	if l := b.must(200, "GET", "/api/v1/notes?kind=promise&who=me", nil)["notes"]; count(l) != 1 || at(l, 0, "text") != "Send the book" {
		t.Errorf("promises: %v", l)
	}
	b.must(200, "PATCH", "/api/v1/notes/"+n, map[string]any{"done": true})
	if l := b.must(200, "GET", "/api/v1/notes?kind=promise", nil)["notes"]; count(l) != 0 {
		t.Errorf("done: %v", l)
	}
	if l := b.must(200, "GET", "/api/v1/notes?kind=promise&done=1&person="+marta, nil)["notes"]; count(l) != 1 {
		t.Errorf("with those done: %v", l)
	}
	b.must(200, "DELETE", "/api/v1/notes/"+n, nil)
	b.must(400, "POST", "/api/v1/people/"+marta+"/notes", map[string]any{"kind": "gossip", "text": "x"})
}

// Today proposes a few people and says why (OpenSpec: today).
func TestToday(t *testing.T) {
	s, b := owned(t)
	circle := b.add("/api/v1/circles", map[string]any{"name": "Friends", "rhythm": 30})
	var ids []string
	for _, name := range []string{"Ann", "Ben", "Cam", "Dee", "Eve", "Fay", "Gus"} {
		id := b.add("/api/v1/people", map[string]any{"name": name, "circles": []int64{num(circle)}})
		b.add("/api/v1/moments", map[string]any{"people": []int64{num(id)}, "day": "2026-09-01"})
		ids = append(ids, id)
	}
	b.add("/api/v1/people/"+ids[0]+"/dates", map[string]any{"kind": "birthday", "on": "1990-12-20"})
	b.add("/api/v1/people/"+ids[0]+"/notes", map[string]any{"kind": "promise", "text": "The book", "day": "2026-12-17"})
	d := b.must(200, "GET", "/api/v1/today", nil)
	if count(d["hellos"]) != 3 || count(d["dates"]) != 1 || count(d["promises"]) != 1 {
		t.Fatalf("today: %v", d)
	}
	if again := b.must(200, "GET", "/api/v1/today", nil); at(again, "hellos", 0, "id") != at(d, "hellos", 0, "id") {
		t.Error("the day changes between two looks")
	}
	if more := b.must(200, "POST", "/api/v1/today/more", nil); count(more["hellos"]) != 6 {
		t.Errorf("more: %d", count(more["hellos"]))
	}
	put := jsonNumber(at(d, "hellos", 0, "id"))
	b.must(200, "POST", "/api/v1/people/"+put+"/rest", map[string]any{"days": 14})
	for _, h := range b.must(200, "GET", "/api/v1/today", nil)["hellos"].([]any) {
		if jsonNumber(at(h, "id")) == put && at(h, "state") != "later" {
			t.Error("someone put off is still proposed")
		}
	}
	b.must(400, "POST", "/api/v1/people/"+put+"/rest", map[string]any{"until": "2020-01-01"})

	// Appointments that name people they know.
	if err := s.Store.SaveEvents(t.Context(), "test", "2026-12-01", "2027-02-01", []store.Event{
		{UID: "a", Day: "2026-12-16", Time: "13:00", Title: "Lunch with Ann"}, {UID: "b", Day: "2026-12-19", Title: "Walk with Ben"}, {UID: "c", Day: "2026-12-15", Title: "Cam's concert"}, {UID: "d", Day: "2026-12-19", Title: "Dentist"},
	}, s.Now()); err != nil {
		t.Fatal(err)
	}
	if l := b.must(200, "GET", "/api/v1/appointments", nil)["appointments"]; count(l) != 1 || at(l, 0, "with", 0, "name") != "Ben" {
		t.Errorf("coming: %v", l)
	}
	past := b.must(200, "GET", "/api/v1/today", nil)["suggested"]
	if count(past) != 2 {
		t.Fatalf("past: %v", past)
	}
	b.add("/api/v1/appointments/"+jsonNumber(at(past, 0, "id"))+"/keep", map[string]any{"text": "Good soup"})
	b.must(204, "DELETE", "/api/v1/appointments/"+jsonNumber(at(past, 1, "id")), nil)
	if past := b.must(200, "GET", "/api/v1/today", nil)["suggested"]; count(past) != 0 {
		t.Errorf("still proposed: %v", past)
	}
	b.must(400, "GET", "/api/v1/appointments?from=2026-12-01&to=2020-01-01", nil)
}

// A sentence is read, shown, then kept as a whole (OpenSpec: capture).
func TestCapture(t *testing.T) {
	_, b := owned(t)
	marta := b.add("/api/v1/people", map[string]any{"name": "Marta Ferri"})
	got := b.must(200, "POST", "/api/v1/capture", map[string]any{"text": "Coffee with Marta yesterday, she is moving to Lisbon; remind me to send her the book on Friday"})
	items, _ := got["items"].([]any)
	if len(items) < 2 || at(items, 0, "kind") != "moment" || at(items, 0, "day") != "2026-12-16" || jsonNumber(at(items, 0, "people", 0)) != marta {
		t.Fatalf("read as: %s", jsonText(got))
	}
	if n := count(b.must(200, "GET", "/api/v1/moments", nil)["moments"]); n != 0 {
		t.Fatal("reading a sentence kept something")
	}
	b.must(201, "POST", "/api/v1/capture/save", map[string]any{"items": []any{
		map[string]any{"kind": "moment", "people": []int64{num(marta)}, "new": []string{"Zoe"}, "text": "Coffee", "day": "2026-12-16", "moment": "met"},
		map[string]any{"kind": "promise", "people": []int64{num(marta)}, "text": "Send her the book", "day": "2026-12-18", "who": "me"},
	}})
	if p := b.must(200, "GET", "/api/v1/people?q=zoe", nil)["people"]; count(p) != 1 {
		t.Errorf("someone new: %v", p)
	}
	if n := count(b.must(200, "GET", "/api/v1/notes?kind=promise", nil)["notes"]); n != 1 {
		t.Errorf("%d promises", n)
	}
	// What was read goes back as it was, unless a name is still unclear.
	b.must(201, "POST", "/api/v1/capture/save", map[string]any{"items": b.must(200, "POST", "/api/v1/capture", map[string]any{"text": "Call with Marta about the boat"})["items"]})
	b.must(400, "POST", "/api/v1/capture/save", map[string]any{"items": []any{
		map[string]any{"kind": "moment", "people": []int64{num(marta)}, "text": "Boat", "unsure": []any{map[string]any{"word": "Tom", "ids": []int64{1, 2}}}},
	}})
	// All or none.
	before := count(b.must(200, "GET", "/api/v1/moments", nil)["moments"])
	b.must(400, "POST", "/api/v1/capture/save", map[string]any{"items": []any{
		map[string]any{"kind": "moment", "people": []int64{num(marta)}, "text": "Half"},
		map[string]any{"kind": "moment", "people": []int64{9999}, "text": "Other half"},
	}})
	if after := count(b.must(200, "GET", "/api/v1/moments", nil)["moments"]); after != before {
		t.Errorf("half of it was kept: %d, then %d", before, after)
	}
	b.must(400, "POST", "/api/v1/capture", map[string]any{"text": " "})
	// Written on another day, without a network: "yesterday" is said from then, and an answer that was lost is not saved twice.
	late := b.must(200, "POST", "/api/v1/capture", map[string]any{"text": "Saw Marta", "day": "2026-01-10"})["items"]
	if on := late.([]any)[0].(map[string]any)["day"]; on != "2026-01-10" {
		t.Errorf("written on another day: %v", late)
	}
	once := map[string]any{"items": late, "once": "a1b2"}
	first, second := b.must(201, "POST", "/api/v1/capture/save", once), b.must(201, "POST", "/api/v1/capture/save", once)
	if fmt.Sprint(first["changes"]) != fmt.Sprint(second["changes"]) {
		t.Errorf("saved twice: %v and %v", first, second)
	}
	for _, on := range []string{"yesterday", "2099-01-01"} {
		b.must(400, "POST", "/api/v1/capture", map[string]any{"text": "Saw Marta", "day": on})
	}
	b.must(400, "POST", "/api/v1/capture/save", map[string]any{"items": []any{}})
	if r := b.must(200, "GET", "/api/v1/search?q=coffee&limit=5", nil); count(r["moments"]) != 1 {
		t.Errorf("search: %v", r)
	}
}
