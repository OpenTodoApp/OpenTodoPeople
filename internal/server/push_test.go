package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/push/pushtest"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// pushService is a push service that keeps what it is sent, and answers status.
type pushService struct {
	*httptest.Server
	mu      sync.Mutex
	status  int
	bodies  [][]byte
	headers []http.Header
}

func newPushService(t *testing.T) *pushService {
	p := &pushService{status: http.StatusCreated}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		p.mu.Lock()
		defer p.mu.Unlock()
		p.bodies, p.headers = append(p.bodies, body), append(p.headers, r.Header.Clone())
		w.WriteHeader(p.status)
	}))
	t.Cleanup(p.Close)
	return p
}

func (p *pushService) answer(status int) { p.mu.Lock(); p.status = status; p.mu.Unlock() }

// taken opens what was sent since the last call.
func (p *pushService) taken(t *testing.T, there *pushtest.Browser) (all []pushed, headers []http.Header) {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, body := range p.bodies {
		plain, err := there.Open(body)
		if err != nil {
			t.Fatal(err)
		}
		var m pushed
		if err := json.Unmarshal(plain, &m); err != nil {
			t.Fatal(err)
		}
		all = append(all, m)
	}
	headers = p.headers
	p.bodies, p.headers = nil, nil
	return all, headers
}

// allow allows the browser b, then points it at the push service of the test, which has no https.
func allow(t *testing.T, s *Server, b *browser, p *pushService) *pushtest.Browser {
	t.Helper()
	there := pushtest.New()
	p256dh, auth := there.Keys()
	d := b.must(200, "PUT", "/api/v1/push/device", map[string]string{"endpoint": "https://push.example.net/send/1", "p256dh": p256dh, "auth": auth})["device"].(map[string]any)
	if d["here"] != true || d["endpoint"] != nil || d["auth"] != nil {
		t.Fatalf("device %v", d)
	}
	list, err := s.Store.Devices(t.Context())
	if err != nil || len(list) == 0 {
		t.Fatal(list, err)
	}
	last := list[len(list)-1]
	last.Endpoint = p.URL + "/send/1"
	if err := s.Store.AllowDevice(t.Context(), &last, s.Now()); err != nil {
		t.Fatal(err)
	}
	return there
}

// The day has one notification, at the owner's hour, and none when it has nothing to say (OpenSpec: notifications).
func TestTheDaysNotification(t *testing.T) {
	s, b := owned(t)
	service := newPushService(t)
	(&browser{t: t, s: s}).must(401, "GET", "/api/v1/push", nil)
	b.must(404, "POST", "/api/v1/push/test", nil)
	there := allow(t, s, b, service)
	clock := time.Date(2026, 12, 17, 7, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return clock }
	b.must(200, "PATCH", "/api/v1/choices", map[string]any{"digest": "08:30", "timezone": "Europe/Rome"})
	pass := func() ([]pushed, []http.Header) {
		t.Helper()
		if err := s.digest(t.Context()); err != nil {
			t.Fatal(err)
		}
		return service.taken(t, there)
	}
	id := b.add("/api/v1/people", map[string]any{"name": "Marta", "birthday": "1986-12-17"})
	if got, _ := pass(); len(got) != 0 {
		t.Fatalf("before the hour: %v", got)
	}
	clock = clock.Add(time.Hour) // 09:00 in Rome
	got, headers := pass()
	if len(got) != 1 || !strings.Contains(got[0].Title+got[0].Body, "Marta") {
		t.Fatalf("told %+v", got)
	}
	key := b.must(200, "GET", "/api/v1/push", nil)["key"].(string)
	if claims, err := pushtest.Claims(headers[0].Get("Authorization"), key); err != nil || claims["aud"] != service.URL {
		t.Fatalf("claims %v, %v", claims, err)
	}
	if got, _ := pass(); len(got) != 0 {
		t.Fatalf("told twice: %v", got)
	}
	b.must(200, "DELETE", "/api/v1/people/"+id, nil)
	clock = clock.Add(24 * time.Hour)
	if got, _ := pass(); len(got) != 0 {
		t.Fatalf("a day with nothing to say: %v", got)
	}

	// The service refuses one: the device says so, and stays. It says the browser is gone: the device goes.
	service.answer(http.StatusTooManyRequests)
	b.must(502, "POST", "/api/v1/push/test", nil)
	service.taken(t, there)
	if d := b.must(200, "GET", "/api/v1/push", nil)["devices"].([]any)[0].(map[string]any); d["problem"] != "429" || d["here"] != true {
		t.Fatalf("device %v", d)
	}
	service.answer(http.StatusCreated)
	b.must(204, "POST", "/api/v1/push/test", nil)
	if got, _ := service.taken(t, there); len(got) != 1 || got[0] != (pushed{}) {
		t.Fatalf("test %v", got)
	}
	service.answer(http.StatusGone)
	if w, _ := b.call("POST", "/api/v1/push/test", nil); w.Code < 400 {
		t.Fatalf("gone: %d", w.Code)
	}
	if d := b.must(200, "GET", "/api/v1/push", nil)["devices"].([]any); len(d) != 0 {
		t.Fatalf("gone: %v", d)
	}
}

func TestDevicesAreAllowedByThePerson(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	service := newPushService(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	p256dh, auth := pushtest.New().Keys()
	s.Client = outbound.New("test", false)
	for _, bad := range []map[string]string{
		{"endpoint": "http://push.example.net/1", "p256dh": p256dh, "auth": auth},
		{"endpoint": "https://127.0.0.1/1", "p256dh": p256dh, "auth": auth},
		{"endpoint": "https://push.example.net/1", "p256dh": auth, "auth": auth},
		{"endpoint": "https://push.example.net/1", "p256dh": p256dh},
	} {
		b.must(400, "PUT", "/api/v1/push/device", bad)
	}
	allow(t, s, b, service)

	// A second sign-in is a second device; the first sees it and can remove it.
	phone := &browser{t: t, s: s}
	phone.must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "a long password"})
	allow(t, s, phone, &pushService{Server: &httptest.Server{URL: "https://push.example.net/2"}})
	devices := func() []any {
		t.Helper()
		return b.must(200, "GET", "/api/v1/push", nil)["devices"].([]any)
	}
	list := devices()
	if len(list) != 2 || list[0].(map[string]any)["here"] != true || list[1].(map[string]any)["here"] != nil {
		t.Fatalf("devices %v", list)
	}

	// A token sees them, and allows or removes none.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	agent.must(403, "PUT", "/api/v1/push/device", map[string]string{"endpoint": "https://push.example.net/3", "p256dh": p256dh, "auth": auth})
	agent.must(403, "DELETE", "/api/v1/push/devices/"+list[1].(map[string]any)["id"].(string), nil)
	agent.must(403, "POST", "/api/v1/push/test", nil)
	agent.must(200, "GET", "/api/v1/push", nil)
	b.must(204, "DELETE", "/api/v1/push/devices/"+list[1].(map[string]any)["id"].(string), nil)
	b.must(404, "DELETE", "/api/v1/push/devices/"+list[1].(map[string]any)["id"].(string), nil)
	// Signing out ends the device's notifications.
	allow(t, s, phone, &pushService{Server: &httptest.Server{URL: "https://push.example.net/2"}})
	if len(devices()) != 2 {
		t.Fatal("allowed again")
	}
	phone.must(204, "POST", "/api/v1/signout", nil)
	if list := devices(); len(list) != 1 || list[0].(map[string]any)["here"] != true {
		t.Fatalf("signed out: %v", list)
	}
}

func TestTheDemoNotifiesNoOne(t *testing.T) {
	s := newServer(t, "http://localhost:8080", true)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	p256dh, auth := pushtest.New().Keys()
	b.must(403, "GET", "/api/v1/push", nil)
	b.must(403, "PUT", "/api/v1/push/device", map[string]string{"endpoint": "https://push.example.net/1", "p256dh": p256dh, "auth": auth})
}

// Before an appointment with someone, what is open with them, once, and only when the owner asked (OpenSpec: notifications).
func TestBeforeAnAppointment(t *testing.T) {
	s, b := owned(t)
	service := newPushService(t)
	there := allow(t, s, b, service)
	clock := time.Date(2026, 12, 17, 16, 40, 0, 0, time.UTC)
	s.Now = func() time.Time { return clock }
	id := b.add("/api/v1/people", map[string]any{"name": "Marta"})
	b.add("/api/v1/people/"+id+"/notes", map[string]any{"kind": "next", "text": "The kiln"})
	if err := s.Store.SaveEvents(t.Context(), "c", "2026-12-17", "2026-12-18", []store.Event{{UID: "1", Day: "2026-12-17", Time: "18:00", Title: "Coffee with Marta"}}, clock); err != nil {
		t.Fatal(err)
	}
	pass := func() []pushed {
		t.Helper()
		if err := s.meeting(t.Context()); err != nil {
			t.Fatal(err)
		}
		got, _ := service.taken(t, there)
		return got
	}
	b.must(200, "PATCH", "/api/v1/choices", map[string]any{"digest": "", "timezone": "Europe/Rome"})
	if got := pass(); len(got) != 0 {
		t.Fatalf("nobody asked: %v", got)
	}
	b.must(400, "PATCH", "/api/v1/choices", map[string]any{"ahead": 999})
	b.must(200, "PATCH", "/api/v1/choices", map[string]any{"ahead": 15})
	if got := pass(); len(got) != 0 {
		t.Fatalf("too early: %v", got)
	}
	clock = clock.Add(6 * time.Minute) // 17:46 in Rome
	if got := pass(); len(got) != 1 || got[0].Title != "18:00 Coffee with Marta" || got[0].Body != "Talk about: The kiln" || got[0].Path != "/people/"+id+"/talk" {
		t.Fatalf("told %+v", got)
	}
	clock = clock.Add(time.Minute)
	if got := pass(); len(got) != 0 {
		t.Fatalf("told twice: %v", got)
	}
}
