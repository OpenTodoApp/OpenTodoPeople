package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// slowModel answers what it is asked to say, only once let go.
func slowModel(t *testing.T, say string) (address string, calls *atomic.Int32, let chan struct{}, asked *atomic.Value) {
	calls, let, asked = &atomic.Int32{}, make(chan struct{}, 10), &atomic.Value{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		asked.Store(string(raw))
		calls.Add(1)
		select {
		case <-let:
		case <-r.Context().Done():
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": say}}}})
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/v1", calls, let, asked
}

// ownerWithSlowModel is a server whose AI answers when let go, with someone in it.
func ownerWithSlowModel(t *testing.T) (*Server, *browser, *atomic.Int32, chan struct{}) {
	address, calls, let, _ := slowModel(t, "OK")
	s, b := owned(t)
	b.add("/api/v1/people", map[string]any{"name": "Second Person"})
	b.must(200, "PUT", "/api/v1/ai", map[string]string{"provider": "ollama", "baseUrl": address, "model": "tiny"})
	return s, b, calls, let
}

func TestAIWait(t *testing.T) {
	s, b, _, _ := ownerWithSlowModel(t)
	if got := b.must(200, "GET", "/api/v1/ai/wait", nil); got["minutes"] != 3.0 || len(got["choices"].([]any)) != 4 {
		t.Fatalf("at first: %v", got)
	}
	if got := b.must(200, "PUT", "/api/v1/ai/wait", map[string]int{"minutes": 30}); got["minutes"] != 30.0 {
		t.Fatalf("changed: %v", got)
	}
	b.must(400, "PUT", "/api/v1/ai/wait", map[string]int{"minutes": 31})
	b.must(204, "DELETE", "/api/v1/ai", nil)
	if got := s.modelWait(t.Context()); got != 30*time.Minute {
		t.Fatalf("it stays when the AI goes, but %s", got)
	}
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if got, failed := tool(t, agent, "set_ai_wait", map[string]any{"minutes": 60}); failed || got["minutes"] != 60.0 {
		t.Fatalf("over MCP: %v", got)
	}
	if got, failed := tool(t, agent, "get_ai_wait", map[string]any{}); failed || got["minutes"] != 60.0 {
		t.Fatalf("read over MCP: %v", got)
	}
	if _, failed := tool(t, agent, "set_ai_wait", map[string]any{"minutes": 0}); !failed {
		t.Fatal("a wait of nothing is accepted")
	}
	nobody := &browser{t: t, s: s}
	nobody.must(401, "GET", "/api/v1/ai/wait", nil)
	nobody.must(401, "PUT", "/api/v1/ai/wait", map[string]int{"minutes": 10})
}

// When the time runs out the server says so, not that the provider is wrong.
func TestAISlow(t *testing.T) {
	s, b, _, _ := ownerWithSlowModel(t)
	s.minute = 10 * time.Millisecond
	got := b.must(504, "POST", "/api/v1/ask", map[string]string{"question": "Second"})["error"].(map[string]any)
	if got["code"] != "ai_slow" || !strings.Contains(got["message"].(string), "3 minutes") {
		t.Fatalf("%v", got)
	}
	tried := b.must(200, "POST", "/api/v1/ai/try", map[string]any{"provider": "ollama", "baseUrl": s.mustAI(t), "model": "tiny", "wait": 10})
	if tried["ok"] != false || tried["why"] != "slow" {
		t.Fatalf("%v", tried)
	}
}

// A try waits as long as the choice on screen says, saved or not.
func TestTryWaits(t *testing.T) {
	s, b, _, let := ownerWithSlowModel(t)
	s.minute = 10 * time.Millisecond // 30 ms saved, 600 on screen
	time.AfterFunc(100*time.Millisecond, func() { let <- struct{}{} })
	in := map[string]any{"provider": "ollama", "baseUrl": s.mustAI(t), "model": "tiny", "wait": 60}
	if got := b.must(200, "POST", "/api/v1/ai/try", in); got["ok"] != true {
		t.Fatalf("%v", got)
	}
	in["wait"] = 7
	b.must(400, "POST", "/api/v1/ai/try", in)
}

func (s *Server) mustAI(t *testing.T) string {
	c, ok, err := s.loadAI(t.Context())
	if !ok || err != nil {
		t.Fatal(ok, err)
	}
	return c.BaseURL
}

func TestPatient(t *testing.T) {
	s, b, calls, let := ownerWithSlowModel(t)
	s.answersIn = 20 * time.Millisecond
	ask := map[string]string{"question": "Second", "lang": "en"}
	b.prefer = "respond-async"
	for range 3 { // the same request joins the same work
		if got := b.must(202, "POST", "/api/v1/ask", ask); got["waiting"] != true {
			t.Fatalf("%v", got)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("the model was asked %d times", n)
	}
	(&browser{t: t, s: s, prefer: "respond-async"}).must(401, "POST", "/api/v1/ask", ask)

	let <- struct{}{}
	s.answersIn = 10 * time.Second
	if got := b.must(200, "POST", "/api/v1/ask", ask); got["answer"] != "OK" {
		t.Fatalf("%v", got)
	}
	// Taken once: sent again, it is asked again.
	let <- struct{}{}
	b.must(200, "POST", "/api/v1/ask", ask)
	if n := calls.Load(); n != 2 {
		t.Fatalf("the model was asked %d times", n)
	}
	// A failure comes back as it is, and leaves nothing behind.
	b.must(400, "POST", "/api/v1/ask", map[string]string{"question": ""})
	if n := len(s.patient.all); n != 0 {
		t.Fatalf("%d works left", n)
	}
	// Without the preference the answer is waited for.
	s.answersIn, b.prefer = time.Millisecond, ""
	time.AfterFunc(30*time.Millisecond, func() { let <- struct{}{} })
	b.must(200, "POST", "/api/v1/ask", ask)
}

func TestPatientSurvivesAPanicAndIsBounded(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	p, err := s.patientWork([32]byte{1}, func(*patientWork) { panic("no") })
	if err != nil {
		t.Fatal(err)
	}
	<-p.done
	if p.status != 500 || !strings.Contains(p.body.String(), "internal") {
		t.Fatalf("%d %s", p.status, p.body.String())
	}
	end := make(chan struct{})
	defer close(end)
	for i := range patientMost - 1 {
		if _, err := s.patientWork([32]byte{2, byte(i)}, func(*patientWork) { <-end }); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.patientWork([32]byte{3}, func(*patientWork) {}); err != errAILimit {
		t.Fatalf("one too many: %v", err)
	}
}
