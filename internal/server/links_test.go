package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
	"time"
)

// A calendar elsewhere proposes appointments with people one knows, and nothing of the rest (OpenSpec: calendars).
func TestCalendars(t *testing.T) {
	s, b := owned(t)
	b.add("/api/v1/people", map[string]any{"name": "Marta Ferri"})
	body := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nX-WR-CALNAME:Home\r\nBEGIN:VEVENT\r\nUID:1\r\nDTSTART:20261220T180000Z\r\nSUMMARY:Dinner with Marta\r\nEND:VEVENT\r\nBEGIN:VEVENT\r\nUID:2\r\nDTSTART:20261220T080000Z\r\nSUMMARY:Dentist\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }))
	defer srv.Close()
	got := b.must(200, "POST", "/api/v1/calendars", map[string]string{"url": srv.URL + "/secret-7f"})
	if at(got, "calendars", 0, "name") != "Home" || strings.Contains(jsonText(got), "secret-7f") {
		t.Fatalf("calendars: %v", got)
	}
	if l := b.must(200, "GET", "/api/v1/appointments", nil)["appointments"]; count(l) != 1 || at(l, 0, "title") != "Dinner with Marta" {
		t.Fatalf("appointments: %v", l)
	}
	id := at(got, "calendars", 0, "id").(string)
	srv.Close()
	b.must(204, "POST", "/api/v1/links/read", nil)
	if l := b.must(200, "GET", "/api/v1/calendars", nil)["calendars"]; at(l, 0, "problem") == nil {
		t.Errorf("it cannot be read, and does not say so: %v", l)
	}
	b.must(204, "DELETE", "/api/v1/calendars/"+id, nil)
	if l := b.must(200, "GET", "/api/v1/appointments", nil)["appointments"]; count(l) != 0 {
		t.Errorf("still there: %v", l)
	}
	for _, bad := range []string{"", "ftp://x/y", "file:///etc/passwd", "https://u:p@example.com/", "nonsense"} {
		b.must(400, "POST", "/api/v1/calendars", map[string]string{"url": bad})
	}
	agentOf(b).must(403, "POST", "/api/v1/calendars", map[string]string{"url": "https://example.com/x.ics"})
	_ = s
}

// The dates, as a calendar anyone with its address can follow.
func TestTheFeedOfDates(t *testing.T) {
	s, b := owned(t)
	b.add("/api/v1/people", map[string]any{"name": "Marta", "birthday": "1986-04-12"})
	b.add("/api/v1/people", map[string]any{"name": "Xavier", "birthday": "--05-12", "private": true})
	if f := b.must(200, "GET", "/api/v1/feed", nil); f["url"] != "" && f["url"] != nil {
		t.Fatalf("on before it is asked for: %v", f)
	}
	url, _ := b.must(200, "POST", "/api/v1/feed", nil)["url"].(string)
	path := strings.TrimPrefix(url, "http://localhost:8080")
	w := do(s, "GET", path, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Marta") || strings.Contains(w.Body.String(), "Xavier") || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/calendar") {
		t.Fatalf("%s: %d %s", path, w.Code, w.Body)
	}
	if w := do(s, "GET", "/feeds/"+strings.Repeat("a", 43)+"/dates.ics", ""); w.Code != 404 {
		t.Errorf("a guess: %d", w.Code)
	}
	b.must(204, "DELETE", "/api/v1/feed", nil)
	if w := do(s, "GET", path, ""); w.Code != 404 {
		t.Errorf("stopped: %d", w.Code)
	}
}

// Webhooks are told what changed, signed, and never what is written.
func TestWebhooks(t *testing.T) {
	s, b := owned(t)
	type told struct {
		header http.Header
		body   []byte
	}
	var mu sync.Mutex
	var all []told
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		all = append(all, told{r.Header.Clone(), raw})
	}))
	defer srv.Close()
	made := b.must(201, "POST", "/api/v1/hooks", map[string]string{"url": srv.URL})
	id, key := made["id"].(string), made["key"].(string)
	if l := b.must(200, "GET", "/api/v1/hooks", nil); count(l["hooks"]) != 1 || strings.Contains(jsonText(l), key) {
		t.Fatalf("hooks: %v", l)
	}
	if got := b.must(200, "POST", "/api/v1/hooks/"+id+"/test", nil); got["ok"] != true {
		t.Fatalf("test: %v", got)
	}
	first := all[0]
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(first.header.Get("X-People-Timestamp") + "."))
	mac.Write(first.body)
	if first.header.Get("X-People-Signature") != "sha256="+hex.EncodeToString(mac.Sum(nil)) || first.header.Get("X-People-Event") != "test" {
		t.Fatalf("signature: %v", first.header)
	}
	ctx, stop := contextFor(t)
	go s.teller(ctx)
	b.add("/api/v1/people", map[string]any{"name": "Marta Ferri"})
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		mu.Lock()
		n := len(all)
		mu.Unlock()
		if n > 1 {
			break
		}
		if time.Now().After(end) {
			t.Fatal("never told")
		}
	}
	stop()
	mu.Lock()
	defer mu.Unlock()
	if body := string(all[1].body); !strings.Contains(body, `"changes"`) || strings.Contains(body, "Marta") {
		t.Errorf("told %s", body)
	}
	b.must(204, "DELETE", "/api/v1/hooks/"+id, nil)
	b.must(404, "POST", "/api/v1/hooks/"+id+"/test", nil)
	agentOf(b).must(403, "GET", "/api/v1/hooks", nil)
}

// An address book elsewhere, read over CardDAV: this server's own, with another person's server.
func TestAddressBooks(t *testing.T) {
	theirs, tb := owned(t)
	tb.add("/api/v1/people", map[string]any{"name": "Marta Ferri", "ways": []map[string]string{{"kind": "email", "value": "marta@example.org"}}, "birthday": "1986-04-12"})
	secret := tb.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "phone", "app": true})["secret"].(string)
	srv := httptest.NewServer(theirs)
	defer srv.Close()

	_, b := owned(t)
	b.must(400, "POST", "/api/v1/books", map[string]string{"url": srv.URL, "login": "a", "password": "wrong"})
	got := b.must(200, "POST", "/api/v1/books", map[string]string{"url": srv.URL, "login": "a", "password": secret})
	if count(got["books"]) != 1 || strings.Contains(jsonText(got), secret) {
		t.Fatalf("books: %v", got)
	}
	p := b.must(200, "GET", "/api/v1/people", nil)["people"]
	if count(p) != 1 || at(p, 0, "name") != "Marta Ferri" {
		t.Fatalf("read: %v", p)
	}
	b.must(204, "POST", "/api/v1/links/read", nil)
	if p := b.must(200, "GET", "/api/v1/people", nil)["people"]; count(p) != 1 {
		t.Errorf("read twice: %v", p)
	}
	b.must(200, "GET", "/api/v1/books", nil)
	b.must(204, "DELETE", "/api/v1/books/"+at(got, "books", 0, "id").(string), nil)
	if p := b.must(200, "GET", "/api/v1/people", nil)["people"]; count(p) != 1 {
		t.Errorf("the people go with the book: %v", p)
	}
}

// The owner chooses who comes from an address book; nobody comes before (OpenSpec: address-book).
func TestChooseWhoComes(t *testing.T) {
	theirs, tb := owned(t)
	for _, n := range []string{"Marta Ferri", "The Plumber", "Tom Okafor"} {
		tb.add("/api/v1/people", map[string]any{"name": n, "ways": []map[string]string{{"kind": "phone", "value": "+39 333"}}})
	}
	secret := tb.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "phone", "app": true})["secret"].(string)
	srv := httptest.NewServer(theirs)
	defer srv.Close()

	_, b := owned(t)
	b.add("/api/v1/people", map[string]any{"name": "Tom Okafor"})
	got := b.must(200, "POST", "/api/v1/books", map[string]any{"url": srv.URL, "login": "a", "password": secret, "choose": true})
	path := "/api/v1/books/" + at(got, "books", 0, "id").(string) + "/cards"
	here := func() int { return count(b.must(200, "GET", "/api/v1/people", nil)["people"]) }
	if here() != 1 || at(got, "books", 0, "choose") != true {
		t.Fatalf("before choosing: %v", got)
	}
	cards := b.must(200, "GET", path, nil)["cards"]
	if count(cards) != 3 || at(cards, 0, "name") != "Marta Ferri" || at(cards, 0, "chosen") != false || at(cards, 0, "detail") != "+39 333" || at(cards, 2, "here") != true {
		t.Fatalf("to choose from: %v", cards)
	}
	got = b.must(200, "PUT", path, map[string]any{"cards": []any{at(cards, 0, "id")}})
	b.must(204, "POST", "/api/v1/links/read", nil)
	if here() != 2 || jsonNumber(at(got, "books", 0, "chosen")) != "1" {
		t.Fatalf("chosen one: %v", got)
	}
	b.must(200, "PUT", path, map[string]any{"all": true})
	if here() != 3 {
		t.Errorf("everyone: %d", here())
	}
	b.must(404, "GET", "/api/v1/books/nosuch/cards", nil)
	b.must(404, "PUT", "/api/v1/books/nosuch/cards", map[string]any{"all": true})
	(&browser{t: t, s: theirs}).must(401, "GET", path, nil)
}

// A phone's contacts app writes, changes and removes a card, and the owner's own notes survive it (OpenSpec: address-book).
func TestContactsOnAPhone(t *testing.T) {
	s, b := owned(t)
	id := b.add("/api/v1/people", map[string]any{"name": "Tom", "howMet": "A night train"})
	b.add("/api/v1/people", map[string]any{"name": "Xavier", "private": true})
	secret := b.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "phone", "app": true})["secret"].(string)
	ask := func(method, path, body string, more ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.SetBasicAuth("a@example.com", secret)
		r.Header.Set("Depth", "1")
		for i := 0; i+1 < len(more); i += 2 {
			r.Header.Set(more[i], more[i+1])
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	if w := ask("PROPFIND", "/.well-known/carddav", ""); w.Code/100 != 3 && w.Code != 207 {
		t.Errorf("found at: %d", w.Code)
	}
	const book = "/dav/me/books/people/"
	w := ask("PROPFIND", book, `<propfind xmlns="DAV:"><prop><getetag/></prop></propfind>`)
	if w.Code != 207 || strings.Contains(w.Body.String(), "Xavier") {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	_, rest, _ := strings.Cut(w.Body.String(), book)
	for !strings.Contains(strings.SplitN(rest, "<", 2)[0], ".vcf") {
		var ok bool
		if _, rest, ok = strings.Cut(rest, book); !ok {
			t.Fatalf("no card: %s", w.Body)
		}
	}
	card := book + strings.SplitN(rest, "<", 2)[0]
	w = ask("GET", card, "")
	etag := w.Header().Get("ETag")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "FN:Tom") || etag == "" {
		t.Fatalf("card: %d %s", w.Code, w.Body)
	}
	changed := strings.Replace(w.Body.String(), "END:VCARD", "TEL;TYPE=CELL:+44 20 7946 0018\r\nEND:VCARD", 1)
	if w := ask("PUT", card, changed, "If-Match", `"old"`); w.Code != 412 {
		t.Errorf("over a newer one: %d", w.Code)
	}
	if w := ask("PUT", card, changed, "If-Match", etag); w.Code != 204 && w.Code != 200 && w.Code != 201 {
		t.Fatalf("change: %d %s", w.Code, w.Body)
	}
	if p := b.must(200, "GET", "/api/v1/people/"+id, nil); at(p, "person", "ways", 0, "value") != "+44 20 7946 0018" || at(p, "person", "howMet") != "A night train" {
		t.Errorf("changed: %v", p["person"])
	}
	if w := ask("PUT", book+"new-1.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:new-1\r\nFN:Zoe Quinn\r\nN:Quinn;Zoe;;;\r\nEND:VCARD\r\n", "If-None-Match", "*"); w.Code != 201 {
		t.Errorf("new: %d %s", w.Code, w.Body)
	}
	w = ask("REPORT", book, `<c:addressbook-multiget xmlns="DAV:" xmlns:c="urn:ietf:params:xml:ns:carddav"><prop><getetag/><c:address-data/></prop><href>`+card+`</href></c:addressbook-multiget>`)
	if w.Code != 207 || !strings.Contains(w.Body.String(), "FN:Tom") || strings.Contains(w.Body.String(), "Zoe") {
		t.Errorf("multiget: %d %s", w.Code, w.Body)
	}
	if w := ask("DELETE", card, ""); w.Code != 204 {
		t.Errorf("remove: %d", w.Code)
	}
	if h := b.must(200, "GET", "/api/v1/history", nil)["history"]; at(h, 0, "by") != "phone" {
		t.Errorf("the history says who: %v", at(h, 0))
	}
	// Someone without the password gets nothing.
	r := httptest.NewRequest("PROPFIND", "/dav/", nil)
	nobody := httptest.NewRecorder()
	s.ServeHTTP(nobody, r)
	if nobody.Code != 401 || !strings.HasPrefix(nobody.Header().Get("WWW-Authenticate"), "Basic") {
		t.Errorf("nobody: %d", nobody.Code)
	}
}

// fakeOpenTodo is an OpenTodo with the few routes the link uses.
type fakeOpenTodo struct {
	*httptest.Server
	mu    sync.Mutex
	tasks map[string]map[string]any
}

func newOpenTodo(t *testing.T) *fakeOpenTodo {
	f := &fakeOpenTodo{tasks: map[string]map[string]any{}}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(401)
			return
		}
		answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		id := strings.TrimPrefix(r.URL.Path, "/api/v1/tasks/")
		switch {
		case r.URL.Path == "/api/v1/me":
			answer(map[string]any{"user": map[string]any{"name": "Ada", "email": "a@example.com"}, "auth": map[string]any{"scope": "write", "writes_allowed": true}})
		case r.URL.Path == "/api/v1/projects":
			answer(map[string]any{"projects": []any{map[string]any{"id": "p1", "name": "People"}}})
		case r.URL.Path == "/api/v1/labels":
			answer(map[string]any{"labels": []any{map[string]any{"id": "l1", "name": "Waiting"}, map[string]any{"id": "l2", "name": "agenda"}, map[string]any{"id": "l3", "name": "marta"}, map[string]any{"id": "l4", "name": "Xavier"}}})
		case r.URL.Path == "/api/v1/tasks/query":
			list := []any{}
			for _, task := range f.tasks {
				if task["completed_at"] == nil {
					list = append(list, task)
				}
			}
			answer(map[string]any{"tasks": list, "warnings": []any{}})
		case r.URL.Path == "/api/v1/calendar-feeds/events":
			answer(map[string]any{"events": []any{map[string]any{"id": "e1", "uid": "e1", "summary": "Lunch with Marta", "start": map[string]any{"date": "2026-12-19", "time": "12:30", "tz": "Europe/Rome"}}}})
		case r.URL.Path == "/api/v1/tasks" && r.Method == "POST":
			var task map[string]any
			_ = json.NewDecoder(r.Body).Decode(&task)
			task["id"] = fmt.Sprint("t", len(f.tasks)+1)
			f.tasks[task["id"].(string)] = task
			w.WriteHeader(201)
			answer(task)
		case r.URL.Path == "/api/v1/tasks":
			list := []any{}
			for _, task := range f.tasks {
				if task["completed_at"] != nil {
					list = append(list, task)
				}
			}
			answer(map[string]any{"tasks": list})
		case r.Method == "PATCH" && f.tasks[id] != nil:
			var change map[string]any
			_ = json.NewDecoder(r.Body).Decode(&change)
			for k, v := range change {
				f.tasks[id][k] = v
			}
			answer(f.tasks[id])
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

// Promises are tasks in OpenTodo, done on either side; appointments and calls come back (OpenSpec: opentodo).
func TestOpenTodo(t *testing.T) {
	s, b := owned(t)
	f := newOpenTodo(t)
	marta := b.add("/api/v1/people", map[string]any{"name": "Marta Ferri"})
	hidden := b.add("/api/v1/people", map[string]any{"name": "Xavier", "private": true})
	book := b.add("/api/v1/people/"+marta+"/notes", map[string]any{"kind": "promise", "text": "Send the book", "day": "2026-12-20"})
	b.add("/api/v1/people/"+marta+"/notes", map[string]any{"kind": "promise", "text": "Call the potter"})
	b.add("/api/v1/people/"+hidden+"/notes", map[string]any{"kind": "promise", "text": "A secret"})

	b.must(409, "POST", "/api/v1/opentodo/sync", nil)
	if got := b.must(200, "POST", "/api/v1/opentodo/try", map[string]any{"url": f.URL, "token": "bad"}); got["ok"] != false || got["why"] != "token" {
		t.Errorf("a wrong token: %v", got)
	}
	b.must(200, "PUT", "/api/v1/opentodo", map[string]any{"url": f.URL, "token": "good"})
	if got := b.must(200, "GET", "/api/v1/opentodo/projects", nil); at(got, "projects", 0, "name") != "People" {
		t.Errorf("projects: %v", got)
	}
	b.must(200, "PUT", "/api/v1/opentodo/choices", map[string]any{"promises": true, "hellos": false, "dates": true, "datesAhead": 7, "calendar": true, "tasks": true, "project": "p1", "projectName": "People", "labels": []string{}})
	b.must(200, "POST", "/api/v1/opentodo/sync", nil)
	b.must(200, "POST", "/api/v1/opentodo/sync", nil)
	f.mu.Lock()
	if len(f.tasks) != 2 {
		t.Fatalf("tasks: %v", f.tasks)
	}
	var sent, call string
	for id, task := range f.tasks {
		if strings.HasPrefix(task["title"].(string), "Send the book") {
			sent = id
			if at(task, "due", "date") != "2026-12-20" || task["project_id"] != "p1" || !strings.Contains(task["title"].(string), "Marta") || at(task, "origin", "url") != "http://localhost:8080/people/"+marta {
				t.Errorf("task: %v", task)
			}
		} else {
			call = id
		}
	}
	f.tasks[sent]["completed_at"] = s.Now().UnixMilli()
	f.tasks["own"] = map[string]any{"id": "own", "title": "Call Marta", "completed_at": s.Now().Add(-24 * time.Hour).UnixMilli()}
	f.mu.Unlock()
	left := b.must(200, "GET", "/api/v1/notes?kind=promise&person="+marta, nil)["notes"]
	b.must(200, "PATCH", "/api/v1/notes/"+jsonNumber(at(left, 1, "id")), map[string]any{"done": true})
	b.must(200, "PATCH", "/api/v1/notes/"+jsonNumber(at(left, 0, "id")), map[string]any{"done": true})
	b.must(200, "PATCH", "/api/v1/notes/"+book, map[string]any{"done": false})
	b.must(200, "POST", "/api/v1/opentodo/sync", nil)
	if l := b.must(200, "GET", "/api/v1/notes?kind=promise&person="+marta, nil)["notes"]; count(l) != 0 {
		t.Errorf("done there, open here: %v", l)
	}
	f.mu.Lock()
	if f.tasks[call]["completed_at"] == nil {
		t.Errorf("done here, open there: %v", f.tasks[call])
	}
	f.mu.Unlock()
	if l := b.must(200, "GET", "/api/v1/today", nil)["suggested"]; count(l) != 1 || at(l, 0, "title") != "Call Marta" {
		t.Errorf("a task that says they spoke: %v", l)
	}
	if l := b.must(200, "GET", "/api/v1/appointments", nil)["appointments"]; count(l) != 1 || at(l, 0, "title") != "Lunch with Marta" {
		t.Errorf("appointments: %v", l)
	}
	if got := b.must(200, "GET", "/api/v1/opentodo", nil); got["linked"] != true || got["problem"] != nil || strings.Contains(jsonText(got), "good") {
		t.Errorf("state: %v", got)
	}
	b.must(204, "DELETE", "/api/v1/opentodo", nil)
	if got := b.must(200, "GET", "/api/v1/opentodo", nil); got["linked"] != false {
		t.Errorf("unlinked: %v", got)
	}
}

// Open tasks about someone, by a label or their name, are beside them without an account there (OpenSpec: matters).
func TestMatters(t *testing.T) {
	s, b := owned(t)
	f := newOpenTodo(t)
	marta := b.add("/api/v1/people", map[string]any{"name": "Marta Ferri"})
	tom := b.add("/api/v1/people", map[string]any{"name": "Tom Okafor"})
	b.add("/api/v1/people", map[string]any{"name": "Xavier", "private": true})
	b.add("/api/v1/people/"+marta+"/notes", map[string]any{"kind": "promise", "who": "them", "text": "A mug"})
	b.add("/api/v1/people/"+marta+"/notes", map[string]any{"kind": "next", "text": "The kiln"})
	b.add("/api/v1/people/"+marta+"/notes", map[string]any{"kind": "promise", "text": "The book"})
	for id, task := range map[string]map[string]any{
		"w": {"title": "The address of the studio", "labels": []string{"l1", "l3"}, "due": map[string]any{"date": "2026-12-30"}},
		"k": {"title": "Trains in July", "labels": []string{"l2", "l3"}},
		"d": {"title": "Photos for Marta and Tom"},
		"x": {"title": "Something for Tom", "labels": []string{"l4"}},
		"o": {"title": "Water the plants"},
	} {
		task["id"] = id
		f.tasks[id] = task
	}
	b.must(200, "PUT", "/api/v1/opentodo", map[string]any{"url": f.URL, "token": "good"})
	b.must(200, "POST", "/api/v1/opentodo/sync", nil)

	open := func(who string) any { return at(b.must(200, "GET", "/api/v1/matters?person="+who, nil), "people", 0) }
	m := open(marta)
	if count(at(m, "waiting")) != 2 || at(m, "waiting", 0, "task", "title") != "The address of the studio" || at(m, "waiting", 0, "task", "day") != "2026-12-30" ||
		count(at(m, "talk")) != 2 || count(at(m, "mine")) != 2 { // the task made of the promise is not there twice
		t.Fatalf("open with Marta: %v", m)
	}
	if got := at(m, "waiting", 0, "task", "url"); got != f.URL+"/task/w" {
		t.Errorf("its address: %v", got)
	}
	if n := count(at(open(tom), "mine")); n != 2 {
		t.Errorf("open with Tom: %d", n)
	}
	if all := b.must(200, "GET", "/api/v1/matters", nil)["people"]; count(all) != 3 {
		t.Errorf("with everyone: %v", all)
	}
	b.must(404, "GET", "/api/v1/matters?person=999", nil)
	b.must(404, "GET", "/api/v1/tasks?person=x", nil)

	// A token sees no task that names someone private.
	secret := b.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "a script"})["secret"].(string)
	script := (&browser{t: t, s: s})
	script.token = secret
	if got := jsonText(script.must(200, "GET", "/api/v1/tasks", nil)); strings.Contains(got, "Something for Tom") || !strings.Contains(got, "Photos") {
		t.Errorf("a token sees: %s", got)
	}
	script.must(404, "POST", "/api/v1/tasks/x/done", map[string]any{})

	// The owner's word counts more than the name, and can be undone.
	change := b.must(200, "POST", "/api/v1/people/"+tom+"/tasks", map[string]any{"task": "d", "about": false})["change"]
	b.must(200, "POST", "/api/v1/people/"+tom+"/tasks", map[string]any{"task": "o"})
	b.must(404, "POST", "/api/v1/people/"+tom+"/tasks", map[string]any{"task": "nosuch"})
	if got := jsonText(open(tom)); strings.Contains(got, "Photos") || !strings.Contains(got, "Water") {
		t.Errorf("as the owner said: %s", got)
	}
	b.must(200, "POST", "/api/v1/history/"+jsonNumber(change)+"/undo", nil)
	if got := jsonText(open(tom)); !strings.Contains(got, "Photos") {
		t.Errorf("undone: %s", got)
	}

	// Ticked here is done there at once, and open again.
	b.must(200, "POST", "/api/v1/tasks/w/done", map[string]any{"done": true})
	if f.tasks["w"]["completed_at"] == nil {
		t.Error("not completed there")
	}
	if got := jsonText(b.must(200, "GET", "/api/v1/tasks", nil)); strings.Contains(got, "address of the studio") {
		t.Errorf("still open: %s", got)
	}
	b.must(200, "POST", "/api/v1/tasks/w/done", map[string]any{"done": false})
	if f.tasks["w"]["completed_at"] != nil {
		t.Error("not open again there")
	}

	b.must(204, "DELETE", "/api/v1/opentodo", nil)
	if n := count(b.must(200, "GET", "/api/v1/tasks", nil)["tasks"]); n != 0 {
		t.Errorf("unlinked, %d tasks stay", n)
	}
}

// What was kept in Read about what someone cares about.
func TestReading(t *testing.T) {
	_, b := owned(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(401)
			return
		}
		_, _ = fmt.Fprintf(w, `{"kept":[{"title":"About %s","url":"https://example.org/1","source":"A blog"},{"title":"x","url":"javascript:alert(1)"}]}`, r.URL.Query().Get("q"))
	}))
	defer srv.Close()
	id := b.add("/api/v1/people", map[string]any{"name": "Marta", "interests": []string{"jazz"}})
	if got := b.must(200, "GET", "/api/v1/read", nil); got["linked"] != false {
		t.Errorf("before: %v", got)
	}
	b.must(400, "PUT", "/api/v1/read", map[string]string{"url": srv.URL, "token": "bad"})
	b.must(200, "PUT", "/api/v1/read", map[string]string{"url": srv.URL + "/", "token": "good"})
	if got := b.must(200, "GET", "/api/v1/people/"+id+"/reading", nil)["articles"]; count(got) != 1 || at(got, 0, "title") != "About jazz" {
		t.Errorf("reading: %v", got)
	}
	b.must(204, "DELETE", "/api/v1/read", nil)
}

// OpenSpec: address-book, "A password that only reads".
func TestAppPasswordsThatOnlyRead(t *testing.T) {
	s, b := owned(t)
	b.must(201, "POST", "/api/v1/people", map[string]any{"name": "Marta Ferri"})
	made := b.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "phone", "app": true, "readOnly": true})
	if made["token"].(map[string]any)["readOnly"] != true {
		t.Fatalf("the token does not say that it only reads: %v", made["token"])
	}
	ask := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.SetBasicAuth("me", made["secret"].(string))
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	found := ask("PROPFIND", davBook, "")
	if found.Code != 207 || !strings.Contains(found.Body.String(), "Marta Ferri") || strings.Contains(found.Body.String(), "<d:write/>") {
		t.Fatalf("reading: %d %s", found.Code, found.Body)
	}
	card := "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Tom\r\nN:;Tom;;;\r\nEND:VCARD\r\n"
	for _, c := range [][2]string{{"PUT", davBook + "tom.vcf"}, {"DELETE", davBook + "tom.vcf"}} {
		if w := ask(c[0], c[1], card); w.Code != 403 {
			t.Errorf("%s: %d", c[0], w.Code)
		}
	}
	if n := len(b.must(200, "GET", "/api/v1/people", nil)["people"].([]any)); n != 1 {
		t.Errorf("%d people", n)
	}
}

// The calendars of an account are found, chosen, read, and take what the owner plans; nothing else there changes.
func TestCalendarAccount(t *testing.T) {
	s, b := owned(t)
	now, ticks := s.Now(), atomic.Int64{}
	s.Now = func() time.Time { return now.Add(time.Duration(ticks.Add(1))) } // a calendar is never read twice in the same instant
	marta := b.add("/api/v1/people", map[string]any{"name": "Marta Ferri"})
	const event = "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:1\r\nDTSTART:20261227T180000Z\r\nSUMMARY:Dinner with Marta\r\nEND:VEVENT\r\nEND:VCALENDAR"
	files := map[string]string{"/cal/home/1.ics": event}
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if _, p, _ := r.BasicAuth(); p != "app-password" {
			w.WriteHeader(401)
			return
		}
		reply := func(body string) {
			w.WriteHeader(207)
			_, _ = io.WriteString(w, `<d:multistatus xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav">`+body+`</d:multistatus>`)
		}
		one := func(href, prop string) string {
			return `<d:response><d:href>` + href + `</d:href><d:propstat><d:prop>` + prop + `</d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response>`
		}
		calendar := func(name, holds string) string {
			return `<d:displayname>` + name + `</d:displayname><d:resourcetype><d:collection/><c:calendar/></d:resourcetype><c:supported-calendar-component-set><c:comp name="` + holds + `"/></c:supported-calendar-component-set>`
		}
		switch {
		case r.URL.Path == "/.well-known/caldav":
			http.Redirect(w, r, "/me/", http.StatusMovedPermanently)
		case r.Method == "PROPFIND" && r.URL.Path == "/me/":
			reply(one("/me/", `<c:calendar-home-set><d:href>/cal/</d:href></c:calendar-home-set>`))
		case r.Method == "PROPFIND" && r.URL.Path == "/cal/":
			reply(one("/cal/", `<d:resourcetype><d:collection/></d:resourcetype>`) + one("/cal/home/", calendar("Home", "VEVENT")) + one("/cal/todo/", calendar("Reminders", "VTODO")) +
				one("https://elsewhere.example/cal/", calendar("Bait", "VEVENT")))
		case r.Method == "REPORT" && r.URL.Path == "/cal/home/":
			var all string
			for at, f := range files {
				all += one(at, `<c:calendar-data>`+f+`</c:calendar-data>`)
			}
			reply(all)
		case r.Method == "PUT" && r.Header.Get("If-None-Match") == "*":
			raw, _ := io.ReadAll(r.Body)
			files[r.URL.Path] = string(raw)
			w.WriteHeader(201)
		case r.Method == "DELETE":
			delete(files, r.URL.Path)
			w.WriteHeader(204)
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	in := map[string]any{"url": srv.URL, "login": "ada", "password": "wrong"}
	b.must(400, "POST", "/api/v1/calendars/find", in)
	in["password"] = "app-password"
	found := b.must(200, "POST", "/api/v1/calendars/find", in)["calendars"]
	if count(found) != 1 || at(found, 0, "name") != "Home" { // no reminders, and nothing on another site
		t.Fatalf("found: %v", found)
	}
	agentOf(b).must(403, "POST", "/api/v1/calendars/find", in)
	in["calendars"] = found
	list := b.must(200, "POST", "/api/v1/calendars", in)
	if b.must(200, "POST", "/api/v1/calendars", in); count(b.must(200, "GET", "/api/v1/calendars", nil)["calendars"]) != 1 {
		t.Error("the same one is there twice")
	}
	if at(list, "calendars", 0, "login") != "ada" || strings.Contains(jsonText(list), "app-password") {
		t.Fatalf("calendars: %v", list)
	}
	id := at(list, "calendars", 0, "id").(string)
	titles := func() string {
		return jsonText(b.must(200, "GET", "/api/v1/appointments", nil)["appointments"])
	}
	if !strings.Contains(titles(), "Dinner with Marta") {
		t.Fatalf("appointments: %s", titles())
	}

	plan := map[string]any{"people": []any{num(marta)}, "title": "Walk with Marta, by the river", "day": "2027-01-03", "time": "18:30", "place": "Milan"}
	made := b.must(201, "POST", "/api/v1/plans", plan)
	if made["saved"] != false || !strings.Contains(made["file"].(string), "DTSTART:20270103T") || strings.Contains(made["file"].(string), "ATTENDEE") || len(files) != 1 {
		t.Fatalf("only a file: %v", made)
	}
	plan["calendar"] = id
	made = b.must(201, "POST", "/api/v1/plans", plan)
	if made["saved"] != true || len(files) != 2 || !strings.Contains(titles(), "Walk with Marta, by the river") {
		t.Fatalf("in the calendar: %v %s", made, titles())
	}
	b.must(204, "DELETE", "/api/v1/plans/"+made["uid"].(string)+"?calendar="+id, nil)
	if len(files) != 1 || strings.Contains(titles(), "Walk") {
		t.Errorf("taken back: %v", files)
	}
	b.must(404, "DELETE", "/api/v1/plans/1?calendar="+id, nil) // not made here
	b.must(404, "POST", "/api/v1/plans", map[string]any{"people": []any{999}, "title": "x", "day": "2027-01-03"})
	b.must(400, "POST", "/api/v1/plans", map[string]any{"title": "x", "day": "soon"})
	b.must(204, "DELETE", "/api/v1/calendars/"+id, nil)
}

// Who is in the calendar and not in People is proposed to the owner, and to nobody else.
func TestWhomToKeepClose(t *testing.T) {
	s, b := owned(t)
	b.add("/api/v1/people", map[string]any{"name": "Marta Ferri"})
	if err := s.Store.SaveEvents(t.Context(), "test", "2026-12-01", "2027-02-01", []store.Event{{UID: "1", Day: "2026-12-20", Title: "Coffee with Marta Ferri", Emails: []string{"zoe@example.org"}}}, s.Now()); err != nil {
		t.Fatal(err)
	}
	loose := b.must(200, "GET", "/api/v1/people/loose", nil)
	if loose["all"] != json.Number("1") && loose["all"] != 1.0 || at(loose, "people", 0, "next", "title") != "Coffee with Marta Ferri" {
		t.Errorf("%v", loose)
	}
	if list := b.must(200, "GET", "/api/v1/strangers", nil); at(list, "strangers", 0, "name") != "Zoe" {
		t.Errorf("%v", list)
	}
	agentOf(b).must(403, "GET", "/api/v1/strangers", nil)
	b.must(400, "POST", "/api/v1/strangers/pass", map[string]any{"email": "zoe"})
	b.must(204, "POST", "/api/v1/strangers/pass", map[string]any{"email": "zoe@example.org"})
	if list := b.must(200, "GET", "/api/v1/strangers", nil); count(list["strangers"]) != 0 {
		t.Errorf("%v", list)
	}
}
