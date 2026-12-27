// Package contacts reads and writes people as other apps keep them: vCard, the CSV files of Google, Outlook, LinkedIn and
// others, and Monica's export.
package contacts

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime/quotedprintable"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/photo"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

type property struct {
	group, name string
	params      map[string][]string
	value       string
}

func (p property) is(param, value string) bool {
	return slices.ContainsFunc(p.params[param], func(v string) bool { return strings.EqualFold(v, value) })
}

// Card is a vCard as it was read: the person, and what a phone writes back.
type Card = store.Import

// ReadCards reads a file of vCards, versions 2.1 to 4.0.
func ReadCards(data []byte) ([]Card, error) {
	text := string(data)
	if !utf8.ValidString(text) {
		text = latin1(data)
	}
	text = strings.TrimPrefix(text, "\ufeff")
	var cards []Card
	var props []property
	in, groups := false, false
	for _, l := range unfold(text) {
		p, ok := parseLine(l)
		if !ok {
			continue
		}
		switch {
		case p.name == "BEGIN" && strings.EqualFold(p.value, "vcard"):
			in, props = true, nil
		case p.name == "END" && strings.EqualFold(p.value, "vcard") && in:
			in = false
			if group := slices.ContainsFunc(props, func(p property) bool {
				return (p.name == "KIND" || p.name == "X-ADDRESSBOOKSERVER-KIND") && strings.EqualFold(p.value, "group")
			}); group {
				groups = true // a list of an address book, not someone
				continue
			}
			cards = append(cards, person(props))
		case in:
			props = append(props, p)
		}
	}
	if len(cards) == 0 && !groups {
		return nil, fmt.Errorf("there is no contact in this file")
	}
	return cards, nil
}

func latin1(b []byte) string {
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r)
}

// unfold joins the lines a card breaks: those that begin with a space, and the quoted-printable ones that end with =.
func unfold(s string) []string {
	var out []string
	soft := false
	for l := range strings.SplitSeq(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		switch {
		case soft && len(out) > 0:
			out[len(out)-1] += l
		case len(l) > 0 && (l[0] == ' ' || l[0] == '\t') && len(out) > 0:
			out[len(out)-1] += l[1:]
		default:
			out = append(out, l)
		}
		last := out[len(out)-1]
		soft = strings.HasSuffix(last, "=") && strings.Contains(strings.ToUpper(last), "QUOTED-PRINTABLE")
		if soft {
			out[len(out)-1] = strings.TrimSuffix(last, "=")
		}
	}
	return out
}

func parseLine(l string) (property, bool) {
	// The colon that ends the name is the first one outside quotes.
	quoted, end := false, -1
	for i := range len(l) {
		if l[i] == '"' {
			quoted = !quoted
		} else if l[i] == ':' && !quoted {
			end = i
			break
		}
	}
	if end < 1 {
		return property{}, false
	}
	parts := strings.Split(l[:end], ";")
	p := property{name: strings.ToUpper(parts[0]), params: map[string][]string{}, value: l[end+1:]}
	if g, n, ok := strings.Cut(p.name, "."); ok {
		p.group, p.name = g, n
	}
	for _, x := range parts[1:] {
		k, v, ok := strings.Cut(x, "=")
		if !ok {
			k, v = "TYPE", k // as 2.1 writes TEL;HOME:
			if strings.EqualFold(v, "quoted-printable") || strings.EqualFold(v, "base64") {
				k = "ENCODING"
			}
		}
		for one := range strings.SplitSeq(strings.Trim(v, `"`), ",") {
			p.params[strings.ToUpper(k)] = append(p.params[strings.ToUpper(k)], strings.ToLower(one))
		}
	}
	if p.is("ENCODING", "quoted-printable") {
		if b, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(p.value))); err == nil {
			p.value = string(b)
			if !utf8.ValidString(p.value) {
				p.value = latin1(b)
			}
		}
	}
	return p, true
}

func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			if s[i] == 'n' || s[i] == 'N' {
				b.WriteByte('\n')
			} else {
				b.WriteByte(s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return strings.TrimSpace(b.String())
}

// split cuts at a separator that is not escaped.
func split(s string, sep byte) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' {
			i++
		} else if s[i] == sep {
			out, start = append(out, unescape(s[start:i])), i+1
		}
	}
	return append(out, unescape(s[start:]))
}

var appleLabel = regexp.MustCompile(`^_\$!<(.*)>!\$_$`)

func label(p property, labels map[string]string) string {
	if l := labels[p.group]; p.group != "" && l != "" {
		if m := appleLabel.FindStringSubmatch(l); m != nil {
			l = strings.ToLower(m[1])
		}
		return l
	}
	for _, t := range p.params["TYPE"] {
		switch t {
		case "home", "work", "cell", "mobile", "main":
			if t == "cell" {
				t = "mobile"
			}
			return t
		}
	}
	return ""
}

func date(s string) string {
	s = strings.TrimSpace(s)
	if noYear := strings.HasPrefix(s, "1604-"); noYear { // Apple's way of saying no year
		s = "-" + s[4:]
	}
	if i := strings.IndexByte(s, 'T'); i > 0 {
		s = s[:i]
	}
	if len(s) == 8 && !strings.Contains(s, "-") {
		s = s[:4] + "-" + s[4:6] + "-" + s[6:]
	}
	y, m, d, err := store.ParseOn(s)
	if err != nil {
		return ""
	}
	return store.Date{Year: y, Month: m, Day: d}.On()
}

func person(props []property) Card {
	var c Card
	labels := map[string]string{}
	for _, p := range props {
		if p.name == "X-ABLABEL" {
			labels[p.group] = unescape(p.value)
		}
	}
	ways := []store.Way{}
	set := func(to **string, v string) {
		if v != "" && *to == nil {
			*to = &v
		}
	}
	for _, p := range props {
		v := unescape(p.value)
		switch p.name {
		case "UID":
			c.UID = strings.TrimPrefix(v, "urn:uuid:")
		case "FN":
			set(&c.Name, v)
		case "N":
			n := append(split(p.value, ';'), "", "", "", "")
			set(&c.Family, n[0])
			set(&c.Given, strings.TrimSpace(n[1]+" "+n[2]))
		case "NICKNAME":
			set(&c.Nickname, strings.Join(split(p.value, ','), ", "))
		case "ORG":
			set(&c.Work, strings.Trim(strings.Join(split(p.value, ';'), ", "), ", "))
		case "TITLE", "ROLE":
			set(&c.Role, v)
		case "NOTE":
			set(&c.About, v)
		case "PRONOUNS":
			set(&c.Pronouns, v)
		case "TZ":
			if _, err := time.LoadLocation(v); err == nil && strings.Contains(v, "/") {
				set(&c.Timezone, v)
			}
		case "BDAY":
			if p.params["X-APPLE-OMIT-YEAR"] != nil && len(v) > 4 {
				v = "-" + v[4:]
			}
			if on := date(v); on != "" {
				c.Birthday = &on
			}
		case "ANNIVERSARY", "X-ANNIVERSARY", "X-ABDATE":
			if on := date(v); on != "" {
				kind, l := "anniversary", label(p, labels)
				if l != "" && !strings.EqualFold(l, "anniversary") {
					kind = "other"
				} else {
					l = ""
				}
				c.Dates = append(c.Dates, store.DateEdit{Kind: &kind, Label: &l, On: &on})
			}
		case "EMAIL":
			ways = append(ways, store.Way{Kind: "email", Label: label(p, labels), Value: v})
		case "TEL":
			ways = append(ways, store.Way{Kind: "phone", Label: label(p, labels), Value: v})
		case "URL":
			ways = append(ways, store.Way{Kind: "link", Label: label(p, labels), Value: v})
		case "ADR":
			a := split(p.value, ';')
			var lines []string
			at := func(i int) string {
				if i < len(a) {
					return a[i]
				}
				return ""
			}
			for _, l := range []string{at(1), at(2), at(0), strings.TrimSpace(at(5) + " " + at(3)), at(4), at(6)} {
				if l != "" {
					lines = append(lines, l)
				}
			}
			ways = append(ways, store.Way{Kind: "address", Label: label(p, labels), Value: strings.Join(lines, "\n")})
			if at(3) != "" && (label(p, labels) != "work" || c.Place == nil) {
				place := strings.Trim(at(3)+", "+at(6), ", ")
				c.Place = &place
			}
		case "IMPP", "X-SOCIALPROFILE":
			service, handle := "", v
			if i := strings.IndexByte(v, ':'); i > 0 && !strings.Contains(v, "://") {
				service, handle = strings.ToLower(v[:i]), v[i+1:]
			}
			if s := p.params["X-SERVICE-TYPE"]; len(s) > 0 {
				service = s[0]
			} else if t := p.params["TYPE"]; len(t) > 0 && p.name == "X-SOCIALPROFILE" {
				service = t[0]
			}
			if u := p.params["X-USER"]; len(u) > 0 {
				handle = u[0]
			}
			if strings.Contains(handle, "://") {
				ways = append(ways, store.Way{Kind: "link", Label: service, Value: handle})
			} else {
				ways = append(ways, store.Way{Kind: "handle", Label: service, Value: handle})
			}
		case "CATEGORIES":
			for _, g := range split(p.value, ',') {
				if g != "" && !strings.EqualFold(g, "myContacts") {
					c.Circles = append(c.Circles, g)
				}
			}
		case "PHOTO":
			raw := p.value
			if i := strings.Index(raw, ";base64,"); strings.HasPrefix(raw, "data:") && i > 0 {
				raw = raw[i+8:]
			} else if strings.Contains(raw, "://") {
				continue // an address elsewhere: it is not fetched
			}
			if b, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(raw), "")); err == nil {
				if small, err := photo.Make(b); err == nil {
					c.Photo, c.PhotoType = small, photo.Type
				}
			}
		}
	}
	c.Ways = &ways
	if c.Name == nil {
		n := strings.TrimSpace(or(c.Given) + " " + or(c.Family))
		if n == "" {
			n = or(c.Work)
		}
		if n == "" && len(ways) > 0 {
			n = ways[0].Value
		}
		c.Name = &n
	}
	return c
}

func or(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func escape(s string) string {
	return strings.NewReplacer("\\", "\\\\", "\n", "\\n", ",", "\\,", ";", "\\;", "\r", "").Replace(s)
}

// WriteCard writes someone as a vCard 3.0, the version every contacts app reads. circle names their circles; picture may
// be nil.
func WriteCard(w *bytes.Buffer, d *store.Dossier, circles []string, picture []byte) {
	line := func(name, value string) {
		if value == "" {
			return
		}
		l := name + ":" + value
		for first := true; len(l) > 0; first = false {
			n := 74
			if first {
				n = 75
			} else {
				w.WriteByte(' ')
			}
			if len(l) <= n {
				n = len(l)
			} else {
				for !utf8.RuneStart(l[n]) {
					n--
				}
			}
			w.WriteString(l[:n])
			w.WriteString("\r\n")
			l = l[n:]
		}
	}
	line("BEGIN", "VCARD")
	line("VERSION", "3.0")
	line("PRODID", "-//OpenTodo//People//EN")
	line("UID", escape(d.UID))
	line("REV", d.Updated.UTC().Format("20060102T150405Z"))
	given, family := d.Given, d.Family
	if given == "" && family == "" {
		// The last word is the family name, as most phones guess too.
		if i := strings.LastIndexByte(d.Name, ' '); i > 0 {
			given, family = d.Name[:i], d.Name[i+1:]
		} else {
			given = d.Name
		}
	}
	line("FN", escape(d.Name))
	line("N", escape(family)+";"+escape(given)+";;;")
	line("NICKNAME", escape(d.Nickname))
	line("ORG", escape(d.Work))
	line("TITLE", escape(d.Role))
	line("NOTE", escape(d.About))
	line("X-PRONOUNS", escape(d.Pronouns))
	line("TZ", escape(d.Timezone))
	n := 0
	labelled := func(name, l, value string) {
		switch strings.ToLower(l) {
		case "home", "work":
			line(name+";TYPE="+strings.ToUpper(l), value)
		case "mobile":
			line(name+";TYPE=CELL", value)
		case "":
			line(name, value)
		default:
			n++
			g := fmt.Sprintf("item%d.", n)
			line(g+name, value)
			line(g+"X-ABLabel", escape(l))
		}
	}
	for _, x := range d.Ways {
		switch x.Kind {
		case "email":
			labelled("EMAIL", x.Label, escape(x.Value))
		case "phone":
			labelled("TEL", x.Label, escape(x.Value))
		case "link":
			labelled("URL", x.Label, escape(x.Value))
		case "address":
			labelled("ADR", x.Label, ";;"+escape(x.Value)+";;;;")
		case "handle":
			line("IMPP;X-SERVICE-TYPE="+strings.Map(plain, x.Label), escape("x-apple:"+x.Value))
		}
	}
	for _, x := range d.Dates {
		on := x.On()
		omit := ""
		if x.Year == 0 {
			on, omit = "1604"+on[1:], ";X-APPLE-OMIT-YEAR=1604"
		}
		switch x.Kind {
		case "birthday":
			line("BDAY"+omit, on)
		case "anniversary":
			n++
			line(fmt.Sprintf("item%d.X-ABDATE%s", n, omit), on)
			line(fmt.Sprintf("item%d.X-ABLabel", n), "_$!<Anniversary>!$_")
		default:
			n++
			line(fmt.Sprintf("item%d.X-ABDATE%s", n, omit), on)
			line(fmt.Sprintf("item%d.X-ABLabel", n), escape(x.Label))
		}
	}
	if len(circles) > 0 {
		var all []string
		for _, c := range circles {
			all = append(all, escape(c))
		}
		line("CATEGORIES", strings.Join(all, ","))
	}
	if len(picture) > 0 {
		line("PHOTO;ENCODING=b;TYPE=JPEG", base64.StdEncoding.EncodeToString(picture))
	}
	line("END", "VCARD")
}

func plain(r rune) rune {
	if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' {
		return r
	}
	return '-'
}
