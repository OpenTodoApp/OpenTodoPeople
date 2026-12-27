import type { Day } from '../api'
import type { Words } from '../i18n/words'

// Days as people say them. A day is written 2026-12-27 and has no time zone: it is read as one of this device.

/** The app's language, as this device writes it: English is not the same day in London and in New York. */
export function lang(): string {
  const app = document.documentElement.lang || 'en'
  return (typeof navigator === 'undefined' ? [] : navigator.languages).find((l) => l.startsWith(app)) ?? app
}

export function dateOf(day: Day): Date {
  const [y, m, d] = day.slice(0, 10).split('-').map(Number)
  return new Date(y, m - 1, d)
}

export const dayOf = (d: Date): Day =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`

export function plus(day: Day, days: number): Day {
  const d = dateOf(day)
  d.setDate(d.getDate() + days)
  return dayOf(d)
}

/** How many days from one day to another; less than none when it is before. */
export const between = (from: Day, to: Day) => Math.round((dateOf(to).getTime() - dateOf(from).getTime()) / 86_400_000)

const capital = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)

/** Sunday 27 December, with the year when it is another one. */
export function longDay(day: Day, today: Day, weekday = true): string {
  return dateOf(day).toLocaleDateString(lang(), {
    ...(weekday && { weekday: 'long' }),
    day: 'numeric',
    month: 'long',
    ...(day.slice(0, 4) !== today.slice(0, 4) && { year: 'numeric' }),
  })
}

export const title = (day: Day, today: Day) => capital(longDay(day, today))

/** 27 Dec, or 27 Dec 2025. */
export const shortDay = (day: Day, today: Day) =>
  dateOf(day).toLocaleDateString(lang(), {
    day: 'numeric',
    month: 'short',
    ...(day.slice(0, 4) !== today.slice(0, 4) && { year: 'numeric' }),
  })

/** A day of which perhaps only the month or the year is known: 2019, June 2019, 27 Dec. */
export const said = (day: Day, today: Day) => (day.length === 10 ? shortDay(day, today) : monthOf(day))

/** December 2026; or 2026, when that is all there is. */
export function monthOf(day: Day): string {
  const [y, m] = day.split('-').map(Number)
  return m ? capital(new Date(y, m - 1, 1).toLocaleDateString(lang(), { month: 'long', year: 'numeric' })) : String(y)
}

/** Near a day by its name, then in days, weeks, months and years: "yesterday", "3 weeks ago", "in 5 days". */
export function near(day: Day, today: Day): string {
  const n = between(today, day)
  const f = new Intl.RelativeTimeFormat(lang(), { numeric: 'auto' })
  const far = Math.abs(n)
  if (far < 14) return f.format(n, 'day')
  if (far < 60) return f.format(Math.round(n / 7), 'week')
  if (far < 730) return f.format(Math.round(n / 30.44), 'month')
  return f.format(Math.round(n / 365.25), 'year')
}

/** "In 5 days", at the start of a sentence. */
export const Near = (day: Day, today: Day) => capital(near(day, today))

/** A day of the year: 12 April, with its year when it is known. */
export function yearDay(d: { month: number; day: number; year?: number }): string {
  return new Date(d.year || 2024, d.month - 1, d.day).toLocaleDateString(lang(), {
    day: 'numeric',
    month: 'long',
    ...(d.year && { year: 'numeric' }),
  })
}

/** The rhythms a person chooses from, in days. */
export const RHYTHMS = [7, 14, 30, 60, 90, 180, 365]

/** "Every month"; a number of days with no name is said as it is. */
export const rhythm = (days: number, words: Words) => words.rhythms[days] ?? words.everyDays(days)

/** The time there now, when it is not the same as here. */
export function timeThere(zone: string | undefined): string | undefined {
  if (!zone) return
  try {
    const at = (timeZone?: string) =>
      new Date().toLocaleTimeString(lang(), { hour: '2-digit', minute: '2-digit', timeZone })
    const there = at(zone)
    return there === at() ? undefined : there
  } catch {
    return // a zone this browser does not know
  }
}
