package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// browser keeps a cookie between requests, as a browser does.
type browser struct {
	t      *testing.T
	s      *Server
	cookie string
	// token, when set, signs in like a script: a bearer token, no cookie and no Origin.
	token string
	// prefer is the Prefer header, when set.
	prefer string
	// kind is the Content-Type header, when set.
	kind string
}

// keep holds a cookie as a browser does: in the place of the one of the same name, or not at all once it is over.
func (b *browser) keep(c *http.Cookie) {
	kept := slices.DeleteFunc(strings.Split(b.cookie, "; "), func(k string) bool { return k == "" || strings.HasPrefix(k, c.Name+"=") })
	if c.MaxAge >= 0 {
		kept = append(kept, c.Name+"="+c.Value)
	}
	b.cookie = strings.Join(kept, "; ")
}

func (b *browser) call(method, target string, body any) (*httptest.ResponseRecorder, map[string]any) {
	b.t.Helper()
	var sent string
	switch v := body.(type) {
	case nil:
	case string:
		sent = v
	default:
		j, _ := json.Marshal(v)
		sent = string(j)
	}
	r := httptest.NewRequest(method, target, strings.NewReader(sent))
	switch {
	case b.token != "":
		r.Header.Set("Authorization", "Bearer "+b.token)
	default:
		r.Header.Set("Origin", origin(b.s.PublicURL))
		if b.cookie != "" {
			r.Header.Set("Cookie", b.cookie)
		}
	}
	if b.prefer != "" {
		r.Header.Set("Prefer", b.prefer)
	}
	if b.kind != "" {
		r.Header.Set("Content-Type", b.kind)
	}
	w := httptest.NewRecorder()
	b.s.ServeHTTP(w, r)
	record(b.s, r, []byte(sent), w)
	for _, c := range w.Result().Cookies() {
		b.keep(c)
	}
	out := map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func (b *browser) must(status int, method, target string, body any) map[string]any {
	b.t.Helper()
	w, out := b.call(method, target, body)
	if w.Code != status {
		b.t.Fatalf("%s %s: %d, want %d: %s", method, target, w.Code, status, w.Body)
	}
	return out
}

// rpc calls the MCP server as an agent does.
func rpc(t *testing.T, b *browser, method string, params any) map[string]any {
	t.Helper()
	out := b.must(200, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 7, "method": method, "params": params})
	if out["id"].(float64) != 7 {
		t.Fatalf("id %v", out)
	}
	if e, ok := out["error"]; ok {
		t.Fatalf("%s: %v", method, e)
	}
	return out["result"].(map[string]any)
}

// tool calls one tool and decodes its text; isError is returned beside.
func tool(t *testing.T, b *browser, name string, args any) (map[string]any, bool) {
	t.Helper()
	res := rpc(t, b, "tools/call", map[string]any{"name": name, "arguments": args})
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if res["isError"] == true {
		return map[string]any{"message": text}, true
	}
	out := map[string]any{}
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("%s: %v: %s", name, err, text)
	}
	return out, false
}

// owned is a server with its owner signed in, on a day that does not move: Thursday 17 December 2026, 10:00 UTC.
func owned(t *testing.T) (*Server, *browser) {
	t.Helper()
	s := newServer(t, "http://localhost:8080", false)
	at := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return at }
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	return s, b
}

// agentOf is a script or an assistant with a token of the owner's.
func agentOf(b *browser) *browser {
	b.t.Helper()
	return &browser{t: b.t, s: b.s, token: b.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "agent"})["secret"].(string)}
}

// add posts something new and gives its id, as text for an address.
func (b *browser) add(path string, body any) string {
	b.t.Helper()
	return fmt.Sprint(int64(b.must(201, "POST", path, body)["id"].(float64)))
}

// num is an id as a body carries it.
func num(id string) int64 {
	var n int64
	_, _ = fmt.Sscan(id, &n)
	return n
}

// at walks an answer: at(out, "people", 0, "name").
func at(v any, path ...any) any {
	for _, p := range path {
		switch p := p.(type) {
		case string:
			m, ok := v.(map[string]any)
			if !ok {
				return nil
			}
			v = m[p]
		case int:
			l, ok := v.([]any)
			if !ok || p >= len(l) {
				return nil
			}
			v = l[p]
		}
	}
	return v
}

func count(v any) int { l, _ := v.([]any); return len(l) }

func jsonText(v any) string { b, _ := json.Marshal(v); return string(b) }
