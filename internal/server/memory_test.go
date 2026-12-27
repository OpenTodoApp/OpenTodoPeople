package server

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// Someone's life, photos and what happened in other years (OpenSpec: memory).
func TestMemory(t *testing.T) {
	_, b := owned(t) // it is 2026-12-17
	marta := b.add("/api/v1/people", map[string]any{"name": "Marta"})
	leo := b.add("/api/v1/people", map[string]any{"name": "Leo"})
	ids := []int64{num(marta)}
	b.add("/api/v1/moments", map[string]any{"kind": "home", "day": "2019", "text": "To Lisbon", "people": ids})
	wedding := b.add("/api/v1/moments", map[string]any{"kind": "love", "day": "2026-12", "people": ids})
	b.must(400, "POST", "/api/v1/moments", map[string]any{"kind": "met", "day": "2019", "people": ids})
	b.must(400, "PATCH", "/api/v1/moments/"+wedding, map[string]any{"kind": "met"})
	p := b.must(200, "GET", "/api/v1/people/"+marta, nil)
	if count(p["life"]) != 2 || at(p, "life", 1, "day") != "2019" || count(p["moments"]) != 0 || at(p, "person", "last") != nil || count(p["months"]) != 0 {
		t.Errorf("a life is not having been in touch: %v", p)
	}
	if n := count(b.must(200, "GET", "/api/v1/people?q=met:2019", nil)["people"]); n != 0 {
		t.Errorf("they did not meet then: %d", n)
	}

	last := b.add("/api/v1/moments", map[string]any{"day": "2025-12-19", "text": "Snow in Porto", "people": ids})
	b.add("/api/v1/moments", map[string]any{"day": "2024-12-17", "people": ids})                                         // nothing to recall
	b.add("/api/v1/moments", map[string]any{"day": "2025-12-16", "kind": "loss", "text": "Her father", "people": ids})   // not unasked
	b.add("/api/v1/moments", map[string]any{"day": "2025-12-17", "text": "Leo's last tea", "people": []int64{num(leo)}}) // he died since
	b.must(200, "PATCH", "/api/v1/people/"+leo, map[string]any{"diedOn": "2026-03"})
	b.must(400, "GET", "/api/v1/memories?day=today", nil)
	if m := b.must(200, "GET", "/api/v1/memories", nil); count(m["moments"]) != 1 || at(m, "moments", 0, "text") != "Snow in Porto" {
		t.Errorf("memories: %v", m)
	}
	if d := b.must(200, "GET", "/api/v1/today", nil); count(d["memories"]) != 1 {
		t.Errorf("today recalls: %v", d["memories"])
	}
	b.must(200, "PATCH", "/api/v1/choices", map[string]any{"memories": false})
	if d := b.must(200, "GET", "/api/v1/today", nil); count(d["memories"]) != 0 {
		t.Errorf("today recalls unasked: %v", d["memories"])
	}

	photos := "/api/v1/moments/" + last + "/photos"
	b.must(400, "POST", photos, "<svg onload=alert(1)>")
	b.must(404, "POST", "/api/v1/moments/999/photos", string(squarePNG(t, 300)))
	added := b.must(201, "POST", photos, string(squarePNG(t, 900)))
	m := b.must(200, "GET", "/api/v1/moments?photos=1&limit=5", nil)
	if count(m["moments"]) != 1 || at(m, "moments", 0, "photos", 0, "width") != 900.0 || m["first"] != "2019" {
		t.Fatalf("with a photo: %v", m)
	}
	hash, _ := at(m, "moments", 0, "photos", 0, "photo").(string)
	if w, _ := b.call("GET", "/api/v1/photos/"+hash, nil); w.Code != 200 || w.Header().Get("Content-Type") != "image/jpeg" {
		t.Errorf("the photo: %d", w.Code)
	}
	w, _ := b.call("GET", "/api/v1/export?format=zip", nil)
	z, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil || len(z.File) != 2 || !strings.Contains(z.File[1].Name, hash) {
		t.Errorf("the archive: %v", err)
	}
	id := fmt.Sprint(added["id"])
	b.must(200, "DELETE", "/api/v1/moments/photos/"+id, nil)
	b.must(404, "DELETE", "/api/v1/moments/photos/"+id, nil)
	h := b.must(200, "GET", "/api/v1/history", nil)
	b.must(200, "POST", "/api/v1/history/"+fmt.Sprint(at(h, "history", 0, "id"))+"/undo", nil)
	if m := b.must(200, "GET", "/api/v1/moments/"+last, nil); count(at(m, "moment", "photos")) != 1 {
		t.Errorf("the photo came back: %v", m)
	}
	b.must(200, "GET", "/api/v1/moments?life=1", nil)
	b.must(400, "GET", "/api/v1/moments?life=perhaps", nil)

	// For good means the photos too.
	b.must(204, "DELETE", "/api/v1/people/"+marta+"/forever", nil)
	b.must(404, "GET", "/api/v1/photos/"+hash, nil)
}
