import { useEffect, useMemo, useState } from 'react'
import { api, type Person, type Sort } from '../api'
import { near } from '../app/day'
import { useLoad } from '../app/data'
import { Empty, Page } from '../app/Page'
import { go, say } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Icon, Select } from '../ui'
import { Avatar } from './Avatar'
import { Rows } from './Rows'

const plain = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
const names = new Intl.Collator()
const family = (p: Person) => p.family || p.name.split(' ').at(-1) || p.name

/** The filters that are not circles: what the search calls them. */
const FILTERS = ['starred', 'due', 'loose', 'archived'] as const

export function PeoplePage({ query, onMenu }: { query: URLSearchParams; onMenu: () => void }) {
  const { words, people, ready, circles, choices, act, open } = useApp()
  const circle = Number(query.get('circle')) || 0
  const only = FILTERS.find((f) => f === query.get('only'))
  const [q, setQ] = useState(query.get('q') ?? '')
  const [picked, setPicked] = useState<Set<number> | null>(null)
  // A name is found here, at once; anything written like a filter is asked to the server, which knows them all.
  const filtered = /\S:\S/.test(q)
  const ask = [only && `is:${only}`, filtered && q].filter(Boolean).join(' ')
  const { data: found, failed } = useLoad(ask ? `people ${ask}` : '', () => api.people(ask))
  const sort = choices?.sort ?? 'name'

  useEffect(() => {
    const p = new URLSearchParams()
    if (circle) p.set('circle', String(circle))
    if (only) p.set('only', only)
    if (q) p.set('q', q)
    const path = `/people${p.size ? `?${p}` : ''}`
    if (path !== location.pathname + location.search) say(path)
  }, [q, circle, only])

  // Everyone in order, with what a word is looked for in: once, and not at every letter.
  const everyone = useMemo(() => {
    const from = ask ? (found?.people ?? []) : people.filter((p) => !p.archived)
    const by: Record<Sort, (a: Person, b: Person) => number> = {
      name: (a, b) => names.compare(a.name, b.name),
      family: (a, b) => names.compare(family(a), family(b)) || names.compare(a.name, b.name),
      last: (a, b) => (b.last ?? '').localeCompare(a.last ?? '') || names.compare(a.name, b.name),
      added: (a, b) => b.created.localeCompare(a.created),
    }
    return [...from]
      .sort(by[sort])
      .map((p) => ({ p, text: plain([p.name, p.nickname, p.work, p.place, ...p.interests].join('\n')) }))
  }, [ask, found, people, sort])
  const list = useMemo(() => {
    const words = filtered ? [] : plain(q).split(/\s+/).filter(Boolean)
    return everyone
      .filter(({ p, text }) => (!circle || p.circles.includes(circle)) && words.every((w) => text.includes(w)))
      .map(({ p }) => p)
  }, [everyone, q, circle, filtered])

  const to = (change: { circle?: number; only?: string }) => {
    const p = new URLSearchParams()
    if (change.circle) p.set('circle', String(change.circle))
    if (change.only) p.set('only', change.only)
    if (q) p.set('q', q)
    say(`/people${p.size ? `?${p}` : ''}`)
  }
  const many = async (m: Omit<Parameters<typeof api.many>[0], 'people'>, said: string) => {
    if (await act(api.many({ people: [...picked!], ...m }), said)) setPicked(null)
  }
  const chip = (label: string, on: boolean, onClick: () => void, hue?: string) => (
    <button
      key={label}
      type="button"
      aria-pressed={on}
      data-hue={hue}
      onClick={onClick}
      className={`inline-flex min-h-8 shrink-0 cursor-pointer items-center gap-1.5 rounded-full border px-3 text-meta max-lg:min-h-10 ${on ? (hue ? 'border-transparent bg-hue-soft font-medium text-hue' : 'border-transparent bg-accent-soft font-medium text-on-accent-soft') : 'border-default bg-surface text-muted hover:text-default'}`}
    >
      {hue && <span className="size-2 rounded-full bg-hue-solid" />}
      {label}
    </button>
  )

  return (
    <Page
      title={words.nav.people}
      help="people"
      onMenu={onMenu}
      actions={
        <>
          {people.length > 0 && (
            <Button variant="ghost" aria-pressed={!!picked} onClick={() => setPicked(picked ? null : new Set())}>
              {picked ? words.cancel : words.people.select}
            </Button>
          )}
          <Button variant="primary" onClick={() => open({ kind: 'person', circle: circle || undefined })}>
            <Icon name="user-plus" size="xs" />
            <span className="max-sm:sr-only">{words.people.add}</span>
            <span aria-hidden="true" className="sm:hidden">
              {words.add}
            </span>
          </Button>
        </>
      }
    >
      {ready && !people.length ? (
        <Empty
          icon={<Icon name="users-round" size="md" />}
          title={words.people.none}
          line={words.people.noneLine}
          action={
            <Button onClick={() => go('/settings/data')}>
              <Icon name="upload" size="xs" /> {words.welcome.import}
            </Button>
          }
        />
      ) : (
        <>
          <div className="flex items-center gap-2">
            <label className="relative min-w-0 flex-1">
              <span className="sr-only">{words.people.find}</span>
              <Icon
                name="search"
                className="pointer-events-none absolute start-3 top-1/2 -translate-y-1/2 text-faint"
              />
              <input
                type="search"
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder={words.people.find}
                className="ui-input ps-9 max-lg:min-h-11 max-lg:rounded-full"
              />
            </label>
            <Select
              aria-label={words.people.sort}
              className="w-auto! shrink-0 max-sm:max-w-32"
              value={sort}
              onChange={(e) => void act(api.choose({ sort: e.target.value as Sort }))}
            >
              {(['name', 'family', 'last', 'added'] as const).map((s) => (
                <option key={s} value={s}>
                  {words.people.sorts[s]}
                </option>
              ))}
            </Select>
          </div>
          <div
            role="group"
            aria-label={words.people.filters}
            className="-mx-4 my-3 flex gap-1.5 overflow-x-auto px-4 py-1 [scrollbar-width:none] lg:mx-0 lg:flex-wrap lg:px-0"
          >
            {chip(words.people.all, !circle && !only, () => to({}))}
            {FILTERS.map((f) => chip(words.people.only[f], only === f, () => to(only === f ? {} : { only: f })))}
            {circles.map((c) =>
              chip(c.name, circle === c.id, () => to(circle === c.id ? {} : { circle: c.id }), c.hue),
            )}
          </div>
          {only === 'loose' && list.length > 0 && (
            <div className="mb-3 flex flex-wrap items-center justify-between gap-3 px-1">
              <p className="min-w-0 flex-1 basis-60 text-body text-muted">{words.closeness.line}</p>
              <Button onClick={() => go('/close')}>{words.closeness.start}</Button>
            </div>
          )}
          {list.length > 0 ? (
            <ul className="divide-y divide-soft overflow-hidden rounded-card border border-soft bg-surface max-lg:rounded-phone-card max-lg:border-0">
              <Rows name="people" of={list}>
                {(p) => (
                  <PersonRow
                    key={p.id}
                    person={p}
                    picked={picked?.has(p.id)}
                    onPick={
                      picked
                        ? () => {
                            const next = new Set(picked)
                            if (!next.delete(p.id)) next.add(p.id)
                            setPicked(next)
                          }
                        : undefined
                    }
                  />
                )}
              </Rows>
            </ul>
          ) : (
            (found || failed || !ask) &&
            ready && (
              <div className="py-14 text-center text-body text-muted">
                <p>{failed ? words.offline : words.noResults}</p>
                {q.trim() && !filtered && (
                  <Button className="mt-4" onClick={() => open({ kind: 'person', name: q.trim() })}>
                    <Icon name="user-plus" size="xs" /> {words.people.addNamed(q.trim())}
                  </Button>
                )}
              </div>
            )
          )}
          {list.length > 0 && (
            <p className="mt-4 text-center text-meta text-faint">{words.people.count(list.length)}</p>
          )}
        </>
      )}
      {picked && (
        <div
          className="sticky bottom-4 z-bar mt-4 flex flex-wrap items-center gap-2 rounded-surface border border-default bg-pop p-2 ps-4 shadow-3 max-lg:bottom-28"
          data-holds-notice
        >
          <span className="me-auto text-body text-default">{words.people.picked(picked.size)}</span>
          <Select
            aria-label={words.people.toCircle}
            className="w-auto!"
            disabled={!picked.size}
            value=""
            onChange={(e) => {
              const c = circles.find((x) => x.id === Number(e.target.value))
              if (c) void many({ addCircle: c.id }, words.people.inCircle(c.name))
            }}
          >
            <option value="">{words.people.toCircle}</option>
            {circles.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </Select>
          <Button
            disabled={!picked.size}
            onClick={() =>
              void many(
                { archived: only !== 'archived' },
                only === 'archived' ? words.person.back : words.person.archived,
              )
            }
          >
            {only === 'archived' ? words.person.unarchive : words.person.archive}
          </Button>
          <Button
            variant="danger"
            disabled={!picked.size}
            onClick={() => void many({ delete: true }, words.people.removed(picked.size))}
          >
            {words.remove}
          </Button>
        </div>
      )}
    </Page>
  )
}

/** Someone in the list; while several are being chosen, a box to tick. */
function PersonRow({ person: p, picked, onPick }: { person: Person; picked?: boolean; onPick?: () => void }) {
  const { words, circles, today } = useApp()
  const line = [[p.role, p.work].filter(Boolean).join(', '), p.place].filter(Boolean).join(' · ')
  return (
    <li>
      <button
        type="button"
        role={onPick && 'checkbox'}
        aria-checked={onPick && !!picked}
        onClick={onPick ?? (() => go(`/people/${p.id}`))}
        className={`flex min-h-14 w-full cursor-pointer items-center gap-3 px-4 py-2 text-start hover:bg-hover focus-visible:-outline-offset-2 ${picked ? 'bg-selected-row' : ''}`}
      >
        {onPick ? (
          <span
            className={`grid size-9 shrink-0 place-items-center rounded-full ${picked ? 'bg-accent text-on-accent' : 'border border-input'}`}
          >
            {picked && <Icon name="check" />}
          </span>
        ) : (
          <Avatar of={p} />
        )}
        <span className="min-w-0 flex-1">
          <span className="flex items-center gap-1.5 text-body font-medium text-strong">
            <span className="truncate">{p.name}</span>
            {p.starred && (
              <Icon name="star" size="xs" className="fill-current text-warning" label={words.people.only.starred} />
            )}
            {p.private && <Icon name="lock" size="xs" className="text-muted" label={words.private.label} />}
          </span>
          {line && <span className="block truncate text-meta text-muted">{line}</span>}
        </span>
        <span className="flex shrink-0 items-center gap-1 max-sm:hidden">
          {p.circles.map((c) => {
            const x = circles.find((y) => y.id === c)
            return x && <span key={c} data-hue={x.hue} data-tip={x.name} className="size-2 rounded-full bg-hue-solid" />
          })}
        </span>
        {p.last && <span className="shrink-0 text-end text-meta text-muted sm:w-28">{near(p.last, today)}</span>}
      </button>
    </li>
  )
}
