import { useEffect, useMemo, useState } from 'react'
import type { Person } from '../api'
import { near, timeThere } from '../app/day'
import { Empty, Page, Part } from '../app/Page'
import { go } from '../app/route'
import { useApp } from '../app/useApp'
import { Icon } from '../ui'
import { Avatar } from './Avatar'
import { Rows } from './Rows'

const plain = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().trim()

/** Where people are, by city, those with most of them first: who to tell when the owner goes there, and what time it is
 * for them. A list and not a map: a map would tell someone else where they live. */
export function PlacesPage({ onMenu }: { onMenu: () => void }) {
  const { words, people, ready, today } = useApp()
  const [q, setQ] = useState('')
  // The hours move while it is on the screen.
  const [, tick] = useState(0)
  useEffect(() => {
    const t = setInterval(() => tick((n) => n + 1), 30_000)
    return () => clearInterval(t)
  }, [])
  const places = useMemo(() => {
    const by = new Map<string, { name: string; people: Person[] }>()
    for (const p of people) {
      if (p.archived || p.diedOn || !p.place) continue
      const key = plain(p.place)
      const at = by.get(key) ?? { name: p.place, people: [] }
      at.people.push(p)
      by.set(key, at)
    }
    return [...by.entries()].sort(([, a], [, b]) => b.people.length - a.people.length || a.name.localeCompare(b.name))
  }, [people])
  const shown = places.filter(([key]) => key.includes(plain(q)))
  return (
    <Page title={words.nav.places} help="places" onMenu={onMenu}>
      {ready && !places.length ? (
        <Empty icon={<Icon name="map-pin" size="md" />} title={words.places.none} line={words.places.noneLine} />
      ) : (
        <>
          {places.length > 5 && (
            <label className="relative mb-6 block">
              <span className="sr-only">{words.places.find}</span>
              <Icon
                name="search"
                className="pointer-events-none absolute start-3 top-1/2 -translate-y-1/2 text-faint"
              />
              <input
                type="search"
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder={words.places.find}
                className="ui-input ps-9 max-lg:min-h-11 max-lg:rounded-full"
              />
            </label>
          )}
          {shown.map(([key, { name, people: who }]) => {
            const time = timeThere(who.find((p) => p.timezone)?.timezone)
            return (
              <Part
                key={key}
                title={name}
                count={who.length > 1 ? who.length : undefined}
                action={
                  time && (
                    <span className="flex items-center gap-1.5 text-meta text-muted tabular-nums">
                      <Icon name="clock" size="xs" /> {time}
                    </span>
                  )
                }
              >
                <ul className="divide-y divide-soft">
                  <Rows name={`place ${key}`} of={who}>
                    {(p) => (
                      <li key={p.id}>
                        <button
                          type="button"
                          onClick={() => go(`/people/${p.id}`)}
                          className="flex min-h-13 w-full cursor-pointer items-center gap-3 px-4 py-2 text-start hover:bg-hover"
                        >
                          <Avatar of={p} />
                          <span className="min-w-0 flex-1">
                            <span className="block truncate text-body text-strong">{p.name}</span>
                            {p.work && <span className="block truncate text-meta text-muted">{p.work}</span>}
                          </span>
                          {p.last && <span className="shrink-0 text-meta text-muted">{near(p.last, today)}</span>}
                        </button>
                      </li>
                    )}
                  </Rows>
                </ul>
              </Part>
            )
          })}
          {!shown.length && q && <p className="py-14 text-center text-body text-muted">{words.noResults}</p>}
        </>
      )}
    </Page>
  )
}
