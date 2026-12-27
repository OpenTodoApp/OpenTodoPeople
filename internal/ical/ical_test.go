package ical

import (
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

func TestRead(t *testing.T) {
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	ev := func(l ...string) string { return "BEGIN:VEVENT\r\n" + strings.Join(l, "\r\n") + "\r\nEND:VEVENT\r\n" }
	file := "BEGIN:VCALENDAR\r\nX-WR-CALNAME:Mine\\, yes\r\n" +
		ev("UID:one", "SUMMARY:Lunch with Ma", " rta", "DTSTART:20261226T120000Z", "LOCATION:Da Gino\\, Torino", "ATTENDEE;CN=\"L: R\":mailto:Luca@Example.com") +
		ev("UID:day", "SUMMARY:Holiday", "DTSTART;VALUE=DATE:20261225") +
		ev("UID:week", "SUMMARY:Swim", "DTSTART;TZID=America/New_York:20261201T130000", "RRULE:FREQ=WEEKLY;BYDAY=TU,TH", "EXDATE;TZID=America/New_York:20261224T130000", "BEGIN:VALARM", "SUMMARY:no", "END:VALARM") +
		ev("UID:week", "SUMMARY:Swim late", "RECURRENCE-ID;TZID=America/New_York:20261222T130000", "DTSTART;TZID=America/New_York:20261223T150000") +
		ev("UID:month", "SUMMARY:Book club", "DTSTART:20250131T190000Z", "RRULE:FREQ=MONTHLY;BYDAY=-1SA") +
		ev("UID:year", "SUMMARY:Wedding", "DTSTART;VALUE=DATE:20101224", "RRULE:FREQ=YEARLY") +
		ev("UID:ended", "SUMMARY:Old", "DTSTART:20260101T100000Z", "RRULE:FREQ=DAILY;COUNT=5") +
		ev("UID:until", "SUMMARY:Old too", "DTSTART:20260101T100000Z", "RRULE:FREQ=DAILY;UNTIL=20261221T000000Z") +
		ev("UID:secret", "SUMMARY:Secret", "CLASS:PRIVATE", "DTSTART:20261226T120000Z") +
		ev("UID:gone", "SUMMARY:Gone", "STATUS:CANCELLED", "DTSTART:20261226T120000Z") + "END:VCALENDAR\r\n"
	all, err := Read([]byte(file), "2026-12-20", "2026-12-27", rome)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range all {
		got = append(got, e.Day+" "+e.Time+" "+e.Title)
	}
	want := "2026-12-26 13:00 Lunch with Marta|2026-12-25  Holiday|2026-12-23 21:00 Swim late|2026-12-26 20:00 Book club|2026-12-24  Wedding|2026-12-20 11:00 Old too|2026-12-21 11:00 Old too"
	if strings.Join(got, "|") != want {
		t.Errorf("got  %s\nwant %s", strings.Join(got, "|"), want)
	}
	if all[0].Place != "Da Gino, Torino" || len(all[0].Emails) != 1 || all[0].Emails[0] != "luca@example.com" || Name([]byte(file)) != "Mine, yes" {
		t.Errorf("%+v", all[0])
	}
	if _, err := Read([]byte("<html>"), "2026-12-20", "2026-12-27", rome); err == nil {
		t.Error("read a page")
	}
}

func TestWriteIsReadBack(t *testing.T) {
	now := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	out := Write("People", []Yearly{
		{UID: "1", Title: "Marta’s birthday, " + strings.Repeat("è", 60), On: store.Date{Month: 4, Day: 12, Year: 1986}, Before: 7},
		{UID: "2", Title: "Leap", On: store.Date{Month: 2, Day: 29}, Before: -1},
	}, now)
	for l := range strings.SplitSeq(string(out), "\r\n") {
		if len(l) > 75 {
			t.Errorf("a line of %d", len(l))
		}
	}
	all, err := Read(out, "2027-01-01", "2027-12-31", time.UTC)
	if err != nil || len(all) == 0 || all[0].Day != "2027-04-12" || !strings.Contains(string(out), "TRIGGER:-P6DT15H") {
		t.Fatalf("%+v %v\n%s", all, err, out)
	}
}
