package server

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"golang.org/x/net/publicsuffix"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/outbound"
)

// Asking the servers of others for address books (CardDAV) and calendars (CalDAV).

// davHref is an address inside another element, whose name may be of another namespace.
type davHref struct {
	Href string `xml:"DAV: href"`
}

// davReply is what a CardDAV or CalDAV server answers.
type davReply struct {
	Responses []struct {
		Href  string `xml:"DAV: href"`
		Props []struct {
			Status string  `xml:"DAV: status"`
			Prop   davProp `xml:"DAV: prop"`
		} `xml:"DAV: propstat"`
	} `xml:"DAV: response"`
}

// askDAV asks a CardDAV or CalDAV server. The name and the password go to the address the owner gave and to its own domain, which
// some services spread over several hosts, and nowhere else.
func (s *Server) askDAV(ctx context.Context, method, at, given, login, password, depth, body string) (*davReply, *url.URL, error) {
	u, err := url.Parse(at)
	if err != nil {
		return nil, nil, err
	}
	if !sameOwner(given, u) {
		return nil, nil, errors.New("it points to another site")
	}
	h := davLogin(login, password)
	h["Content-Type"], h["Depth"] = []string{"application/xml; charset=utf-8"}, []string{depth}
	a, err := s.sendDAV(ctx, method, at, given, h, []byte(`<?xml version="1.0" encoding="utf-8"?>`+body))
	if err != nil {
		return nil, nil, err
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

type davProp struct {
	Principal davHref `xml:"DAV: current-user-principal"`
	Home      davHref `xml:"urn:ietf:params:xml:ns:carddav addressbook-home-set"`
	Name      string  `xml:"DAV: displayname"`
	ETag      string  `xml:"DAV: getetag"`
	Card      string  `xml:"urn:ietf:params:xml:ns:carddav address-data"`
	Calendars davHref `xml:"urn:ietf:params:xml:ns:caldav calendar-home-set"`
	Calendar  string  `xml:"urn:ietf:params:xml:ns:caldav calendar-data"`
	Kind      struct {
		Book     *struct{} `xml:"urn:ietf:params:xml:ns:carddav addressbook"`
		Calendar *struct{} `xml:"urn:ietf:params:xml:ns:caldav calendar"`
	} `xml:"DAV: resourcetype"`
	Holds []struct {
		Name string `xml:"name,attr"`
	} `xml:"urn:ietf:params:xml:ns:caldav supported-calendar-component-set>comp"`
}

// appointments says whether a calendar holds them, and not only tasks.
func (p davProp) appointments() bool {
	return len(p.Holds) == 0 || slices.ContainsFunc(p.Holds, func(c struct {
		Name string `xml:"name,attr"`
	}) bool {
		return c.Name == "VEVENT"
	})
}

func davLogin(login, password string) http.Header {
	h := http.Header{}
	if login != "" || password != "" {
		h.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(login+":"+password)))
	}
	return h
}

// sendDAV sends a request, and follows it within the site of the address given.
func (s *Server) sendDAV(ctx context.Context, method, at, given string, h http.Header, body []byte) (*outbound.Answer, error) {
	a, err := s.Client.Send(ctx, method, at, h, body, 64<<20)
	if err != nil {
		return nil, err
	}
	for hops := 0; a.Status >= 300 && a.Status < 400 && a.Location != ""; hops++ {
		to, err := a.URL.Parse(a.Location)
		if err != nil || hops >= 5 || !sameOwner(given, to) {
			return nil, errors.New("it points to another site")
		}
		if a, err = s.Client.Send(ctx, method, to.String(), h, body, 64<<20); err != nil {
			return nil, err
		}
	}
	if a.Status == http.StatusUnauthorized || a.Status == http.StatusForbidden {
		return nil, errors.New("the name or the password was refused")
	}
	return a, nil
}

// davKind is what is looked for: address books or calendars.
type davKind struct {
	at   string // where RFC 6764 says to begin
	what string
	ask  string
}

var (
	davBooks     = davKind{davFound, "address book", `<d:propfind xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:carddav"><d:prop><d:current-user-principal/><c:addressbook-home-set/><d:resourcetype/><d:displayname/></d:prop></d:propfind>`}
	davCalendars = davKind{"/.well-known/caldav", "calendar", `<d:propfind xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav"><d:prop><d:current-user-principal/><c:calendar-home-set/><c:supported-calendar-component-set/><d:resourcetype/><d:displayname/></d:prop></d:propfind>`}
)

// davPlace is an address book or a calendar found.
type davPlace struct {
	URL  string `json:"url"`
	Name string `json:"name"`
}

// findDAV finds what is at an address: that one, or those in the home of whoever signs in (RFC 6764). It never answers
// none without an error.
func (s *Server) findDAV(ctx context.Context, given, login, password string, kind davKind) ([]davPlace, error) {
	next, depth := given, "0"
	if u, err := url.Parse(given); err == nil && (u.Path == "" || u.Path == "/") {
		next = strings.TrimRight(given, "/") + kind.at
	}
	tried := map[string]bool{}
	last := errors.New("it has no " + kind.what)
	for range 5 {
		if tried[next+depth] {
			break
		}
		tried[next+depth] = true
		reply, from, err := s.askDAV(ctx, "PROPFIND", next, given, login, password, depth, kind.ask)
		if err != nil {
			last = err
			if strings.HasSuffix(next, kind.at) { // not every server has it
				next = given
				continue
			}
			return nil, err
		}
		var principal, home string
		var found []davPlace
		for _, r := range reply.Responses {
			href, err := from.Parse(strings.TrimSpace(r.Href))
			if err != nil || !sameOwner(given, href) { // the password goes there next
				continue
			}
			for _, p := range r.Props {
				if p.Status != "" && !strings.Contains(p.Status, " 200") {
					continue
				}
				if x := p.Prop.Kind; x.Book != nil && kind == davBooks || x.Calendar != nil && kind == davCalendars && p.Prop.appointments() {
					found = append(found, davPlace{href.String(), shorten(cmp.Or(strings.TrimSpace(p.Prop.Name), from.Hostname()), 80)})
				}
				principal = cmp.Or(principal, p.Prop.Principal.Href)
				home = cmp.Or(home, map[bool]string{true: p.Prop.Home.Href, false: p.Prop.Calendars.Href}[kind == davBooks])
			}
		}
		switch {
		case len(found) > 0:
			return found, nil
		case home != "":
			depth = "1"
			principal = home
		case principal == "":
			return nil, errors.New("it has no " + kind.what)
		}
		to, err := from.Parse(strings.TrimSpace(principal))
		if err != nil {
			return nil, err
		}
		next = to.String()
	}
	return nil, last
}
