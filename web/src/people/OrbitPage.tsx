import { useMemo, useState } from 'react'
import { api, photoOf } from '../api'
import { near, rhythm } from '../app/day'
import { Empty, Page } from '../app/Page'
import { useLoad } from '../app/data'
import { go, say } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Icon, Select } from '../ui'
import { initials } from '../ui/Face'
import { Avatar } from './Avatar'
import { Rows } from './Rows'
import { away, orbit, orbiting, RINGS, type Star } from './orbit'

/** Everyone the owner likes to be in touch with, around them: near those they hear often, and further out the longer
 * it has been. Beside it, the same people as a list, the furthest first. */
export function OrbitPage({ query, onMenu }: { query: URLSearchParams; onMenu: () => void }) {
  const { words, people, circles, ready, today, me } = useApp()
  const circle = Number(query.get('circle')) || 0
  const all = useMemo(() => orbiting(people.filter((p) => !circle || p.circles.includes(circle))), [people, circle])
  const stars = useMemo(() => orbit(all, today), [all, today])
  const [near1, setNear] = useState<number>()
  const shown = stars.find((s) => s.person.id === near1)
  const { data: knots } = useLoad('ties', api.ties)
  // Who knows whom: a line between two who are something to each other, clearer when one of them is looked at.
  const lines = useMemo(() => {
    const at = new Map(stars.map((s) => [s.person.id, s]))
    return (knots?.ties ?? []).flatMap(({ a, b, kind }) => {
      const [from, to] = [at.get(a), at.get(b)]
      return from && to ? [{ from, to, kind }] : []
    })
  }, [knots, stars])
  const tied = lines
    .filter((l) => l.from === shown || l.to === shown)
    .map((l) => (l.from === shown ? l.to : l.from).person.name)
  const furthest = useMemo(
    () =>
      all.map((p) => ({ p, far: away(p, today) })).sort((a, b) => b.far - a.far || a.p.name.localeCompare(b.p.name)),
    [all, today],
  )
  return (
    <Page
      title={words.nav.orbit}
      help="orbit"
      onMenu={onMenu}
      wide
      actions={
        circles.length > 0 && (
          <Select
            aria-label={words.nav.circles}
            className="w-auto!"
            value={circle}
            onChange={(e) => say(e.target.value === '0' ? '/orbit' : `/orbit?circle=${e.target.value}`)}
          >
            <option value={0}>{words.people.all}</option>
            {circles.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </Select>
        )
      }
    >
      {ready && !stars.length ? (
        <Empty
          icon={<Icon name="orbit" size="md" />}
          title={words.orbit.none}
          line={words.orbit.noneLine}
          action={<Button onClick={() => go('/circles')}>{words.nav.circles}</Button>}
        />
      ) : (
        <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-8 lg:grid-cols-[minmax(0,1fr)_17rem]">
          <figure className="mx-auto w-full max-w-[44rem]">
            <svg
              viewBox="0 0 1000 1000"
              className="block w-full select-none max-sm:-mx-3 max-sm:w-[calc(100%+1.5rem)]"
              role="group"
              aria-label={words.orbit.picture(stars.length)}
            >
              {RINGS.map((r) => (
                <g key={r.id}>
                  <circle
                    cx="500"
                    cy="500"
                    r={r.radius}
                    fill="none"
                    stroke="var(--ot-line-strong)"
                    strokeWidth="1.5"
                    opacity={r.id === 'close' ? 0.7 : 0.55}
                    strokeDasharray={r.id === 'close' ? undefined : '6 9'}
                    strokeLinecap="round"
                  />
                </g>
              ))}
              {lines.map(({ from, to, kind }) => {
                const on = shown && (from === shown || to === shown)
                return (
                  <line
                    key={`${from.person.id}-${to.person.id}-${kind}`}
                    x1={from.x}
                    y1={from.y}
                    x2={to.x}
                    y2={to.y}
                    stroke={on ? 'var(--ot-accent)' : 'var(--ot-line-strong)'}
                    strokeWidth={on ? 3 : 1.5}
                    opacity={on ? 0.9 : shown ? 0.25 : 0.6}
                  />
                )
              })}
              <circle cx="500" cy="500" r="46" fill="var(--ot-accent)" />
              <text
                x="500"
                y="500"
                dy="0.36em"
                textAnchor="middle"
                fontSize="30"
                fontWeight="600"
                fill="var(--ot-on-accent)"
              >
                {initials(me.name || me.email)}
              </text>
              {RINGS.filter((r) => stars.some((s) => s.ring === r.id)).map((r) => (
                <text
                  key={r.id}
                  x="500"
                  y={500 + r.radius + 7}
                  textAnchor="middle"
                  fontSize="20"
                  fill="var(--ot-muted)"
                  stroke="var(--ot-canvas)"
                  strokeWidth="10"
                  paintOrder="stroke"
                  strokeLinejoin="round"
                >
                  {words.orbit.rings[r.id]}
                </text>
              ))}
              {stars.map((s) => (
                <Face key={s.person.id} star={s} on={s.person.id === near1} onNear={setNear} />
              ))}
            </svg>
            <figcaption aria-live="polite" className="mt-2 min-h-11 text-center text-meta text-muted">
              {shown ? (
                <>
                  <span className="block text-body font-medium text-strong">{shown.person.name}</span>
                  {shown.person.last ? words.day.last(near(shown.person.last, today)) : words.day.never}
                  {` · ${rhythm(shown.person.every, words)}`}
                  {tied.length > 0 && <span className="block">{words.orbit.knows(tied.join(', '))}</span>}
                </>
              ) : (
                <>
                  {words.orbit.line}
                  {all.length > stars.length && (
                    <span className="block">{words.orbit.others(all.length - stars.length)}</span>
                  )}
                </>
              )}
            </figcaption>
          </figure>
          <section aria-label={words.orbit.furthest}>
            <h2 className="mb-2 px-1 text-body font-semibold text-strong">{words.orbit.furthest}</h2>
            <ul className="divide-y divide-soft overflow-hidden rounded-card border border-soft bg-surface max-lg:rounded-phone-card max-lg:border-0 lg:max-h-[38rem] lg:overflow-y-auto">
              <Rows name="orbit" of={furthest}>
                {({ p }) => (
                  <li key={p.id}>
                    <button
                      type="button"
                      onClick={() => go(`/people/${p.id}`)}
                      onPointerEnter={() => setNear(p.id)}
                      onPointerLeave={() => setNear(undefined)}
                      className="flex min-h-12 w-full cursor-pointer items-center gap-2.5 px-3 text-start hover:bg-hover"
                    >
                      <Avatar of={p} size="sm" />
                      <span className="min-w-0 flex-1 py-1.5">
                        <span className="block truncate text-body text-default">{p.name}</span>
                        <span className="block truncate text-meta text-muted">
                          {p.last ? near(p.last, today) : words.day.never}
                        </span>
                      </span>
                    </button>
                  </li>
                )}
              </Rows>
            </ul>
          </section>
        </div>
      )}
    </Page>
  )
}

/** A face on the orbit: a link in the picture, with its name under it. */
function Face({
  star: { person: p, x, y, away, size },
  on,
  onNear,
}: {
  star: Star
  on: boolean
  onNear: (id?: number) => void
}) {
  const id = `face-${p.id}`
  const first = p.nickname || p.given || p.name.split(' ')[0]
  return (
    <a
      href={`/people/${p.id}`}
      aria-label={p.name}
      onClick={(e) => {
        if (e.metaKey || e.ctrlKey || e.shiftKey) return
        e.preventDefault()
        go(`/people/${p.id}`)
      }}
      onPointerEnter={() => onNear(p.id)}
      onPointerLeave={() => onNear(undefined)}
      onFocus={() => onNear(p.id)}
      onBlur={() => onNear(undefined)}
      data-hue={p.hue}
      className="orbit-face outline-none [&:focus-visible>circle:first-child]:stroke-(--ot-focus)"
      style={{
        transform: `translate(${x}px, ${y}px) scale(${on ? 1 : size})`,
        opacity: 1 - Math.max(0, away - 1) * 0.25,
      }}
    >
      <circle
        r={on ? 38 : 34}
        fill="var(--hue-soft)"
        stroke="var(--ot-canvas)"
        strokeWidth="5"
        className="transition-[r]"
      />
      <text dy="0.36em" textAnchor="middle" fontSize="22" fontWeight="600" fill="var(--hue-text)" aria-hidden="true">
        {initials(p.name)}
      </text>
      {p.photo && (
        <>
          <clipPath id={id}>
            <circle r={on ? 36 : 32} />
          </clipPath>
          <image
            href={photoOf(p.photo)}
            x="-38"
            y="-38"
            width="76"
            height="76"
            preserveAspectRatio="xMidYMid slice"
            clipPath={`url(#${id})`}
          />
        </>
      )}
      <text
        y="57"
        textAnchor="middle"
        fontSize="19"
        fill="var(--ot-text)"
        stroke="var(--ot-canvas)"
        strokeWidth="6"
        paintOrder="stroke"
        strokeLinejoin="round"
        aria-hidden="true"
        className={size < 0.8 && !on ? 'hidden' : 'max-sm:hidden'}
      >
        {first.length > 12 ? `${first.slice(0, 11)}…` : first}
      </text>
    </a>
  )
}
