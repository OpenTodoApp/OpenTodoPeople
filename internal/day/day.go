// Package day reckons with days written as text: 2026-12-27, and 2019-06 or 2019 where only that much is known.
package day

import (
	"regexp"
	"strconv"
	"time"
)

const layout = "2006-01-02"

// Of is the day of a moment in time, in its zone.
func Of(t time.Time) string { return t.Format(layout) }

// Valid says whether s is a whole day.
func Valid(s string) bool { _, err := time.Parse(layout, s); return err == nil }

var partly = regexp.MustCompile(`^\d{4}(-\d{2})?$`)

// Partial says whether s is a day, a month or a year.
func Partial(s string) bool {
	if partly.MatchString(s) {
		return Valid((s + "-01-01")[:10])
	}
	return Valid(s)
}

func parse(s string) time.Time { t, _ := time.Parse(layout, s); return t }

// Add moves a day by n days.
func Add(s string, n int) string { return Of(parse(s).AddDate(0, 0, n)) }

// Between counts the days from a to b; negative when b comes first.
func Between(a, b string) int { return int(parse(b).Sub(parse(a)).Hours() / 24) }

// Weekday is a day's.
func Weekday(s string) time.Weekday { return parse(s).Weekday() }

// Next is the first time from today on that a month and a day come round. The 29th of February is kept on the 28th in
// the other years.
func Next(month, d int, today string) string {
	year := parse(today).Year()
	for {
		if on := In(year, month, d); on >= today {
			return on
		}
		year++
	}
}

// In is that month and day in a year.
func In(year, month, d int) string {
	if month == 2 && d == 29 && time.Date(year, 3, 0, 0, 0, 0, 0, time.UTC).Day() == 28 {
		d = 28
	}
	return Of(time.Date(year, time.Month(month), d, 0, 0, 0, 0, time.UTC))
}

// Exists says whether a year has that month and day; with no year, whether any has.
func Exists(year, month, d int) bool {
	if year == 0 {
		year = 2024
	}
	t := time.Date(year, time.Month(month), d, 0, 0, 0, 0, time.UTC)
	return year > 0 && year < 10000 && int(t.Month()) == month && t.Day() == d
}

// Year is a day's, a month's or a year's.
func Year(s string) int {
	if len(s) < 4 {
		return 0
	}
	y, _ := strconv.Atoi(s[:4])
	return y
}
