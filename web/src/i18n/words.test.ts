import { describe, expect, it as test } from 'vitest'
import { en, it, wordsFor } from './words'

/** What a word that needs something says: some want a number first, some a name. */
type Said = (...a: unknown[]) => string
const said = (v: Said) => {
  try {
    return v(2, 'x', 2)
  } catch {
    return v('x', 'x', 2)
  }
}

describe('words', () => {
  test('every language has every word, and none is empty', () => {
    expect(Object.keys(it).sort()).toEqual(Object.keys(en).sort())
    const check = (v: unknown): void => {
      if (typeof v === 'function') return check(said(v as Said))
      if (typeof v === 'string') return void expect(v.trim()).not.toBe('')
      for (const x of Object.values(v as object)) check(x)
    }
    for (const w of [en, it]) check(w)
  })
  test('how many people is said right for one and many', () => {
    expect([en.people.count(1), en.people.count(12)]).toEqual(['1 person', '12 people'])
    expect([it.people.count(1), it.people.count(12)]).toEqual(['1 persona', '12 persone'])
  })
  test('the first language the device speaks wins', () => {
    expect(wordsFor(['it-IT', 'en'])).toBe(it)
    expect(wordsFor(['de', 'en-GB'])).toBe(en)
    expect(wordsFor(['fr'])).toBe(en)
  })
})
