package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/server"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
	"github.com/OpenTodoApp/OpenTodoPeople/skills"
)

// signedIn is a real server, with an owner and a token that otpe uses.
func signedIn(t *testing.T) (token string) {
	t.Helper()
	st, err := store.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	srv := httptest.NewUnstartedServer(nil)
	u := &url.URL{Scheme: "http", Host: srv.Listener.Addr().String()}
	srv.Config.Handler = server.New(server.Config{PublicURL: u, Version: "test", SetupCode: "ABCD-EFGH-JKMN", Store: st, Client: outbound.New("test", true),
		ModelHTTP: outbound.ForModel("test"), App: fstest.MapFS{"index.html": {Data: []byte("x")}}, Log: slog.New(slog.DiscardHandler), Now: time.Now})
	srv.Start()
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	post := func(path, body string) map[string]any {
		r, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, u.String()+path, strings.NewReader(body))
		r.Header.Set("Origin", u.String())
		a, err := (&http.Client{Jar: jar}).Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = a.Body.Close() }()
		out := map[string]any{}
		_ = json.NewDecoder(a.Body).Decode(&out)
		if a.StatusCode > 299 {
			t.Fatalf("%s: %d %v", path, a.StatusCode, out)
		}
		return out
	}
	post("/api/v1/setup", `{"code":"ABCD-EFGH-JKMN","email":"a@example.com","name":"Ada","password":"a long password"}`)
	token = post("/api/v1/tokens", `{"name":"cli"}`)["secret"].(string)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LANG", "en")
	if err := run(t.Context(), []string{"login", u.String(), token}, io.Discard); err != nil {
		t.Fatal(err)
	}
	return token
}

// says runs otpe and gives what it prints.
func says(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := run(t.Context(), args, &out); err != nil {
		t.Fatalf("otpe %s: %v\n%s", strings.Join(args, " "), err, out.String())
	}
	return out.String()
}

func fails(t *testing.T, args ...string) string {
	t.Helper()
	err := run(t.Context(), args, io.Discard)
	if err == nil {
		t.Fatalf("otpe %s went well", strings.Join(args, " "))
	}
	return err.Error()
}

func has(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in:\n%s", w, got)
		}
	}
}

func TestADayWithOtpe(t *testing.T) {
	signedIn(t)
	has(t, says(t, "whoami"), "Ada", "a@example.com")
	says(t, "circles", "-add", "Friends", "-every", "30", "-colour", "teal")
	says(t, "fields", "-add", "Eats", "-kind", "choice", "-options", "Everything,Vegan")
	has(t, says(t, "new", "Marta", "Ferri", "-place", "Lisbon", "-circles", "friends", "-birthday", "1986-04-12", "-email", "marta@example.org", "-interests", "jazz, sailing", "-field", "eats=Vegan"), "Added Marta Ferri", "otpe undo")
	says(t, "new", "Tom Okafor")
	says(t, "set", "marta", "-phone", "+39 02 5550 0142", "-work", "Studio Ferri")
	has(t, says(t, "person", "marta"), "marta@example.org", "+39 02 5550 0142", "Friends", "1986-04-12", "Vegan", "jazz, sailing")
	has(t, says(t, "people", "place:lisbon"), "Marta Ferri", "Friends")

	has(t, says(t, "add", "Coffee with Marta yesterday, she is moving to Porto; remind me to send her the book on Friday"), "Marta Ferri", "Saved")
	has(t, says(t, "moments", "marta"), "met", "Porto")
	has(t, says(t, "notes", "marta", "-kind", "promise"), "Send her the book")
	has(t, fails(t, "add", "had a nice walk by the river"), "-with")
	says(t, "add", "had a nice walk by the river", "-with", "tom")
	has(t, says(t, "moment", "marta", "-kind", "home", "-day", "2019", "-text", "To Lisbon"), "Written down")
	has(t, says(t, "moments", "-life"), "2019", "To Lisbon")
	has(t, says(t, "memories", "-day", "2026-01-02"), "None.")
	has(t, says(t, "moment", "tom", "marta", "-kind", "call", "-text", "The three of us"), "Tom Okafor, Marta Ferri")
	has(t, says(t, "note", "marta", "Allergic to hazelnuts", "-topic", "Food"), "Marta")
	has(t, says(t, "search", "hazelnuts"), "Allergic")
	has(t, says(t, "date", "tom", "--06-21"), "Tom")
	has(t, says(t, "dates", "-within", "366"), "Tom Okafor", "Marta Ferri")
	says(t, "today")
	says(t, "today", "-more")
	says(t, "rest", "tom", "-days", "10")
	says(t, "appointments")
	ics := filepath.Join(t.TempDir(), "walk.ics")
	says(t, "plan", "marta", "tom", "-day", "2027-01-03", "-time", "18:30", "-o", ics)
	if raw, err := os.ReadFile(ics); err != nil || !strings.Contains(string(raw), "SUMMARY:Marta Ferri\\, Tom Okafor") {
		t.Errorf("the plan: %s %v", raw, err)
	}
	has(t, fails(t, "plan", "marta", "-day", "2027-01-03", "-calendar", "Home"), "no calendar can be written in")
	says(t, "tie", "marta", "friend", "tom")
	has(t, says(t, "person", "tom"), "friend", "Marta Ferri")
	has(t, says(t, "ties"), "Marta Ferri", "friend", "Tom Okafor")
	says(t, "note", "marta", "A mug from the first firing", "-kind", "promise", "-of", "them")
	says(t, "note", "marta", "How is the kiln?", "-kind", "next")
	has(t, says(t, "matters", "marta"), "you wait for", "A mug", "talk about", "the kiln", "on you", "Send her the book")
	has(t, says(t, "matters"), "Marta Ferri")
	has(t, says(t, "tasks"), "Settings › OpenTodo")
	has(t, fails(t, "tasks", "-for", "marta", "nosuch"), "no such")

	has(t, says(t, "rm", "tom"), "Removed Tom Okafor")
	has(t, fails(t, "person", "tom"), "nobody")
	has(t, says(t, "undo"), "Taken back")
	says(t, "person", "tom")
	has(t, says(t, "history"), "Marta Ferri", "by cli")

	says(t, "new", "Tom Baker")
	has(t, fails(t, "person", "tom"), "several people", "Tom Okafor")
	says(t, "many", "Tom Okafor", "Tom Baker", "-into", "friends")
	says(t, "new", "tom baker")
	has(t, says(t, "tidy"), "the same name")
	for _, plain := range []string{"links", "opentodo", "choices", "theme", "health", "ai", "circles", "fields"} {
		if says(t, plain) == "" {
			t.Errorf("otpe %s says nothing", plain)
		}
	}
	has(t, says(t, "choices", "-set", "hellos=5"), "hellos", "5")
	has(t, says(t, "theme", "dark"), "Mode: dark")
	has(t, says(t, "people", "-json"), `"people":[`)
}

func TestFiles(t *testing.T) {
	signedIn(t)
	dir := t.TempDir()
	card := filepath.Join(dir, "a.vcf")
	if err := os.WriteFile(card, []byte("BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Zoe Quinn\r\nEND:VCARD\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	has(t, says(t, "import", card, "-preview"), "It would add 1")
	has(t, says(t, "import", card), "Added 1", "otpe undo")
	out := filepath.Join(dir, "all.csv")
	says(t, "export", "-o", out)
	raw, _ := os.ReadFile(out)
	has(t, string(raw), "Zoe Quinn")
	has(t, fails(t, "export", "-o", out), "there already")
}

func TestSigningInAndOut(t *testing.T) {
	token := signedIn(t)
	has(t, says(t, "mcp"), "/mcp", "Bearer "+token)
	p, _ := configPath()
	if i, err := os.Stat(p); err != nil || i.Mode().Perm() != 0o600 {
		t.Errorf("the token's file: %v %v", i, err)
	}
	says(t, "logout")
	has(t, fails(t, "today"), "not signed in")
	has(t, fails(t, "nonsense"), "no command")
	if says(t, "skill") != skills.CLI || says(t, "skill", "-mcp") != skills.MCP {
		t.Error("the skills")
	}
}

// The help and the skill name every command there is, and no other.
func TestHelpNamesEveryCommand(t *testing.T) {
	alone := map[string]bool{"login": true, "logout": true, "version": true, "skill": true, "help": true}
	for name := range commands() {
		if !regexp.MustCompile(`otpe ` + name + `\b`).MatchString(usage) {
			t.Errorf("the help says nothing of otpe %s", name)
		}
		if !regexp.MustCompile("otpe " + name + `\b`).MatchString(skills.CLI) {
			t.Errorf("the skill says nothing of otpe %s", name)
		}
	}
	for _, m := range regexp.MustCompile("`otpe ([a-z]+)").FindAllStringSubmatch(skills.CLI, -1) {
		if commands()[m[1]] == nil && !alone[m[1]] {
			t.Errorf("the skill names otpe %s, which is not there", m[1])
		}
	}
}
