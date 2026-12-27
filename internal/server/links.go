package server

import (
	"bytes"
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/contacts"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/ical"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// Calendars and address books elsewhere, which are only read, and the addresses told of changes (OpenSpec: calendars,
// address-book, webhooks).

const (
	readerEvery = 30 * time.Minute
	bookEvery   = 6 * time.Hour
	hookEvery   = 5 * time.Minute
	digestEvery = time.Minute
	linksMost   = 10 // calendars, books and hooks, of each
	hookMost    = 100
	// hookTries is how many times in a row an address may fail before it is asked only once a day.
	hookTries = 10
)

func (s *Server) linkRoutes() {
	mine := signedIn.demoDenied().humansOnly() // what this server reaches, and what it tells, a person decides
	s.handle("GET /api/v1/calendars", signedIn, s.calendars)
	s.handle("POST /api/v1/calendars", mine, s.addCalendar)
	s.handle("DELETE /api/v1/calendars/{id}", mine, s.removeCalendar)
	s.handle("GET /api/v1/books", signedIn, s.books)
	s.handle("POST /api/v1/books", mine, s.addBook)
	s.handle("DELETE /api/v1/books/{id}", mine, s.removeBook)
	s.handle("POST /api/v1/links/read", signedIn.demoDenied(), s.readLinks)
	s.handle("GET /api/v1/hooks", signedIn.humansOnly(), s.hooks)
	s.handle("POST /api/v1/hooks", mine, s.addHook)
	s.handle("DELETE /api/v1/hooks/{id}", mine, s.removeHook)
	s.handle("POST /api/v1/hooks/{id}/test", mine, s.testHook)
}

var (
	errAddress = &failure{http.StatusBadRequest, "address", "Write a whole address, https://…, on a network this server may reach."}
	errMost    = &failure{http.StatusConflict, "enough", "There are ten already. Remove one first."}
)

// linkAddress reads the address of something elsewhere.
func (s *Server) linkAddress(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if rest, ok := strings.CutPrefix(raw, "webcal://"); ok {
		raw = "https://" + rest
	}
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 2048 || u.Host == "" || u.User != nil || outbound.CheckURL(u) != nil || s.Client.Check(u) != nil {
		return "", errAddress
	}
	return u.String(), nil
}

func (s *Server) calendars(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.Store.Calendars(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"calendars": list})
	return nil
}

func (s *Server) addCalendar(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	at, err := s.linkAddress(in.URL)
	if err != nil {
		return err
	}
	if list, err := s.Store.Calendars(r.Context()); err != nil {
		return err
	} else if len(list) >= linksMost {
		return errMost
	}
	data, err := s.fetchCalendar(r.Context(), at)
	if err != nil {
		return &failure{http.StatusBadRequest, "calendar", "This calendar could not be read " + shortError(err) + "."}
	}
	if in.Name = strings.TrimSpace(in.Name); in.Name == "" {
		in.Name = shorten(ical.Name(data), 80)
	}
	if in.Name == "" {
		u, _ := url.Parse(at)
		in.Name = u.Hostname()
	}
	id, err := s.Store.AddCalendar(r.Context(), in.Name, at)
	if err != nil {
		return err
	}
	if err := s.keepCalendar(r.Context(), id, data); err != nil {
		return err
	}
	return s.calendars(w, r, v)
}

func (s *Server) removeCalendar(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.RemoveCalendar(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

var errNoCalendar = errors.New("it is not a calendar")

func (s *Server) fetchCalendar(ctx context.Context, at string) ([]byte, error) {
	a, err := s.Client.Get(ctx, outbound.Request{URL: at, Accept: "text/calendar, */*;q=0.5", Limit: 20 << 20})
	if err != nil {
		return nil, err
	}
	if a.Status != http.StatusOK {
		return nil, fmt.Errorf("it answered %d", a.Status)
	}
	if !bytes.Contains(a.Body, []byte("BEGIN:VCALENDAR")) {
		return nil, errNoCalendar
	}
	return a.Body, nil
}

func (s *Server) keepCalendar(ctx context.Context, id string, data []byte) error {
	c, err := s.Store.Choices(ctx)
	if err != nil {
		return err
	}
	today := s.today(ctx)
	from, to := day.Add(today, -14), day.Add(today, 60)
	events, err := ical.Read(data, from, to, c.Zone())
	problem := ""
	if err != nil {
		problem = "it is not a calendar"
	} else if err := s.Store.SaveEvents(ctx, id, from, to, events, s.Now()); err != nil {
		return err
	}
	return s.Store.CalendarChecked(ctx, id, problem, s.Now())
}

func (s *Server) books(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.Store.Books(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"books": list})
	return nil
}

func (s *Server) addBook(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		URL      string `json:"url"`
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	at, err := s.linkAddress(in.URL)
	if err != nil {
		return err
	}
	if list, err := s.Store.Books(r.Context()); err != nil {
		return err
	} else if len(list) >= linksMost {
		return errMost
	}
	found, name, err := s.findBook(r.Context(), at, in.Login, in.Password)
	if err != nil {
		return &failure{http.StatusBadRequest, "book", "No address book could be read there " + shortError(err) + "."}
	}
	id, err := s.Store.AddBook(r.Context(), store.Book{Name: name, URL: found, Login: in.Login}, in.Password)
	if err != nil {
		return err
	}
	if err := s.readBook(r.Context(), store.Book{ID: id, Name: name, URL: found, Login: in.Login}); err != nil {
		return err
	}
	return s.books(w, r, v)
}

func (s *Server) removeBook(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.RemoveBook(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// davHref is an address inside another element, whose name may be of another namespace.
type davHref struct {
	Href string `xml:"DAV: href"`
}

// davReply is what a CardDAV server answers.
type davReply struct {
	Responses []struct {
		Href  string `xml:"DAV: href"`
		Props []struct {
			Status string `xml:"DAV: status"`
			Prop   struct {
				Principal davHref `xml:"DAV: current-user-principal"`
				Home      davHref `xml:"urn:ietf:params:xml:ns:carddav addressbook-home-set"`
				Name      string  `xml:"DAV: displayname"`
				ETag      string  `xml:"DAV: getetag"`
				Card      string  `xml:"urn:ietf:params:xml:ns:carddav address-data"`
				Kind      struct {
					Book *struct{} `xml:"urn:ietf:params:xml:ns:carddav addressbook"`
				} `xml:"DAV: resourcetype"`
			} `xml:"DAV: prop"`
		} `xml:"DAV: propstat"`
	} `xml:"DAV: response"`
}

// askDAV asks a CardDAV server. The name and the password go to the address the owner gave and to its own domain, which
// some services spread over several hosts, and nowhere else.
func (s *Server) askDAV(ctx context.Context, method, at, given, login, password, depth, body string) (*davReply, *url.URL, error) {
	u, err := url.Parse(at)
	if err != nil {
		return nil, nil, err
	}
	if !sameOwner(given, u) {
		return nil, nil, errors.New("it points to another site")
	}
	h := http.Header{"Content-Type": {"application/xml; charset=utf-8"}, "Depth": {depth}}
	if login != "" || password != "" {
		h.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(login+":"+password)))
	}
	a, err := s.Client.Send(ctx, method, at, h, []byte(`<?xml version="1.0" encoding="utf-8"?>`+body), 64<<20)
	if err != nil {
		return nil, nil, err
	}
	for hops := 0; a.Status >= 300 && a.Status < 400 && a.Location != ""; hops++ {
		to, err := a.URL.Parse(a.Location)
		if err != nil || hops >= 5 || !sameOwner(given, to) {
			return nil, nil, errors.New("it points to another site")
		}
		if a, err = s.Client.Send(ctx, method, to.String(), h, []byte(`<?xml version="1.0" encoding="utf-8"?>`+body), 64<<20); err != nil {
			return nil, nil, err
		}
	}
	if a.Status == http.StatusUnauthorized || a.Status == http.StatusForbidden {
		return nil, nil, errors.New("the name or the password was refused")
	}
	if a.Status != http.StatusMultiStatus {
		return nil, nil, fmt.Errorf("it answered %d", a.Status)
	}
	var out davReply
	if xml.Unmarshal(a.Body, &out) != nil {
		return nil, nil, errors.New("it answered something unreadable")
	}
	return &out, a.URL, nil
}

// sameOwner says whether an address belongs to who has another: the same host, or the same registered domain over https.
func sameOwner(given string, u *url.URL) bool {
	g, err := url.Parse(given)
	if err != nil {
		return false
	}
	if strings.EqualFold(g.Host, u.Host) {
		return g.Scheme == u.Scheme || u.Scheme == "https"
	}
	a, errA := publicsuffix.EffectiveTLDPlusOne(strings.ToLower(g.Hostname()))
	b, errB := publicsuffix.EffectiveTLDPlusOne(strings.ToLower(u.Hostname()))
	return errA == nil && errB == nil && a == b && u.Scheme == "https"
}

const davAsk = `<d:propfind xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:carddav"><d:prop><d:current-user-principal/><c:addressbook-home-set/><d:resourcetype/><d:displayname/></d:prop></d:propfind>`

// findBook finds the address book at an address: that one, or the first in the home of whoever signs in (RFC 6764).
func (s *Server) findBook(ctx context.Context, given, login, password string) (at, name string, err error) {
	next, depth := given, "0"
	if u, err := url.Parse(given); err == nil && (u.Path == "" || u.Path == "/") {
		next = strings.TrimRight(given, "/") + davFound
	}
	tried := map[string]bool{}
	var last error
	for range 5 {
		if tried[next+depth] {
			break
		}
		tried[next+depth] = true
		reply, from, err := s.askDAV(ctx, "PROPFIND", next, given, login, password, depth, davAsk)
		if err != nil {
			last = err
			if strings.HasSuffix(next, davFound) { // not every server has it
				next = given
				continue
			}
			return "", "", err
		}
		var principal, home string
		for _, r := range reply.Responses {
			href, err := from.Parse(strings.TrimSpace(r.Href))
			if err != nil {
				continue
			}
			for _, p := range r.Props {
				if p.Status != "" && !strings.Contains(p.Status, " 200") {
					continue
				}
				if p.Prop.Kind.Book != nil {
					return href.String(), shorten(cmp.Or(strings.TrimSpace(p.Prop.Name), from.Hostname()), 80), nil
				}
				principal, home = cmp.Or(principal, p.Prop.Principal.Href), cmp.Or(home, p.Prop.Home.Href)
			}
		}
		switch {
		case home != "":
			depth = "1"
			principal = home
		case principal == "":
			return "", "", errors.New("it has no address book")
		}
		to, err := from.Parse(strings.TrimSpace(principal))
		if err != nil {
			return "", "", err
		}
		next = to.String()
	}
	if last == nil {
		last = errors.New("it has no address book")
	}
	return "", "", last
}

// readBook reads what changed in an address book, and only adds: whom People did not know, and what it did not know of them.
func (s *Server) readBook(ctx context.Context, b store.Book) error {
	password, err := s.Store.LinkSecret("book/" + b.ID)
	if err != nil {
		return err
	}
	failed := func(err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return s.Store.BookChecked(ctx, b.ID, nil, shortError(err), s.Now())
	}
	reply, from, err := s.askDAV(ctx, "PROPFIND", b.URL, b.URL, b.Login, password, "1", `<d:propfind xmlns:d="DAV:"><d:prop><d:getetag/><d:resourcetype/></d:prop></d:propfind>`)
	if err != nil {
		return failed(err)
	}
	now := map[string]string{}
	var changed []string
	for _, r := range reply.Responses {
		for _, p := range r.Props {
			if p.Prop.ETag != "" && p.Prop.Kind.Book == nil && !strings.HasSuffix(r.Href, "/") {
				now[r.Href] = p.Prop.ETag
				if b.Cards[r.Href] != p.Prop.ETag {
					changed = append(changed, r.Href)
				}
			}
		}
	}
	ctx = store.As(ctx, store.Actor{Name: b.Name}) // whom it already knows can be private: they are not doubled
	var cards []store.Import
	for len(changed) > 0 {
		n := min(len(changed), 50)
		var ask strings.Builder
		ask.WriteString(`<c:addressbook-multiget xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:carddav"><d:prop><d:getetag/><c:address-data/></d:prop>`)
		for _, h := range changed[:n] {
			ask.WriteString("<d:href>" + esc(h) + "</d:href>")
		}
		ask.WriteString(`</c:addressbook-multiget>`)
		changed = changed[n:]
		got, _, err := s.askDAV(ctx, "REPORT", from.String(), b.URL, b.Login, password, "1", ask.String())
		if err != nil {
			return failed(err)
		}
		for _, r := range got.Responses {
			for _, p := range r.Props {
				if p.Prop.Card == "" {
					continue
				}
				read, err := contacts.ReadCards([]byte(p.Prop.Card))
				if err != nil {
					s.Log.Info("a card of an address book could not be read", "book", b.ID)
					continue
				}
				cards = append(cards, read...)
			}
		}
	}
	if len(cards) > 0 {
		if _, err := s.Store.ImportPeople(ctx, cards, "people.imported", false, s.Now()); err != nil {
			return err
		}
		s.wakeLinks()
	}
	return s.Store.BookChecked(ctx, b.ID, now, "", s.Now())
}

// readLinks reads every calendar and address book now.
func (s *Server) readLinks(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	if err := s.readAllLinks(r.Context(), true); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) readAllLinks(ctx context.Context, now bool) error {
	s.linkMu.Lock()
	defer s.linkMu.Unlock()
	calendars, err := s.Store.Calendars(ctx)
	if err != nil {
		return err
	}
	for _, c := range calendars {
		if !now && s.Now().Sub(c.Checked) < readerEvery {
			continue
		}
		at, err := s.Store.LinkSecret("calendar/" + c.ID)
		if err != nil {
			return err
		}
		data, err := s.fetchCalendar(ctx, at)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if err := s.Store.CalendarChecked(ctx, c.ID, shortError(err), s.Now()); err != nil {
				return err
			}
			continue
		}
		if err := s.keepCalendar(ctx, c.ID, data); err != nil {
			return err
		}
	}
	books, err := s.Store.Books(ctx)
	if err != nil {
		return err
	}
	for _, b := range books {
		if !now && s.Now().Sub(b.Checked) < bookEvery {
			continue
		}
		if err := s.readBook(ctx, b); err != nil {
			return err
		}
	}
	return nil
}

// every runs a job now and then until ctx ends, and at once when woken.
func (s *Server) every(ctx context.Context, job string, wait time.Duration, wake <-chan struct{}, work func(context.Context) error) {
	if s.Demo {
		return
	}
	tick := time.NewTicker(wait)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, job, work); err != nil && ctx.Err() == nil {
			s.Log.Error("in the background", "job", job, "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-wake:
		}
	}
}

// reader reads calendars and address books.
func (s *Server) reader(ctx context.Context) {
	s.every(ctx, jobReader, readerEvery, nil, func(ctx context.Context) error { return s.readAllLinks(ctx, false) })
}

func (s *Server) hooks(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.Store.Hooks(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"hooks": list})
	return nil
}

func (s *Server) addHook(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		URL string `json:"url"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	at, err := s.linkAddress(in.URL)
	if err != nil {
		return err
	}
	if list, err := s.Store.Hooks(r.Context()); err != nil {
		return err
	} else if len(list) >= linksMost {
		return errMost
	}
	id, key, err := s.Store.AddHook(r.Context(), at, s.Now())
	if err != nil {
		return err
	}
	// The key signs what is told; like a token it is shown once.
	s.answer(w, http.StatusCreated, map[string]any{"id": id, "key": key})
	return nil
}

func (s *Server) removeHook(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.RemoveHook(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) testHook(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	list, err := s.Store.Hooks(r.Context())
	if err != nil {
		return err
	}
	for _, h := range list {
		if h.ID != r.PathValue("id") {
			continue
		}
		problem, err := s.tellHook(r.Context(), h, nil)
		if err != nil {
			return err
		}
		s.answer(w, http.StatusOK, map[string]any{"ok": problem == "", "problem": problem})
		return nil
	}
	return errNotFound
}

// tellHook sends one address the changes, signed as OpenTodo's webhooks are; nil is a test. It says what went wrong there.
func (s *Server) tellHook(ctx context.Context, h store.Hook, lines []store.Line) (string, error) {
	key, err := s.Store.LinkSecret("hook/" + h.ID)
	if err != nil {
		return "", err
	}
	event := "changes"
	if lines == nil {
		event = "test"
	}
	// A line names what changed and the ids of whom, never what is written of them: whoever has the address asks the API.
	body, err := json.Marshal(map[string]any{"event": event, "at": s.Now().UTC(), "changes": nonNil(lines)})
	if err != nil {
		return "", err
	}
	stamp := strconv.FormatInt(s.Now().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(stamp + "."))
	mac.Write(body)
	sending, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	a, err := s.Client.Send(sending, http.MethodPost, h.URL, http.Header{"Content-Type": {"application/json"}, "X-People-Event": {event},
		"X-People-Timestamp": {stamp}, "X-People-Signature": {"sha256=" + hex.EncodeToString(mac.Sum(nil))}}, body, 64<<10)
	switch {
	case ctx.Err() != nil:
		return "", ctx.Err()
	case err != nil:
		return shortError(err), nil
	case a.Status < 200 || a.Status > 299:
		return fmt.Sprintf("it answered %d", a.Status), nil
	}
	return "", nil
}

// teller tells the webhooks of every change.
func (s *Server) teller(ctx context.Context) {
	s.every(ctx, jobHooks, hookEvery, s.hookWake, func(ctx context.Context) error {
		list, err := s.Store.Hooks(ctx)
		if err != nil {
			return err
		}
		for _, h := range list {
			if h.Failures >= hookTries && s.Now().Sub(h.Told) < 24*time.Hour {
				continue
			}
			lines, err := s.Store.ChangesSince(ctx, h.Last, hookMost)
			if err != nil {
				return err
			}
			if len(lines) == 0 {
				continue
			}
			last := lines[len(lines)-1].ID
			for i := range lines {
				lines[i].Label = "" // a name
			}
			problem, err := s.tellHook(ctx, h, lines)
			if err != nil {
				return err
			}
			if err := s.Store.HookTold(ctx, h.ID, last, problem, s.Now()); err != nil {
				return err
			}
		}
		return nil
	})
}

const digestSetting = "digest_day"

// digester sends the one notification of a day, at the owner's hour, when the day has something to say.
func (s *Server) digester(ctx context.Context) {
	s.every(ctx, jobDigest, digestEvery, nil, s.digest)
}

func (s *Server) digest(ctx context.Context) error {
	c, err := s.Store.Choices(ctx)
	if err != nil || c.Digest == "" {
		return err
	}
	now := s.Now().In(c.Zone())
	today := day.Of(now)
	if at := now.Format("15:04"); at < c.Digest {
		return nil
	}
	if last, err := s.Store.Setting(ctx, digestSetting); err == nil && string(last) >= today {
		return nil
	} else if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	devices, err := s.Store.Devices(ctx)
	if err != nil || len(devices) == 0 {
		return err
	}
	// Noted first: a day is told once or, if this fails, not at all.
	if err := s.Store.SetSetting(ctx, digestSetting, []byte(today)); err != nil {
		return err
	}
	if at := now.Format("15:04"); at > "22:00" && c.Digest < "21:00" {
		return nil // the server was off all day: tomorrow, then
	}
	t, err := s.Store.Today(ctx, today)
	if err != nil {
		return err
	}
	title, body := digestOf(c.Language, t)
	if title == "" {
		return nil
	}
	for i := range devices {
		if _, err := s.push(ctx, &devices[i], pushed{Title: title, Body: body}, "today", s.Now()); err != nil {
			return err
		}
	}
	return nil
}
