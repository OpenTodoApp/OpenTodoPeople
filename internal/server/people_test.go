package server

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// Adding, finding, changing and removing people, each change with a way back (OpenSpec: people).
func TestPeople(t *testing.T) {
	_, b := owned(t)
	friends := b.add("/api/v1/circles", map[string]any{"name": "Friends", "hue": "teal", "rhythm": 60})
	eats := b.add("/api/v1/fields", map[string]any{"name": "Eats", "kind": "choice", "options": []string{"Everything", "Vegan"}})
	marta := b.add("/api/v1/people", map[string]any{"name": "Marta Ferri", "place": "Lisbon", "interests": []string{"jazz"}, "circles": []int64{num(friends)}, "birthday": "1986-12-27",
		"ways": []map[string]string{{"kind": "email", "value": "marta@example.org"}}, "fields": map[string]string{eats: "Vegan"}})
	got := b.must(200, "GET", "/api/v1/people/"+marta, nil)
	if at(got, "person", "name") != "Marta Ferri" || at(got, "person", "ways", 0, "value") != "marta@example.org" || at(got, "person", "fields", eats) != "Vegan" || count(at(got, "person", "circles")) != 1 {
		t.Fatalf("Marta: %v", got)
	}
	again := b.must(201, "POST", "/api/v1/people", map[string]any{"name": "marta ferri"})
	if at(again, "alike", 0, "name") != "Marta Ferri" {
		t.Errorf("alike: %v", again)
	}
	tom := b.add("/api/v1/people", map[string]any{"name": "Tom", "starred": true})
	for q, want := range map[string]int{"marta": 2, "place:lisbon": 1, "circle:friends": 1, "eats:vegan": 1, "is:starred": 1, "-place:lisbon": 2, "born:december": 1, "nobody": 0, "": 3} {
		target := "/api/v1/people"
		if q != "" {
			target += "?q=" + q
		}
		if n := count(b.must(200, "GET", target, nil)["people"]); n != want {
			t.Errorf("%q finds %d, want %d", q, n, want)
		}
	}

	// What is given changes, the rest stays; the change can be taken back.
	change := b.must(200, "PATCH", "/api/v1/people/"+marta, map[string]any{"place": "Porto"})
	if at(change, "person", "place") != "Porto" || at(change, "person", "interests", 0) != "jazz" {
		t.Fatalf("changed: %v", change)
	}
	b.must(200, "POST", "/api/v1/history/"+jsonNumber(change["change"])+"/undo", nil)
	if at(b.must(200, "GET", "/api/v1/people/"+marta, nil), "person", "place") != "Lisbon" {
		t.Error("undo did not bring Lisbon back")
	}

	tie := b.add("/api/v1/people/"+marta+"/ties", map[string]any{"person": num(tom), "kind": "parent"})
	if knots := b.must(200, "GET", "/api/v1/ties", nil); count(at(knots, "ties")) != 1 {
		t.Errorf("who is something to whom: %v", knots)
	}
	if at(b.must(200, "GET", "/api/v1/people/"+tom, nil), "person", "ties", 0, "kind") != "child" {
		t.Error("the other side of a tie")
	}
	b.must(200, "DELETE", "/api/v1/ties/"+tie, nil)

	date := b.add("/api/v1/people/"+tom+"/dates", map[string]any{"kind": "other", "label": "The day we met", "on": "--12-20"})
	b.must(200, "PATCH", "/api/v1/dates/"+date, map[string]any{"label": "The night train"})
	dates := b.must(200, "GET", "/api/v1/dates?within=30", nil)["dates"]
	if count(dates) != 2 || at(dates, 0, "label") != "The night train" || at(dates, 1, "turns") != 40.0 {
		t.Errorf("dates: %v", dates)
	}
	b.must(200, "DELETE", "/api/v1/dates/"+date, nil)

	b.must(200, "POST", "/api/v1/people/many", map[string]any{"people": []int64{num(marta), num(tom)}, "addCircle": num(friends)})
	b.must(200, "PATCH", "/api/v1/circles/"+friends, map[string]any{"name": "Good friends", "rhythm": 30})
	if c := b.must(200, "GET", "/api/v1/circles", nil)["circles"]; at(c, 0, "people") != 2.0 || at(c, 0, "name") != "Good friends" {
		t.Errorf("circles: %v", c)
	}
	b.must(200, "DELETE", "/api/v1/circles/"+friends, nil)
	b.must(200, "PATCH", "/api/v1/fields/"+eats, map[string]any{"name": "Food"})
	if f := b.must(200, "GET", "/api/v1/fields", nil)["fields"]; at(f, 0, "name") != "Food" {
		t.Errorf("fields: %v", f)
	}
	b.must(200, "DELETE", "/api/v1/fields/"+eats, nil)

	gone := b.must(200, "DELETE", "/api/v1/people/"+tom, nil)
	b.must(404, "GET", "/api/v1/people/"+tom, nil)
	b.must(200, "POST", "/api/v1/history/"+jsonNumber(gone["change"])+"/undo", nil)
	b.must(200, "GET", "/api/v1/people/"+tom, nil)

	for _, bad := range []map[string]any{{}, {"name": " "}, {"name": "x", "birthday": "tomorrow"}, {"name": "x", "timezone": "Mars/Base"}, {"name": "x", "nosuch": 1}, {"name": "x", "circles": []int64{99}}} {
		if w, _ := b.call("POST", "/api/v1/people", bad); w.Code != 400 && w.Code != 404 {
			t.Errorf("%v: %d %s", bad, w.Code, w.Body)
		}
	}
}

func jsonNumber(v any) string { return strings.TrimSuffix(strings.TrimRight(jsonText(v), " "), ".0") }

func TestPhotosOfPeople(t *testing.T) {
	_, b := owned(t)
	id := b.add("/api/v1/people", map[string]any{"name": "Tom"})
	b.must(400, "PUT", "/api/v1/people/"+id+"/photo", "<svg onload=alert(1)>")
	hash, _ := b.must(200, "PUT", "/api/v1/people/"+id+"/photo", string(squarePNG(t, 300)))["photo"].(string)
	w, _ := b.call("GET", "/api/v1/photos/"+hash, nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/jpeg" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatalf("photo %q: %d %v", hash, w.Code, w.Header())
	}
	(&browser{t: t, s: b.s}).must(401, "GET", "/api/v1/photos/"+hash, nil)
	b.must(200, "DELETE", "/api/v1/people/"+id+"/photo", nil)
}

// Deleting for good leaves no trace, and only a person can (OpenSpec: privacy, "Someone can be deleted for good").
func TestForever(t *testing.T) {
	s, b := owned(t)
	id := b.add("/api/v1/people", map[string]any{"name": "Zebedee Quux"})
	b.add("/api/v1/moments", map[string]any{"people": []int64{num(id)}, "text": "Zebedee said a secret"})
	agent := agentOf(b)
	agent.must(403, "DELETE", "/api/v1/people/"+id+"/forever", nil)
	b.must(204, "DELETE", "/api/v1/people/"+id+"/forever", nil)
	b.must(404, "GET", "/api/v1/people/"+id, nil)
	w, _ := b.call("GET", "/api/v1/history", nil)
	x, _ := b.call("GET", "/api/v1/export?format=json", nil)
	if strings.Contains(w.Body.String()+x.Body.String(), "Zebedee") {
		t.Errorf("a trace is left: %s", w.Body)
	}
	_ = s
}

// What is private is the owner's alone: no token sees it, by any way there is (OpenSpec: privacy).
func TestPrivateStaysPrivate(t *testing.T) {
	_, b := owned(t)
	open := b.add("/api/v1/people", map[string]any{"name": "Marta", "birthday": "--12-20"})
	hidden := b.add("/api/v1/people", map[string]any{"name": "Xanthippe", "private": true, "birthday": "--12-20", "place": "Xanadu"})
	b.add("/api/v1/moments", map[string]any{"people": []int64{num(hidden)}, "text": "xylophone lesson"})
	b.add("/api/v1/moments", map[string]any{"people": []int64{num(open)}, "text": "xenial talk", "private": true})
	note := b.add("/api/v1/people/"+open+"/notes", map[string]any{"kind": "remember", "text": "xerophilous", "private": true})
	agent := agentOf(b)
	for _, path := range []string{"/people", "/people/" + open, "/people?q=x", "/search?q=x", "/moments", "/notes", "/dates", "/today", "/history", "/tidy", "/export?format=json", "/export?format=vcf", "/export?format=csv", "/appointments"} {
		w, _ := agent.call("GET", "/api/v1"+path, nil)
		if w.Code != 200 {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
		for _, word := range []string{"Xan", "xylo", "xenial", "xero"} {
			if strings.Contains(w.Body.String(), word) {
				t.Errorf("%s tells a token %q: %s", path, word, w.Body)
			}
		}
	}
	agent.must(404, "GET", "/api/v1/people/"+hidden, nil)
	agent.must(404, "PATCH", "/api/v1/people/"+hidden, map[string]any{"private": false})
	agent.must(404, "PATCH", "/api/v1/notes/"+note, map[string]any{"text": "found"})
	agent.must(400, "PATCH", "/api/v1/people/"+open, map[string]any{"private": true})
	agent.must(404, "DELETE", "/api/v1/people/"+hidden, nil)
	agent.must(404, "POST", "/api/v1/people/"+hidden+"/notes", map[string]any{"text": "x"})
	if out, bad := tool(t, agent, "get_person", map[string]any{"id": num(hidden)}); !bad {
		t.Errorf("MCP: %v", out)
	}
	if n := count(b.must(200, "GET", "/api/v1/people", nil)["people"]); n != 2 {
		t.Errorf("the owner sees %d", n)
	}
}

// A token made to read reads, and changes nothing by any way.
func TestReadOnlyTokens(t *testing.T) {
	s, b := owned(t)
	id := b.add("/api/v1/people", map[string]any{"name": "Marta"})
	secret := b.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "looks", "readOnly": true})["secret"].(string)
	r := &browser{t: t, s: s, token: secret}
	r.must(200, "GET", "/api/v1/people", nil)
	r.must(200, "POST", "/api/v1/capture", map[string]any{"text": "Called Marta"})
	for _, c := range [][2]string{{"POST", "/people"}, {"PATCH", "/people/" + id}, {"DELETE", "/people/" + id}, {"POST", "/capture/save"}, {"POST", "/moments"}, {"PATCH", "/choices"}, {"POST", "/today/more"}, {"POST", "/import"}} {
		if w, out := r.call(c[0], "/api/v1"+c[1], map[string]any{}); w.Code != 403 || at(out, "error", "code") != "read_only" {
			t.Errorf("%v: %d %s", c, w.Code, w.Body)
		}
	}
	if out, bad := tool(t, r, "list_people", nil); bad || count(out["people"]) != 1 {
		t.Errorf("reading over MCP: %v", out)
	}
	if out, bad := tool(t, r, "add_person", map[string]any{"name": "X"}); !bad {
		t.Errorf("changed over MCP: %v", out)
	}
}

// An app password opens the address book and nothing else.
func TestAppPasswordsOpenOnlyContacts(t *testing.T) {
	s, b := owned(t)
	secret := b.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "phone", "app": true})["secret"].(string)
	phone := &browser{t: t, s: s, token: secret}
	phone.must(401, "GET", "/api/v1/people", nil)
	r := httptest.NewRequest("PROPFIND", "/dav/", nil)
	r.SetBasicAuth("a@example.com", secret)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 207 {
		t.Fatalf("contacts: %d %s", w.Code, w.Body)
	}
	list := b.must(200, "GET", "/api/v1/tokens", nil)
	if count(list["tokens"]) != 1 || strings.Contains(jsonText(list), secret) {
		t.Fatalf("tokens: %v", list)
	}
	b.must(204, "DELETE", "/api/v1/tokens/"+at(list, "tokens", 0, "id").(string), nil)
	w = httptest.NewRecorder()
	r = httptest.NewRequest("PROPFIND", "/dav/", nil)
	r.SetBasicAuth("a@example.com", secret)
	if s.ServeHTTP(w, r); w.Code != 401 {
		t.Fatalf("revoked: %d", w.Code)
	}
}
