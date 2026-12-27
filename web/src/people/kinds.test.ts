import { expect, it } from 'vitest'
import { out, reach, talk } from './kinds'

const way = (kind: string, value: string) => reach({ kind, value })

it('opens each way to reach someone in the app that does it', () => {
  expect(way('phone', '+39 02 (12) 34')).toBe('tel:+39021234')
  expect(way('email', 'marta@example.com')).toBe('mailto:marta@example.com')
  expect(way('whatsapp', '+39 333 1234567')).toBe('https://wa.me/393331234567')
  expect(way('telegram', '@marta')).toBe('https://t.me/marta')
  expect(way('mastodon', '@marta@social.example')).toBe('https://social.example/@marta')
  expect(way('link', 'example.com/marta')).toBe('https://example.com/marta')
})

it('gives no address to what is not one, and never one that runs', () => {
  expect(way('link', 'javascript:alert(1)')).toBeUndefined()
  expect(way('signal', 'marta.01')).toBeUndefined()
  expect(way('mastodon', 'marta')).toBeUndefined()
  expect(way('email', 'a?bcc=b@example.com')).toBe('mailto:a%3Fbcc%3Db@example.com')
  expect(way('instagram', '../evil')).toBe('https://www.instagram.com/..%2Fevil')
  expect(way('something', 'x')).toBeUndefined()
})

it('proposes to talk where one can, the quickest way first', () => {
  const ways = [
    { kind: 'email', value: 'a@b.c' },
    { kind: 'address', value: 'Rome' },
    { kind: 'signal', value: 'no number' },
    { kind: 'phone', value: '123' },
  ]
  expect(talk(ways).map((t) => t.moment)).toEqual(['call', 'email'])
  expect(out('tel:1')).toEqual({ href: 'tel:1' })
  expect(out('https://x.test')).toMatchObject({ rel: 'noopener noreferrer' })
})
