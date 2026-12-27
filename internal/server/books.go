package server

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"golang.org/x/net/publicsuffix"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/contacts"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/names"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// Address books elsewhere, which are only read (OpenSpec: address-book).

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
		// Choose reads nobody until the owner chose whom.
		Choose bool `json:"choose"`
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
	id, err := s.Store.AddBook(r.Context(), store.Book{Name: name, URL: found, Login: in.Login, Choose: in.Choose}, in.Password)
	if err != nil {
		return err
	}
	if err := s.readBook(r.Context(), store.Book{ID: id, Name: name, URL: found, Login: in.Login, Choose: in.Choose}); err != nil {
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
	there, from, err := s.cardsThere(ctx, b, password)
	if err != nil {
		return failed(err)
	}
	now := map[string]string{}
	var changed []string
	for href, tag := range there {
		if b.Choose && !slices.Contains(b.Chosen, href) {
			continue
		}
		now[href] = tag
		if b.Cards[href] != tag {
			changed = append(changed, href)
		}
	}
	slices.Sort(changed)
	var cards []store.Import
	if err := s.fetchCards(ctx, b, password, from, changed, func(_ string, read []store.Import) { cards = append(cards, read...) }); err != nil {
		return failed(err)
	}
	ctx = store.As(ctx, store.Actor{Name: b.Name}) // whom it already knows can be private: they are not doubled
	if len(cards) > 0 {
		if _, err := s.Store.ImportPeople(ctx, cards, "people.imported", false, s.Now()); err != nil {
			return err
		}
		s.wakeLinks()
	}
	return s.Store.BookChecked(ctx, b.ID, now, "", s.Now())
}

// cardsThere lists the addresses of the cards of a book, with the version of each.
func (s *Server) cardsThere(ctx context.Context, b store.Book, password string) (map[string]string, string, error) {
	reply, from, err := s.askDAV(ctx, "PROPFIND", b.URL, b.URL, b.Login, password, "1", `<d:propfind xmlns:d="DAV:"><d:prop><d:getetag/><d:resourcetype/></d:prop></d:propfind>`)
	if err != nil {
		return nil, "", err
	}
	there := map[string]string{}
	for _, r := range reply.Responses {
		for _, p := range r.Props {
			if p.Prop.ETag != "" && p.Prop.Kind.Book == nil && !strings.HasSuffix(r.Href, "/") {
				there[r.Href] = p.Prop.ETag
			}
		}
	}
	return there, from.String(), nil
}

// fetchCards reads cards by their addresses, fifty at a time.
func (s *Server) fetchCards(ctx context.Context, b store.Book, password, from string, hrefs []string, each func(href string, cards []store.Import)) error {
	for some := range slices.Chunk(hrefs, 50) {
		var ask strings.Builder
		ask.WriteString(`<c:addressbook-multiget xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:carddav"><d:prop><d:getetag/><c:address-data/></d:prop>`)
		for _, h := range some {
			ask.WriteString("<d:href>" + esc(h) + "</d:href>")
		}
		ask.WriteString(`</c:addressbook-multiget>`)
		got, _, err := s.askDAV(ctx, "REPORT", from, b.URL, b.Login, password, "1", ask.String())
		if err != nil {
			return err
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
				each(r.Href, read)
			}
		}
	}
	return nil
}

// bookCard is someone in an address book elsewhere, to choose.
type bookCard struct {
	ID string `json:"id"` // its address there
	// Name, and Detail: a word to tell two people of the same name apart.
	Name   string `json:"name"`
	Detail string `json:"detail,omitempty"`
	Chosen bool   `json:"chosen"`
	// Here says that People already has someone of this name.
	Here bool `json:"here"`
}

func (s *Server) book(r *http.Request) (store.Book, string, error) {
	list, err := s.Store.Books(r.Context())
	if err != nil {
		return store.Book{}, "", err
	}
	i := slices.IndexFunc(list, func(b store.Book) bool { return b.ID == r.PathValue("id") })
	if i < 0 {
		return store.Book{}, "", errNotFound
	}
	password, err := s.Store.LinkSecret("book/" + list[i].ID)
	return list[i], password, err
}

// bookCards lists who is in an address book, read there now and kept nowhere, for the owner to choose.
func (s *Server) bookCards(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	b, password, err := s.book(r)
	if err != nil {
		return err
	}
	problem := func(err error) error {
		return &failure{http.StatusBadGateway, "book", "The address book could not be read " + shortError(err) + "."}
	}
	there, from, err := s.cardsThere(r.Context(), b, password)
	if err != nil {
		return problem(err)
	}
	people, err := s.Store.People(r.Context())
	if err != nil {
		return err
	}
	here := map[string]bool{}
	for _, p := range people {
		here[names.Fold(p.Name)] = true
	}
	cards := []bookCard{}
	err = s.fetchCards(r.Context(), b, password, from, slices.Sorted(maps.Keys(there)), func(href string, read []store.Import) {
		if len(read) == 0 || read[0].Name == nil {
			return
		}
		c := bookCard{ID: href, Name: *read[0].Name, Detail: detailOf(read[0]), Here: here[names.Fold(*read[0].Name)]}
		c.Chosen = !b.Choose || slices.Contains(b.Chosen, href)
		cards = append(cards, c)
	})
	if err != nil {
		return problem(err)
	}
	slices.SortFunc(cards, func(a, b bookCard) int { return cmp.Compare(names.Fold(a.Name), names.Fold(b.Name)) })
	s.answer(w, http.StatusOK, map[string]any{"cards": cards, "choose": b.Choose})
	return nil
}

// detailOf is where someone works, or a way to reach them.
func detailOf(p store.Import) string {
	if p.Work != nil && *p.Work != "" {
		return *p.Work
	}
	if p.Ways != nil {
		for _, w := range *p.Ways {
			if w.Kind == "email" || w.Kind == "phone" {
				return w.Value
			}
		}
	}
	return ""
}

// chooseCards says who comes from an address book, and reads them. Whoever is here already stays.
func (s *Server) chooseCards(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		// All reads everyone, also those added there later; otherwise only Cards, by the id of each.
		All   bool     `json:"all"`
		Cards []string `json:"cards"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if len(in.Cards) > 20000 {
		return errMost
	}
	b, _, err := s.book(r)
	if err != nil {
		return err
	}
	if in.All {
		in.Cards = nil
	}
	if err := s.Store.ChooseCards(r.Context(), b.ID, in.All, in.Cards); err != nil {
		return err
	}
	b.Choose, b.Chosen = !in.All, in.Cards
	s.linkMu.Lock()
	defer s.linkMu.Unlock()
	if err := s.readBook(r.Context(), b); err != nil {
		return err
	}
	return s.books(w, r, v)
}
