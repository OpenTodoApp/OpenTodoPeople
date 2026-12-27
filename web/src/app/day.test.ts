import { afterEach, expect, it, vi } from 'vitest'
import { between, lang, longDay, near, plus, timeThere, yearDay } from './day'

afterEach(() => {
  vi.restoreAllMocks()
  document.documentElement.lang = ''
})

const speaks = (app: string, ...device: string[]) => {
  document.documentElement.lang = app
  vi.spyOn(navigator, 'languages', 'get').mockReturnValue(device)
}

it('counts days as the calendar does, also where the clocks change', () => {
  expect(plus('2026-03-28', 2)).toBe('2026-03-30')
  expect(between('2026-03-28', '2026-03-30')).toBe(2)
  expect(between('2026-10-26', '2026-10-24')).toBe(-2)
  expect(plus('2026-12-31', 1)).toBe('2027-01-01')
})

it('writes a day as this device does, in the language of the app', () => {
  speaks('en', 'fr-FR', 'en-GB')
  expect(lang()).toBe('en-GB')
  expect(longDay('2026-12-27', '2026-12-27')).toBe('Sunday 27 December')
  expect(longDay('2025-12-27', '2026-12-27', false)).toBe('27 December 2025')
  speaks('it', 'en-GB')
  expect(lang()).toBe('it')
  expect(yearDay({ month: 2, day: 29 })).toBe('29 febbraio')
})

it('says how far a day is as people do', () => {
  speaks('en', 'en-GB')
  const said = (day: string) => near(day, '2026-12-27')
  expect(['2026-12-27', '2026-12-26', '2026-12-01', '2026-08-27', '2023-12-20', '2027-01-01'].map(said)).toEqual([
    ...['today', 'yesterday', '4 weeks ago', '4 months ago', '3 years ago', 'in 5 days'],
  ])
})

it('says the time there only where it is another one, and where the zone is one', () => {
  expect(timeThere(undefined)).toBeUndefined()
  expect(timeThere(Intl.DateTimeFormat().resolvedOptions().timeZone)).toBeUndefined()
  expect(timeThere('Not/AZone')).toBeUndefined()
  expect(timeThere('Pacific/Kiritimati')).toMatch(/\d{2}:\d{2}/)
})
