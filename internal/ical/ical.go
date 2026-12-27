// Package ical reads the appointments of a calendar, those that repeat too, and writes a calendar of days to remember.
package ical

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

type property struct {
	name   string
	params map[string]string
	value  string
}

type event struct {
	uid, title, place, status, class string
	start                            time.Time
	allDay                           bool
	rule                             string
	except                           map[string]bool
	replaces                         string // the day an exception to a rule stands for
	emails                           []string
	names                            map[string]string
}

// maxEvents is how many a calendar gives at most between two days.
const maxEvents = 5000

// Name is what a calendar calls itself, "" when it does not say.
func Name(data []byte) string {
	for _, l := range lines(data) {
		if p := parse(l); p.name == "X-WR-CALNAME" || p.name == "NAME" {
			return unescape(p.value)
		}
	}
	return ""
}

// Read lists the appointments between two days, both in it, as days and hours in a zone. Private ones and those
// cancelled are left out.
func Read(data []byte, from, to string, zone *time.Location) ([]store.Event, error) {
	if !bytes.Contains(data, []byte("BEGIN:VCALENDAR")) {
		return nil, errors.New("this address does not give a calendar")
	}
	var all []event
	var e *event
	depth := 0 // inside something of an event, such as an alarm
	for _, l := range lines(data) {
		p := parse(l)
		switch {
		case p.name == "BEGIN" && p.value == "VEVENT":
			e, depth = &event{except: map[string]bool{}, names: map[string]string{}}, 0
		case e == nil:
		case p.name == "BEGIN":
			depth++
		case p.name == "END" && p.value != "VEVENT":
			depth--
		case p.name == "END":
			if !e.start.IsZero() && e.status != "CANCELLED" && e.class != "PRIVATE" && e.class != "CONFIDENTIAL" {
				all = append(all, *e)
			}
			e = nil
		case depth > 0:
		case p.name == "UID":
			e.uid = p.value
		case p.name == "SUMMARY":
			e.title = unescape(p.value)
		case p.name == "LOCATION":
			e.place = unescape(p.value)
		case p.name == "STATUS":
			e.status = strings.ToUpper(p.value)
		case p.name == "CLASS":
			e.class = strings.ToUpper(p.value)
		case p.name == "DTSTART":
			e.start, e.allDay = at(p, zone)
		case p.name == "RRULE":
			e.rule = p.value
		case p.name == "EXDATE":
			for v := range strings.SplitSeq(p.value, ",") {
				t, _ := at(property{params: p.params, value: v}, zone)
				e.except[day.Of(t.In(zone))] = true
			}
		case p.name == "RECURRENCE-ID":
			t, _ := at(p, zone)
			e.replaces = day.Of(t.In(zone))
		case p.name == "ATTENDEE" || p.name == "ORGANIZER":
			if m, ok := strings.CutPrefix(strings.ToLower(p.value), "mailto:"); ok && !slices.Contains(e.emails, m) && len(e.emails) < 50 {
				e.emails = append(e.emails, m)
				if cn := strings.TrimSpace(p.params["CN"]); cn != "" && p.params["CUTYPE"] != "RESOURCE" && p.params["CUTYPE"] != "ROOM" {
					e.names[m] = cn
				}
			}
		}
	}
	moved := map[string]bool{}
	for _, e := range all {
		if e.replaces != "" {
			moved[e.uid+"/"+e.replaces] = true
		}
	}
	out := []store.Event{}
	for _, e := range all {
		for _, t := range e.times(from, to, zone) {
			on := day.Of(t)
			if on < from || on > to || e.except[on] || e.replaces == "" && moved[e.uid+"/"+on] {
				continue
			}
			o := store.Event{UID: e.uid, Day: on, Title: e.title, Place: e.place, Emails: e.emails, Names: e.names}
			if !e.allDay {
				o.Time = t.Format("15:04")
			}
			if out = append(out, o); len(out) == maxEvents {
				return out, nil
			}
		}
	}
	return out, nil
}

var weekdays = map[string]time.Weekday{"SU": 0, "MO": 1, "TU": 2, "WE": 3, "TH": 4, "FR": 5, "SA": 6}

// times lists when an event is, its repetitions too, not past a day: every day, week (on some weekdays), month (on a day
// of it, or the nth weekday) or year. A rule with more than that is read by what is known of it.
func (e *event) times(from, to string, zone *time.Location) []time.Time {
	start := e.start
	if !e.allDay {
		start = start.In(zone)
	}
	if e.rule == "" {
		return []time.Time{start}
	}
	rule := map[string]string{}
	for part := range strings.SplitSeq(e.rule, ";") {
		k, v, _ := strings.Cut(part, "=")
		rule[strings.ToUpper(k)] = strings.ToUpper(v)
	}
	every := max(1, number(rule["INTERVAL"]))
	count := number(rule["COUNT"])
	until := to
	if u := rule["UNTIL"]; u != "" {
		t, _ := at(property{value: u}, zone)
		until = min(until, day.Of(t.In(zone)))
	}
	var by []string
	if rule["BYDAY"] != "" {
		by = strings.Split(rule["BYDAY"], ",")
	}
	var out []time.Time
	n := 0
	add := func(t time.Time) bool { // whether to go on
		if t.Before(start) {
			return true
		}
		if day.Of(t) > until || count > 0 && n == count {
			return false
		}
		n++
		if day.Of(t) >= from {
			out = append(out, t)
		}
		return len(out) < 1000
	}
	clock := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, start.Hour(), start.Minute(), start.Second(), 0, start.Location())
	}
	y, m, d := start.Date()
	for i := 0; i < 20_000; i += every {
		switch rule["FREQ"] {
		case "DAILY":
			if t := clock(y, m, d+i); (len(by) == 0 || slices.ContainsFunc(by, func(b string) bool { return weekdays[last2(b)] == t.Weekday() })) && !add(t) {
				return out
			}
		case "WEEKLY":
			monday := d - (int(start.Weekday())+6)%7 + 7*i
			for k := range 7 {
				t := clock(y, m, monday+k)
				if (len(by) == 0 && t.Weekday() == start.Weekday() || slices.ContainsFunc(by, func(b string) bool { return weekdays[last2(b)] == t.Weekday() })) && !add(t) {
					return out
				}
			}
		case "MONTHLY":
			first := clock(y, m+time.Month(i), 1)
			for _, t := range inMonth(first, d, by, rule["BYMONTHDAY"]) {
				if !add(clock(t.Year(), t.Month(), t.Day())) {
					return out
				}
			}
			if day.Of(first) > until {
				return out
			}
		case "YEARLY":
			if t := clock(y+i, m, d); t.Day() == d && !add(t) { // the 29th of February is only in its years
				return out
			}
			if y+i > day.Year(until) {
				return out
			}
		default:
			return []time.Time{start}
		}
	}
	return out
}

func last2(s string) string { return s[max(0, len(s)-2):] }

func inMonth(first time.Time, d int, by []string, monthDays string) []time.Time {
	days := first.AddDate(0, 1, -1).Day()
	var out []time.Time
	if len(by) == 0 {
		wanted := []int{d}
		if monthDays != "" {
			wanted = nil
			for s := range strings.SplitSeq(monthDays, ",") {
				n, _ := strconv.Atoi(s)
				if n < 0 {
					n += days + 1
				}
				wanted = append(wanted, n)
			}
		}
		for _, n := range wanted {
			if n >= 1 && n <= days {
				out = append(out, first.AddDate(0, 0, n-1))
			}
		}
		return out
	}
	for _, b := range by {
		var same []time.Time
		for k := range days {
			if t := first.AddDate(0, 0, k); t.Weekday() == weekdays[last2(b)] {
				same = append(same, t)
			}
		}
		switch nth, _ := strconv.Atoi(b[:max(0, len(b)-2)]); {
		case nth == 0:
			out = append(out, same...)
		case nth > 0 && nth <= len(same):
			out = append(out, same[nth-1])
		case nth < 0 && -nth <= len(same):
			out = append(out, same[len(same)+nth])
		}
	}
	slices.SortFunc(out, func(a, b time.Time) int { return a.Compare(b) })
	return out
}

func number(s string) int { n, _ := strconv.Atoi(s); return min(max(n, 0), 100_000) }

func at(p property, zone *time.Location) (time.Time, bool) {
	if p.params["VALUE"] == "DATE" || len(p.value) == 8 {
		t, _ := time.ParseInLocation("20060102", p.value, zone)
		return t, true
	}
	if v, ok := strings.CutSuffix(p.value, "Z"); ok {
		t, _ := time.ParseInLocation("20060102T150405", v, time.UTC)
		return t, false
	}
	in := zone
	if name := p.params["TZID"]; name != "" {
		if z, err := time.LoadLocation(strings.TrimPrefix(name, "/")); err == nil {
			in = z
		}
	}
	t, _ := time.ParseInLocation("20060102T150405", p.value, in)
	return t, false
}

func lines(data []byte) []string {
	s := strings.ReplaceAll(string(data), "\r\n", "\n")
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\n ", ""), "\n\t", "")
	return strings.Split(s, "\n")
}

func parse(l string) property {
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
		return property{}
	}
	parts := strings.Split(l[:end], ";")
	p := property{name: strings.ToUpper(parts[0]), params: map[string]string{}, value: strings.TrimSpace(l[end+1:])}
	for _, x := range parts[1:] {
		k, v, _ := strings.Cut(x, "=")
		p.params[strings.ToUpper(k)] = strings.Trim(v, `"`)
	}
	return p
}

func unescape(s string) string {
	return strings.TrimSpace(strings.NewReplacer(`\n`, " ", `\N`, " ", `\,`, ",", `\;`, ";", `\\`, `\`).Replace(s))
}

func escape(s string) string {
	return strings.NewReplacer("\\", "\\\\", "\n", " ", "\r", "", ",", "\\,", ";", "\\;").Replace(s)
}

// fold writes a line in pieces of 75 bytes, never in the middle of a letter.
func fold(w *bytes.Buffer, l string) {
	for first := true; len(l) > 0; first = false {
		n := 75
		if !first {
			w.WriteByte(' ')
			n = 74
		}
		if n >= len(l) {
			n = len(l)
		} else {
			for !utf8.RuneStart(l[n]) {
				n--
			}
		}
		w.WriteString(l[:n] + "\r\n")
		l = l[n:]
	}
}

// Meeting is an appointment to put in a calendar; without a Time it takes the whole day.
type Meeting struct {
	UID, Title, Place, Day, Time string
	Minutes                      int
	// File is the calendar with it alone.
	File []byte
}

// Plan writes a meeting as a calendar of its own, with its hour in UTC. It invites nobody.
func Plan(m Meeting, zone *time.Location, now time.Time) (Meeting, error) {
	on, err := time.ParseInLocation("2006-01-02", m.Day, zone)
	if err != nil || strings.TrimSpace(m.Title) == "" || len(m.Title) > 500 || len(m.Place) > 500 || m.Minutes < 1 || m.Minutes > 24*60 {
		return m, errors.New("not a meeting")
	}
	var w bytes.Buffer
	line := func(l string) { fold(&w, l) }
	line("BEGIN:VCALENDAR")
	line("VERSION:2.0")
	line("PRODID:-//OpenTodo//People//EN")
	line("BEGIN:VEVENT")
	line("UID:" + m.UID)
	line("DTSTAMP:" + now.UTC().Format(utcTime))
	if m.Time == "" {
		line("DTSTART;VALUE=DATE:" + on.Format("20060102"))
		line("DTEND;VALUE=DATE:" + on.AddDate(0, 0, 1).Format("20060102"))
	} else {
		start, err := time.ParseInLocation("2006-01-02 15:04", m.Day+" "+m.Time, zone)
		if err != nil {
			return m, err
		}
		line("DTSTART:" + start.UTC().Format(utcTime))
		line("DTEND:" + start.Add(time.Duration(m.Minutes)*time.Minute).UTC().Format(utcTime))
	}
	line("SUMMARY:" + escape(m.Title))
	if m.Place != "" {
		line("LOCATION:" + escape(m.Place))
	}
	line("END:VEVENT")
	line("END:VCALENDAR")
	m.File = w.Bytes()
	return m, nil
}

const utcTime = "20060102T150405Z"

// Yearly is a day that comes round every year.
type Yearly struct {
	UID, Title string
	On         store.Date
	// Before is how many days before to say so, or negative for never.
	Before int
	URL    string
}

// Write writes a calendar of days that come round.
func Write(name string, all []Yearly, now time.Time) []byte {
	var w bytes.Buffer
	line := func(l string) { fold(&w, l) }
	line("BEGIN:VCALENDAR")
	line("VERSION:2.0")
	line("PRODID:-//OpenTodo//People//EN")
	line("X-WR-CALNAME:" + escape(name))
	line("REFRESH-INTERVAL;VALUE=DURATION:PT12H")
	for _, y := range all {
		year := y.On.Year
		if year == 0 {
			year = now.Year() - 1
		}
		on := strings.ReplaceAll(day.In(year, y.On.Month, y.On.Day), "-", "")
		rule := "FREQ=YEARLY"
		if y.On.Month == 2 && y.On.Day == 29 {
			// Every year has a last day of February.
			on, rule = strings.ReplaceAll(day.In(2024, 2, 29), "-", ""), "FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=-1"
		}
		line("BEGIN:VEVENT")
		line("UID:" + escape(y.UID))
		line("DTSTAMP:" + now.UTC().Format(utcTime))
		line("DTSTART;VALUE=DATE:" + on)
		line("RRULE:" + rule)
		line("TRANSP:TRANSPARENT")
		line("SUMMARY:" + escape(y.Title))
		if y.URL != "" {
			line("URL:" + y.URL)
		}
		if y.Before >= 0 {
			line("BEGIN:VALARM")
			line("ACTION:DISPLAY")
			line("DESCRIPTION:" + escape(y.Title))
			line(fmt.Sprintf("TRIGGER:%s", trigger(y.Before)))
			line("END:VALARM")
		}
		line("END:VEVENT")
	}
	line("END:VCALENDAR")
	return w.Bytes()
}

// trigger is nine in the morning, some days before.
func trigger(before int) string {
	if before == 0 {
		return "PT9H"
	}
	return fmt.Sprintf("-P%dDT15H", before-1)
}
