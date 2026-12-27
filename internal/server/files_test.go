package server

import (
	"strings"
	"testing"
)

// People in from a file, shown before they are kept, and out again (OpenSpec: files).
func TestImportAndExport(t *testing.T) {
	_, b := owned(t)
	card := "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Marta Ferri\r\nN:Ferri;Marta;;;\r\nEMAIL:marta@example.org\r\nBDAY:1986-04-12\r\nCATEGORIES:Friends\r\nEND:VCARD\r\n"
	if got := b.must(200, "POST", "/api/v1/import?preview=1", card); got["people"] != 1.0 || got["kind"] != "vcard" {
		t.Fatalf("preview: %v", got)
	}
	if n := count(b.must(200, "GET", "/api/v1/people", nil)["people"]); n != 0 {
		t.Fatal("a preview kept someone")
	}
	b.must(200, "POST", "/api/v1/import", card)
	b.must(200, "POST", "/api/v1/import", card)
	if p := b.must(200, "GET", "/api/v1/people", nil)["people"]; count(p) != 1 || at(p, 0, "name") != "Marta Ferri" {
		t.Fatalf("twice the same file: %v", p)
	}
	table := "Full name,City,Born\nTom Okafor,London,1988-06-21\n"
	// Only some of a file.
	three := "BEGIN:VCARD\nFN:Una\nEND:VCARD\nBEGIN:VCARD\nFN:Bo\nEND:VCARD\nBEGIN:VCARD\nFN:Cy\nEND:VCARD\n"
	if got := b.must(200, "POST", "/api/v1/import?preview=1", three); jsonText(got["names"]) != `["Una","Bo","Cy"]` {
		t.Fatalf("names: %v", got)
	}
	b.must(400, "POST", "/api/v1/import?only=0,9", three)
	some := b.must(200, "POST", "/api/v1/import?only=0,2-2", three)
	if some["people"] != 2.0 {
		t.Fatalf("only some: %v", some)
	}
	b.must(200, "POST", "/api/v1/history/"+jsonNumber(at(some, "done", "change"))+"/undo", nil)
	got := b.must(200, "POST", "/api/v1/import?preview=1", table)
	if got["table"] == nil {
		t.Fatalf("a sheet: %v", got)
	}
	b.must(200, "POST", "/api/v1/import?columns=name,place,birthday", table)
	if p := b.must(200, "GET", "/api/v1/people?q=place:london", nil)["people"]; count(p) != 1 {
		t.Errorf("Tom: %v", p)
	}
	b.must(400, "POST", "/api/v1/import?columns=name,nonsense,birthday", table)
	b.must(400, "POST", "/api/v1/import", "{\"not\":\"monica\"}")
	for format, want := range map[string]string{"vcf": "BEGIN:VCARD", "csv": "Marta Ferri", "json": `"Marta Ferri"`} {
		w, _ := b.call("GET", "/api/v1/export?format="+format, nil)
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) || !strings.Contains(w.Header().Get("Content-Disposition"), "attachment") {
			t.Errorf("%s: %d %v", format, w.Code, w.Header())
		}
	}
	b.must(400, "GET", "/api/v1/export?format=exe", nil)
}

// Names that a sheet would run as a formula stay names.
func TestExportedSheetsRunNothing(t *testing.T) {
	_, b := owned(t)
	b.add("/api/v1/people", map[string]any{"name": "=HYPERLINK(\"http://evil\")"})
	w, _ := b.call("GET", "/api/v1/export?format=csv", nil)
	for _, line := range strings.Split(w.Body.String(), "\n") {
		if strings.HasPrefix(strings.TrimLeft(line, `"`), "=") {
			t.Errorf("a formula: %s", line)
		}
	}
}

// Two who are one, and the way back (OpenSpec: tidy).
func TestTidy(t *testing.T) {
	_, b := owned(t)
	a := b.add("/api/v1/people", map[string]any{"name": "Marta Ferri", "ways": []map[string]string{{"kind": "email", "value": "marta@example.org"}}})
	c := b.add("/api/v1/people", map[string]any{"name": "Marta F.", "place": "Lisbon", "ways": []map[string]string{{"kind": "email", "value": "MARTA@example.org"}}})
	d := b.add("/api/v1/people", map[string]any{"name": "Tom"})
	e := b.add("/api/v1/people", map[string]any{"name": "Tom"})
	if n := count(b.must(200, "GET", "/api/v1/tidy", nil)["pairs"]); n != 2 {
		t.Fatalf("%d pairs", n)
	}
	b.must(204, "POST", "/api/v1/tidy/apart", map[string]any{"a": num(d), "b": num(e)})
	got := b.must(200, "POST", "/api/v1/people/"+a+"/merge", map[string]any{"from": num(c)})
	if n := count(b.must(200, "GET", "/api/v1/tidy", nil)["pairs"]); n != 0 {
		t.Errorf("%d pairs left", n)
	}
	if p := b.must(200, "GET", "/api/v1/people/"+a, nil); at(p, "person", "place") != "Lisbon" {
		t.Errorf("merged: %v", p)
	}
	b.must(200, "POST", "/api/v1/history/"+jsonNumber(got["change"])+"/undo", nil)
	if p := b.must(200, "GET", "/api/v1/people/"+c, nil); at(p, "person", "name") != "Marta F." {
		t.Errorf("split: %v", p)
	}
	h := b.must(200, "GET", "/api/v1/history?limit=2&person="+a, nil)
	if count(h["history"]) == 0 {
		t.Errorf("history: %v", h)
	}
}

func TestChoices(t *testing.T) {
	_, b := owned(t)
	c := b.must(200, "GET", "/api/v1/choices", nil)
	if c["hellos"] != 3.0 || c["today"] != "2026-12-17" {
		t.Fatalf("choices: %v", c)
	}
	b.must(200, "PATCH", "/api/v1/choices", map[string]any{"timezone": "Pacific/Auckland", "kinds": []map[string]any{{"name": "Climbed"}}, "page": []string{"promises", "moments"}})
	c = b.must(200, "GET", "/api/v1/choices", nil)
	if c["today"] != "2026-12-17" || at(c, "kinds", 0, "name") != "Climbed" || c["hellos"] != 3.0 {
		t.Errorf("changed: %v", c)
	}
	for _, bad := range []map[string]any{{"hellos": 99}, {"timezone": "Moon"}, {"digest": "25:00"}, {"page": []string{"nosuch"}}} {
		b.must(400, "PATCH", "/api/v1/choices", bad)
	}
}

// Every tool that takes nothing answers, and what a tool refuses is said in words (OpenSpec: agents).
func TestEveryPlainTool(t *testing.T) {
	_, b := owned(t)
	b.add("/api/v1/people", map[string]any{"name": "Marta"})
	agent := agentOf(b)
	for _, m := range mcpTools {
		if len(m.Required) > 0 || !strings.HasPrefix(m.Route, "GET ") || m.Name == "opentodo_projects" || m.Name == "list_backups" {
			continue
		}
		if out, bad := tool(t, agent, m.Name, map[string]any{}); bad {
			t.Errorf("%s: %v", m.Name, out)
		}
	}
	added, bad := tool(t, agent, "add_person", map[string]any{"name": "Tom", "place": "London"})
	if bad {
		t.Fatal(added)
	}
	id := added["id"]
	tool(t, agent, "change_person", map[string]any{"id": id, "place": "Leeds"})
	if out, bad := tool(t, agent, "get_person", map[string]any{"id": id}); bad || at(out, "person", "place") != "Leeds" {
		t.Errorf("get_person: %v", out)
	}
	if out, bad := tool(t, agent, "list_people", map[string]any{"q": "place:leeds"}); bad || count(out["people"]) != 1 {
		t.Errorf("list_people: %v", out)
	}
	if out, bad := tool(t, agent, "add_person", map[string]any{"name": ""}); !bad || out["message"] == "" {
		t.Errorf("nobody added: %v", out)
	}
	if res := rpc(t, agent, "tools/call", map[string]any{"name": "export_people", "arguments": map[string]any{"format": "vcf"}}); !strings.Contains(jsonText(res), "BEGIN:VCARD") {
		t.Errorf("export: %v", res)
	}
	if h := b.must(200, "GET", "/api/v1/history", nil)["history"]; at(h, 0, "by") != "agent" {
		t.Errorf("the history says who: %v", at(h, 0))
	}
}

// What one People exported, another reads back: everything, with the photos (OpenSpec: files, "Another server").
func TestFromOnePeopleToAnother(t *testing.T) {
	_, from := owned(t)
	circle := from.add("/api/v1/circles", map[string]any{"name": "Climbing", "hue": "green", "rhythm": 30})
	field := from.add("/api/v1/fields", map[string]any{"name": "Eats", "kind": "text"})
	kinds := from.must(200, "PATCH", "/api/v1/choices", map[string]any{"kinds": []any{map[string]any{"name": "Climbed"}}})
	marta := from.add("/api/v1/people", map[string]any{"name": "Marta", "birthday": "--12-20", "circles": []int64{num(circle)}, "fields": map[string]string{field: "Fish"}, "rhythm": 14, "private": true})
	twin := from.add("/api/v1/people", map[string]any{"name": "Marta"})
	from.must(200, "PUT", "/api/v1/people/"+marta+"/photo", string(squarePNG(t, 300)))
	from.add("/api/v1/people/"+marta+"/ties", map[string]any{"person": num(twin), "kind": "sibling"})
	from.add("/api/v1/people/"+twin+"/notes", map[string]any{"kind": "promise", "text": "The keys", "who": "them"})
	both := []int64{num(marta), num(twin)}
	climb := from.add("/api/v1/moments", map[string]any{"kind": at(kinds, "kinds", 0, "id"), "text": "The long one", "people": both})
	from.must(201, "POST", "/api/v1/moments/"+climb+"/photos", string(squarePNG(t, 500)))
	from.add("/api/v1/moments", map[string]any{"kind": "home", "day": "2019", "people": both})
	w, _ := from.call("GET", "/api/v1/export?format=zip", nil)
	archive := w.Body.String()

	_, to := owned(t)
	if got := to.must(200, "POST", "/api/v1/import?preview=1", archive); got["kind"] != "people" || at(got, "done", "added") != 2.0 {
		t.Fatalf("preview: %v", got)
	}
	if n := count(to.must(200, "GET", "/api/v1/people", nil)["people"]); n != 0 {
		t.Fatal("a preview kept someone")
	}
	done := to.must(200, "POST", "/api/v1/import", archive)
	for range 2 {
		list := to.must(200, "GET", "/api/v1/people?q=circle:climbing", nil)["people"]
		p := to.must(200, "GET", "/api/v1/people/"+jsonNumber(at(list, 0, "id")), nil)
		if count(list) != 1 || at(p, "person", "private") != true || at(p, "person", "photo") == nil || count(at(p, "person", "dates")) != 1 || count(at(p, "person", "ties")) != 1 || at(p, "person", "rhythm") != 14.0 ||
			count(p["life"]) != 1 || count(p["moments"]) != 1 || count(at(p, "moments", 0, "with")) != 2 || count(at(p, "moments", 0, "photos")) != 1 || !strings.Contains(jsonText(at(p, "person", "fields")), "Fish") {
			t.Fatalf("Marta there: %v", p)
		}
		if all := to.must(200, "GET", "/api/v1/people", nil)["people"]; count(all) != 2 {
			t.Fatalf("everyone there: %v", all)
		}
		if again := to.must(200, "POST", "/api/v1/import", archive); at(again, "done", "same") != 2.0 {
			t.Errorf("twice: %v", again["done"])
		}
	}
	if c := to.must(200, "GET", "/api/v1/circles", nil)["circles"]; at(c, 0, "rhythm") != 30.0 || at(c, 0, "hue") != "green" {
		t.Errorf("the circle: %v", c)
	}
	to.must(200, "POST", "/api/v1/history/"+jsonNumber(at(done, "done", "change"))+"/undo", nil)
	if n := count(to.must(200, "GET", "/api/v1/people", nil)["people"]); n != 0 {
		t.Errorf("undone: %d", n)
	}
	// Only one of them, and what is not an export.
	to.must(200, "POST", "/api/v1/import?only=1", archive)
	to.must(400, "POST", "/api/v1/import", archive[:len(archive)/2])
	to.must(400, "POST", "/api/v1/import", `{"app":"OpenTodo People","people":[]}`)
}
