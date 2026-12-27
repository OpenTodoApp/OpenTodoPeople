import { describe, expect, it } from 'vitest'
import { someone, TODAY } from '../app/testServer'
import { away, most, orbit, RINGS } from './orbit'

const many = (n: number, every: number) =>
  Array.from({ length: n }, (_, i) => someone(i + 1, `P${String(i).padStart(2, '0')}`, { every, last: TODAY }))

describe('the orbit', () => {
  it('has who has a rhythm, on the ring of that rhythm', () => {
    const stars = orbit(
      [
        someone(1, 'Weekly', { every: 7 }),
        someone(2, 'Monthly', { every: 30 }),
        someone(3, 'Yearly', { every: 365 }),
        someone(4, 'No rhythm'),
        someone(5, 'Archived', { every: 7, archived: true }),
        someone(6, 'Died', { every: 7, diedOn: '2025' }),
      ],
      TODAY,
    )
    expect(stars.map((s) => [s.person.id, s.ring])).toEqual([
      [1, 'close'],
      [2, 'months'],
      [3, 'year'],
    ])
  })

  it('moves outwards as time passes, and never as far as the next ring', () => {
    const at = (last: string) => {
      const [s] = orbit([someone(1, 'A', { every: 14, last })], TODAY)
      return Math.hypot(s.x - 500, s.y - 500)
    }
    expect(at('2026-12-01')).toBeGreaterThan(at(TODAY))
    expect(at('2010-01-01')).toBeLessThan(RINGS[1].radius - 36)
    expect(away(someone(1, 'A', { every: 14, last: '2026-12-13' }), TODAY)).toBe(1)
  })

  it('covers nobody, stays in the picture and leaves the bottom to the names of the rings', () => {
    for (const every of [7, 30, 90, 365])
      for (const n of [1, 2, 5, 10, 40]) {
        const stars = orbit(many(n, every), TODAY)
        for (const [i, a] of stars.entries()) {
          for (const b of stars.slice(i + 1)) expect(Math.hypot(a.x - b.x, a.y - b.y)).toBeGreaterThan(67 * a.size)
          expect(Math.min(a.x, a.y, 1000 - a.x, 1000 - a.y)).toBeGreaterThan(30)
          expect(a.y > 500 && Math.abs(a.x - 500) < 60).toBe(false)
        }
      }
  })

  it('shows the nearest when a ring is full, those with a star before all', () => {
    const all = many(200, 30).map((p, i) => ({ ...p, last: i < 100 ? '2020-01-01' : TODAY, starred: i === 0 }))
    const ids = orbit(all, TODAY).map((s) => s.person.id)
    expect(ids).toHaveLength(most(RINGS[1].radius))
    expect(ids).toContain(1)
    expect(ids.filter((id) => id > 1 && id <= 100)).toEqual([])
  })

  it('is the same picture for the same people, whatever order they come in', () => {
    const all = many(6, 30)
    expect(orbit([...all].reverse(), TODAY)).toEqual(orbit(all, TODAY))
  })
})
