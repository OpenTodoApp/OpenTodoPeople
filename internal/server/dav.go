package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/contacts"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/photo"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// CardDAV (RFC 6352; OpenSpec: address-book): the phone's own contacts app reads and writes the people here, signed in with
// an app password. It serves one address book, with everyone but those kept private, and what phones ask of it: discovery,
// a list with versions, and cards. What a phone writes is a change like any other, with its undo.
const (
	davRoot  = "/dav/"
	davMe    = davRoot + "me/"
	davHome  = davMe + "books/"
	davBook  = davHome + "people/"
	davFound = "/.well-known/carddav"
)

func (s *Server) davRoutes() {
	s.handle(davFound, public("where a contacts app looks first (RFC 6764): it only says where the address book is"), func(w http.ResponseWriter, r *http.Request, _ *visitor) error {
		http.Redirect(w, r, davRoot, http.StatusMovedPermanently)
		return nil
	})
	for _, m := range []string{"OPTIONS", "PROPFIND", "PROPPATCH", "REPORT", "GET", "HEAD", "PUT", "DELETE"} {
		if m == "HEAD" { // GET answers it
			continue
		}
		s.handle(m+" "+davRoot+"{rest...}", contactsApp, s.dav)
	}
}

// forContacts says whether a request is a contacts app's.
func forContacts(r *http.Request) bool {
	return r.URL.Path == davFound || strings.HasPrefix(r.URL.Path, davRoot)
}

var errAppPassword = &failure{http.StatusUnauthorized, "app_password", "Sign in with an app password, made in Settings › Connected apps, under Contacts."}

// appVisitor is who calls the routes of contacts apps. It looks at nothing but the app password; the name does not matter,
// because there is one person here.
func (s *Server) appVisitor(r *http.Request) (*visitor, error) {
	_, secret, ok := r.BasicAuth()
	if !ok || secret == "" {
		return nil, errAppPassword
	}
	t, err := s.Store.UseAppPassword(r.Context(), secret, s.Now())
	if errors.Is(err, store.ErrNotFound) {
		return nil, errAppPassword
	} else if err != nil {
		return nil, err
	}
	return &visitor{token: true, name: t.Name, readOnly: t.ReadOnly}, nil
}

func (s *Server) dav(w http.ResponseWriter, r *http.Request, v *visitor) error {
	w.Header().Set("DAV", "1, 3, addressbook")
	switch r.Method {
	case http.MethodOptions:
		w.Header().Set("Allow", "OPTIONS, PROPFIND, REPORT, GET, HEAD, PUT, DELETE")
		w.WriteHeader(http.StatusNoContent)
		return nil
	case "PROPFIND":
		return s.propfind(w, r, !v.readOnly)
	case "REPORT":
		return s.report(w, r)
	case "PROPPATCH": // the name of the book is not the phone's to change
		return &failure{http.StatusForbidden, "read_only", "This cannot be changed."}
	}
	uid, ok := cardUID(r.URL.Path)
	if !ok {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			return errNotFound
		}
		return &failure{http.StatusForbidden, "read_only", "There is one address book here."}
	}
	switch r.Method {
	case http.MethodPut:
		return s.putCard(w, r, uid)
	case http.MethodDelete:
		return s.deleteCard(w, r, uid)
	}
	b, err := s.cards(r.Context())
	if err != nil {
		return err
	}
	d := b.find(uid)
	if d == nil {
		return errNotFound
	}
	card, err := b.write(r.Context(), s.Store, d)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.Header().Set("ETag", b.etag(d))
	_, err = w.Write(card) // #nosec G705 -- a vCard, with nosniff
	return err
}

// cardUID reads the identifier of a card from its address.
func cardUID(p string) (string, bool) {
	name, ok := strings.CutPrefix(p, davBook)
	if !ok || name == "" || strings.Contains(name, "/") || len(name) > 300 {
		return "", false
	}
	return strings.TrimSuffix(name, ".vcf"), true
}

func cardAddress(uid string) string { return davBook + url.PathEscape(uid) + ".vcf" }

// addressBook is everyone as cards.
type addressBook struct {
	all    []store.Dossier
	circle map[int64]string
}

func (s *Server) cards(ctx context.Context) (*addressBook, error) {
	b := &addressBook{circle: map[int64]string{}}
	var err error
	if b.all, err = s.Store.Dossiers(ctx); err != nil {
		return nil, err
	}
	circles, err := s.Store.Circles(ctx)
	for _, c := range circles {
		b.circle[c.ID] = c.Name
	}
	return b, err
}

func (b *addressBook) find(uid string) *store.Dossier {
	for i := range b.all {
		if b.all[i].UID == uid {
			return &b.all[i]
		}
	}
	return nil
}

func (b *addressBook) write(ctx context.Context, st *store.Store, d *store.Dossier) ([]byte, error) {
	var picture []byte
	if d.Photo != "" {
		var err error
		if _, picture, err = st.Photo(ctx, d.Photo); err != nil && !errors.Is(err, store.ErrNotFound) {
			return nil, err
		}
	}
	var out bytes.Buffer
	contacts.WriteCard(&out, d, circleList(d.Circles, b.circle), picture)
	return out.Bytes(), nil
}

// etag is the version of a card: what it says, with the photo by its name.
func (b *addressBook) etag(d *store.Dossier) string {
	var out bytes.Buffer
	contacts.WriteCard(&out, d, circleList(d.Circles, b.circle), []byte(d.Photo))
	sum := sha256.Sum256(out.Bytes())
	return `"` + hex.EncodeToString(sum[:12]) + `"`
}

// tag changes when any card does: a phone asks for it first, and stops there when it is the same.
func (b *addressBook) tag() string {
	h := sha256.New()
	for i := range b.all {
		_, _ = io.WriteString(h, b.all[i].UID+b.etag(&b.all[i]))
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}

const (
	nsDAV  = "DAV:"
	nsCard = "urn:ietf:params:xml:ns:carddav"
	nsCS   = "http://calendarserver.org/ns/"
)

// davProps is what a request asks for; none names everything.
type davProps struct {
	names []xml.Name
}

func (p *davProps) UnmarshalXML(d *xml.Decoder, _ xml.StartElement) error {
	for {
		t, err := d.Token()
		if err != nil {
			return err
		}
		switch t := t.(type) {
		case xml.StartElement:
			if len(p.names) < 100 {
				p.names = append(p.names, t.Name)
			}
			if err := d.Skip(); err != nil {
				return err
			}
		case xml.EndElement:
			return nil
		}
	}
}

var errXML = &failure{http.StatusBadRequest, "xml", "The request could not be read."}

func readXML(r *http.Request, what any) error {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if xml.Unmarshal(raw, what) != nil {
		return errXML
	}
	return nil
}

// davAnswer writes a multistatus.
type davAnswer struct{ out bytes.Buffer }

func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s)) // a buffer never fails
	return b.String()
}

// add says what a resource has of what was asked: values holds the XML inside each property it knows.
func (a *davAnswer) add(href string, asked []xml.Name, values map[xml.Name]string) {
	a.out.WriteString("<d:response><d:href>" + esc(href) + "</d:href>")
	var has, lacks strings.Builder
	if len(asked) == 0 {
		for n := range values {
			if n.Local != "address-data" {
				asked = append(asked, n)
			}
		}
	}
	for _, n := range asked {
		tag := `x:` + esc(n.Local) + ` xmlns:x="` + esc(n.Space) + `"`
		if v, ok := values[n]; ok {
			has.WriteString("<" + tag + ">" + v + "</x:" + esc(n.Local) + ">")
		} else {
			lacks.WriteString("<" + tag + "/>")
		}
	}
	if has.Len() > 0 {
		a.out.WriteString("<d:propstat><d:prop>" + has.String() + "</d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat>")
	}
	if lacks.Len() > 0 {
		a.out.WriteString("<d:propstat><d:prop>" + lacks.String() + "</d:prop><d:status>HTTP/1.1 404 Not Found</d:status></d:propstat>")
	}
	a.out.WriteString("</d:response>")
}

func (a *davAnswer) gone(href string) {
	a.out.WriteString("<d:response><d:href>" + esc(href) + "</d:href><d:status>HTTP/1.1 404 Not Found</d:status></d:response>")
}

func (a *davAnswer) send(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusMultiStatus)
	_, err := fmt.Fprintf(w, `<?xml version="1.0" encoding="utf-8"?><d:multistatus xmlns:d="DAV:" xmlns:card=%q>%s</d:multistatus>`, nsCard, a.out.String()) // #nosec G705 -- XML whose every value is escaped
	return err
}

// propfind says what is there; writes is whether this password may change it, which phones look at before they offer to.
func (s *Server) propfind(w http.ResponseWriter, r *http.Request, writes bool) error {
	var in struct {
		Prop davProps `xml:"DAV: prop"`
	}
	if err := readXML(r, &in); err != nil {
		return err
	}
	ctx, below := r.Context(), r.Header.Get("Depth") != "0"
	var a davAnswer
	dav := func(l string) xml.Name { return xml.Name{Space: nsDAV, Local: l} }
	me := "<d:href>" + davMe + "</d:href>"
	may := "<d:privilege><d:read/></d:privilege>"
	if writes {
		may = "<d:privilege><d:all/></d:privilege>" + may + "<d:privilege><d:write/></d:privilege>"
	}
	base := func(kind, name string) map[xml.Name]string {
		return map[xml.Name]string{dav("resourcetype"): kind, dav("displayname"): esc(name), dav("current-user-principal"): me, dav("owner"): me,
			dav("current-user-privilege-set"): may}
	}
	home := func() {
		v := base("<d:collection/>", "OpenTodo People")
		a.add(davHome, in.Prop.names, v)
	}
	book := func(b *addressBook) {
		v := base("<d:collection/><card:addressbook/>", "People")
		v[xml.Name{Space: nsCS, Local: "getctag"}] = b.tag()
		v[xml.Name{Space: nsCard, Local: "addressbook-description"}] = "OpenTodo People"
		v[xml.Name{Space: nsCard, Local: "supported-address-data"}] = `<card:address-data-type content-type="text/vcard" version="3.0"/>`
		v[xml.Name{Space: nsCard, Local: "max-resource-size"}] = itoa(maxPhoto)
		v[dav("supported-report-set")] = "<d:supported-report><d:report><card:addressbook-multiget/></d:report></d:supported-report><d:supported-report><d:report><card:addressbook-query/></d:report></d:supported-report>"
		a.add(davBook, in.Prop.names, v)
	}
	switch p := strings.TrimSuffix(r.URL.Path, "/") + "/"; p {
	case davRoot, davMe:
		v := base("<d:collection/>", "OpenTodo People")
		if p == davMe {
			v[dav("resourcetype")] = "<d:collection/><d:principal/>"
			v[dav("principal-URL")] = me
		}
		v[xml.Name{Space: nsCard, Local: "addressbook-home-set"}] = "<d:href>" + davHome + "</d:href>"
		a.add(p, in.Prop.names, v)
	case davHome:
		home()
		if below {
			b, err := s.cards(ctx)
			if err != nil {
				return err
			}
			book(b)
		}
	case davBook:
		b, err := s.cards(ctx)
		if err != nil {
			return err
		}
		book(b)
		if below {
			for i := range b.all {
				a.add(cardAddress(b.all[i].UID), in.Prop.names, cardProps(b, &b.all[i]))
			}
		}
	default:
		uid, ok := cardUID(r.URL.Path)
		if !ok {
			return errNotFound
		}
		b, err := s.cards(ctx)
		if err != nil {
			return err
		}
		d := b.find(uid)
		if d == nil {
			return errNotFound
		}
		a.add(cardAddress(uid), in.Prop.names, cardProps(b, d))
	}
	return a.send(w)
}

func cardProps(b *addressBook, d *store.Dossier) map[xml.Name]string {
	return map[xml.Name]string{
		{Space: nsDAV, Local: "getetag"}:         esc(b.etag(d)),
		{Space: nsDAV, Local: "getcontenttype"}:  "text/vcard; charset=utf-8",
		{Space: nsDAV, Local: "resourcetype"}:    "",
		{Space: nsDAV, Local: "displayname"}:     esc(d.Name),
		{Space: nsDAV, Local: "getlastmodified"}: d.Updated.UTC().Format(http.TimeFormat),
	}
}

// report answers with cards: those named (multiget), or those a search finds (query).
func (s *Server) report(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		XMLName xml.Name
		Prop    davProps `xml:"DAV: prop"`
		Hrefs   []string `xml:"DAV: href"`
		Filter  struct {
			Test  string `xml:"test,attr"`
			Props []struct {
				Name    string   `xml:"name,attr"`
				Matches []string `xml:"text-match"`
			} `xml:"prop-filter"`
		} `xml:"filter"`
	}
	if err := readXML(r, &in); err != nil {
		return err
	}
	b, err := s.cards(r.Context())
	if err != nil {
		return err
	}
	var a davAnswer
	add := func(d *store.Dossier, card []byte) {
		v := cardProps(b, d)
		v[xml.Name{Space: nsCard, Local: "address-data"}] = esc(string(card))
		asked := in.Prop.names
		if len(asked) == 0 {
			asked = []xml.Name{{Space: nsDAV, Local: "getetag"}, {Space: nsCard, Local: "address-data"}}
		}
		a.add(cardAddress(d.UID), asked, v)
	}
	switch in.XMLName.Local {
	case "addressbook-multiget":
		for _, h := range in.Hrefs[:min(len(in.Hrefs), 5000)] {
			u, err := url.Parse(strings.TrimSpace(h))
			if err != nil {
				continue
			}
			uid, ok := cardUID(u.Path)
			d := b.find(uid)
			if !ok || d == nil {
				a.gone(h)
				continue
			}
			card, err := b.write(r.Context(), s.Store, d)
			if err != nil {
				return err
			}
			add(d, card)
		}
	case "addressbook-query":
		for i := range b.all {
			d := &b.all[i]
			card, err := b.write(r.Context(), s.Store, d)
			if err != nil {
				return err
			}
			found := len(in.Filter.Props) == 0
			for _, p := range in.Filter.Props {
				hit := cardSays(card, p.Name, p.Matches)
				if found = hit; hit != (in.Filter.Test == "allof") {
					break
				}
			}
			if found {
				add(d, card)
			}
		}
	default:
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		_, err := io.WriteString(w, `<?xml version="1.0" encoding="utf-8"?><d:error xmlns:d="DAV:"><d:supported-report/></d:error>`)
		return err
	}
	return a.send(w)
}

// cardSays says whether a property of a card is there, with one of the texts in it.
func cardSays(card []byte, property string, texts []string) bool {
	for _, l := range strings.Split(strings.ReplaceAll(string(card), "\r\n ", ""), "\r\n") {
		name, value, _ := strings.Cut(l, ":")
		name, _, _ = strings.Cut(name, ";")
		if i := strings.IndexByte(name, '.'); i >= 0 {
			name = name[i+1:]
		}
		if !strings.EqualFold(name, property) {
			continue
		}
		if len(texts) == 0 {
			return true
		}
		for _, t := range texts {
			if strings.Contains(strings.ToLower(value), strings.ToLower(strings.TrimSpace(t))) {
				return true
			}
		}
	}
	return false
}

var errPrecondition = &failure{http.StatusPreconditionFailed, "changed", "It was changed meanwhile."}

// asKnown says whether a card is still the one the phone knew (If-Match, If-None-Match).
func asKnown(r *http.Request, b *addressBook, d *store.Dossier) bool {
	if m := r.Header.Get("If-Match"); m != "" && (d == nil || m != "*" && !strings.Contains(m, b.etag(d))) {
		return false
	}
	return r.Header.Get("If-None-Match") != "*" || d == nil
}

func (s *Server) putCard(w http.ResponseWriter, r *http.Request, uid string) error {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	read, err := contacts.ReadCards(raw)
	if err != nil || len(read) != 1 {
		return &failure{http.StatusBadRequest, "card", "This is not one contact card."}
	}
	card := read[0]
	ctx := r.Context()
	b, err := s.cards(ctx)
	if err != nil {
		return err
	}
	d := b.find(uid)
	if !asKnown(r, b, d) {
		return errPrecondition
	}
	id, status := int64(0), http.StatusNoContent
	if d == nil {
		if id, err = s.Store.AddCard(ctx, uid, card.PersonEdit, s.Now()); err != nil {
			return err
		}
		status = http.StatusCreated
	} else {
		id = d.ID
		if _, err = s.Store.EditPerson(ctx, id, asWritten(card, d), s.Now()); err != nil {
			return err
		}
	}
	if err := s.putPicture(ctx, id, card.Photo, raw, d); err != nil {
		return err
	}
	s.wakeLinks()
	// No ETag: the card kept is not byte for byte the one sent, so the phone reads it again (RFC 6352, 6.3.2.3).
	w.WriteHeader(status)
	return nil
}

// putPicture keeps the picture of a card, when it is not the very one that was given out.
func (s *Server) putPicture(ctx context.Context, id int64, sent, card []byte, d *store.Dossier) error {
	had := ""
	if d != nil {
		had = d.Photo
	}
	if len(sent) == 0 {
		if had == "" {
			return nil
		}
		_, err := s.Store.SetPhoto(ctx, id, "", nil, s.Now())
		return err
	}
	if had != "" {
		_, old, err := s.Store.Photo(ctx, had)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return err
		}
		flat := strings.NewReplacer("\r\n ", "", "\n ", "", "\r\n\t", "", "\n\t", "").Replace(string(card))
		if strings.Contains(flat, base64.StdEncoding.EncodeToString(old)) {
			return nil
		}
	}
	_, err := s.Store.SetPhoto(ctx, id, photo.Type, sent, s.Now())
	return err
}

// asWritten is the change a phone's card makes to someone: what it left out was removed there, except what a phone does not
// know of (a handle in a messaging app, the pronouns).
func asWritten(card contacts.Card, d *store.Dossier) store.PersonEdit {
	e := card.PersonEdit
	none := func(p **string) {
		if *p == nil {
			*p = new(string)
		}
	}
	none(&e.Nickname)
	none(&e.Work)
	none(&e.Role)
	none(&e.About)
	none(&e.Birthday)
	e.Place, e.MetOn, e.HowMet, e.Interests, e.Circles = nil, nil, nil, nil, nil
	// The two halves of the name were a guess when nobody had written them: sent back as they were, they stay so.
	if d.Given == "" && d.Family == "" && e.Name != nil && *e.Name == d.Name {
		e.Given, e.Family = nil, nil
	}
	ways := []store.Way{}
	if e.Ways != nil {
		ways = *e.Ways
	}
	for _, kind := range []string{"handle"} {
		there := false
		for _, x := range ways {
			there = there || x.Kind == kind
		}
		for _, x := range d.Ways {
			if x.Kind == kind && !there {
				ways = append(ways, x)
			}
		}
	}
	e.Ways = &ways
	return e
}

func (s *Server) deleteCard(w http.ResponseWriter, r *http.Request, uid string) error {
	b, err := s.cards(r.Context())
	if err != nil {
		return err
	}
	d := b.find(uid)
	if d == nil {
		return errNotFound
	}
	if !asKnown(r, b, d) {
		return errPrecondition
	}
	if _, err := s.Store.RemovePerson(r.Context(), d.ID, s.Now()); err != nil {
		return err
	}
	s.wakeLinks()
	w.WriteHeader(http.StatusNoContent)
	return nil
}
