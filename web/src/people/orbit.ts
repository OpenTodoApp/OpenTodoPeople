import type { Person } from '../api'
import { between } from '../app/day'

// Where each person is on the orbit. The ring says how often the owner would like to be in touch; the distance from it,
// how long it has been: someone just met is on their ring, and drifts outwards as time passes. Nobody is ever late:
// far is only far.

export type Ring = { id: 'close' | 'months' | 'season' | 'year'; most: number; radius: number }

/** The rings, from the middle, by the rhythm of who is on them. The picture is 1000 wide, with the owner at 500, 500. */
export const RINGS: Ring[] = [
  { id: 'close', most: 14, radius: 145 },
  { id: 'months', most: 45, radius: 245 },
  { id: 'season', most: 120, radius: 345 },
  { id: 'year', most: Infinity, radius: 445 },
]

/** How far out of their ring one can drift: not as far as the next. */
const DRIFT = 58
const FACE = 72

/** Half of the room for a ring's name, as an angle. */
const GAP = (radius: number) => 110 / radius

/** On the picture: `size` is 1, less on a ring with many people, so that no face covers another. */
export type Star = { person: Person; ring: Ring['id']; x: number; y: number; away: number; size: number }

/** How long it has been, against how often: 0 just now, 1 as long as the rhythm, never more than 2. */
export function away(p: Person, today: string): number {
  const since = between((p.last ?? p.created).slice(0, 10), today)
  return Math.min(2, Math.max(0, since / p.every))
}

/** Everyone with a rhythm. */
export const orbiting = (people: Person[]) => people.filter((p) => p.every > 0 && !p.archived && !p.diedOn)

/** The most faces on a ring: with more, they would be under half their size and none could be told from another. */
export const most = (radius: number) =>
  Math.floor(((2 * Math.PI - 2 * GAP(radius)) * (radius - DRIFT / 3)) / (FACE / 2))

/** Those with a star first, then who was heard last. */
const nearest = (a: Person, b: Person) =>
  Number(b.starred) - Number(a.starred) || (b.last ?? '').localeCompare(a.last ?? '') || a.id - b.id

/** Everyone with a rhythm on their ring, spread around it so that no face covers another. The same people are always
 * in the same places: they are ordered by their circle, then by their name. A ring that is full has the nearest. */
export function orbit(people: Person[], today: string): Star[] {
  const on = orbiting(people)
  return RINGS.flatMap((ring, r) => {
    const here = on
      .filter((p) => p.every <= ring.most && p.every > (RINGS[r - 1]?.most ?? 0))
      .sort(nearest)
      .slice(0, most(ring.radius))
      .sort((a, b) => (a.circles[0] ?? Infinity) - (b.circles[0] ?? Infinity) || a.name.localeCompare(b.name))
    const room = Math.floor((2 * Math.PI * ring.radius) / FACE)
    // The bottom of every ring is left to its name.
    const free = 2 * Math.PI - 2 * GAP(ring.radius)
    const step = here.length > room ? free / here.length : free / Math.max(here.length, Math.min(room, 4))
    const size = Math.min(1, (step * (ring.radius - DRIFT / 3)) / FACE)
    return here.map((person, i) => {
      const far = away(person, today)
      const radius = ring.radius + (Math.max(0, far - 0.5) / 1.5) * DRIFT - DRIFT / 3
      const angle =
        Math.PI / 2 + GAP(ring.radius) + ((i + 0.5 + r * 0.27) % Math.max(here.length, Math.min(room, 4))) * step
      return {
        person,
        ring: ring.id,
        away: far,
        size,
        x: 500 + radius * Math.cos(angle),
        y: 500 + radius * Math.sin(angle),
      }
    })
  })
}
