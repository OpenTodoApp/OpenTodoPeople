import { useEffect, useState } from 'react'
import { api, type Loose, type Stranger } from '../api'
import { rhythm, near } from '../app/day'
import { changed, useLoad } from '../app/data'
import { Empty, Page, Part } from '../app/Page'
import { go } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Icon, Kbd } from '../ui'
import { Avatar } from './Avatar'
import { Starters } from './CirclesPage'

/** Whom to keep close, out of everyone who was brought in: one person at a time, those the owner meets first. A circle
 * takes them in, "only here" leaves them without a rhythm, and whoever is left is left: it can be stopped at any time. */
export function ClosePage() {
  const { words, circles, ready, act } = useApp()
  const [later, setLater] = useState<number[]>([])
  const { data, failed } = useLoad('close', () => api.loose(200))
  /** What was on the screen when something was asked: nothing else can be until it is answered. */
  const [asked, setAsked] = useState<unknown>(null)
  const t = words.closeness
  const left = data?.people.filter((p) => !later.includes(p.id)) ?? []
  const who = left[0]
  const busy = !!asked && asked === data

  const settle = async (work: Promise<unknown>, said: string) => {
    setAsked(data)
    if (!(await act(work, said))) setAsked(null)
  }
  const into = (at: number) => {
    const c = circles[at]
    if (who && c && !busy) void settle(api.many({ people: [who.id], addCircle: c.id }), t.in(who.name, c.name))
  }
  const skip = () => who && setLater((l) => [...l, who.id])
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.metaKey || e.ctrlKey || e.altKey || e.defaultPrevented || document.querySelector('dialog[open]')) return
      if ((e.target as Element).closest?.('input, textarea, select, [role=menu]')) return
      if (/^[1-9]$/.test(e.key)) into(Number(e.key) - 1)
      else if (e.key === 'ArrowRight') skip()
      else return
      e.preventDefault()
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  })

  return (
    <Page title={t.title} line={t.line} help="circles" from="/people">
      {ready && !circles.length ? (
        <Empty
          icon={<Icon name="circle-dot" size="md" />}
          title={words.circles.none}
          line={words.circles.noneLine}
          action={<Starters />}
        />
      ) : who ? (
        <section
          aria-label={who.name}
          className="flex flex-col items-center rounded-card border border-soft bg-surface px-4 py-8 text-center max-lg:rounded-phone-card max-lg:border-0"
        >
          <Known of={who} />
          <div className="mt-6 grid w-full max-w-lg grid-cols-2 gap-2" role="group" aria-label={t.circle(who.name)}>
            {circles.map((c, i) => (
              <button
                key={c.id}
                type="button"
                data-hue={c.hue}
                disabled={busy}
                aria-keyshortcuts={i < 9 ? String(i + 1) : undefined}
                onClick={() => into(i)}
                className="flex min-h-12 cursor-pointer items-center gap-2.5 rounded-control border border-default px-3 py-2 text-start hover:bg-hue-soft disabled:cursor-default"
              >
                <span className="size-2.5 shrink-0 rounded-full bg-hue-solid" />
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-body font-medium text-strong">{c.name}</span>
                  <span className="block truncate text-meta text-muted">{rhythm(c.rhythm, words)}</span>
                </span>
                {i < 9 && (
                  <span className="max-lg:hidden">
                    <Kbd>{i + 1}</Kbd>
                  </span>
                )}
              </button>
            ))}
          </div>
          <div className="mt-3 flex flex-wrap justify-center gap-2">
            <Button
              disabled={busy}
              onClick={() => void settle(api.editPerson(who.id, { rhythm: 0 }), t.only(who.name))}
            >
              {t.here}
            </Button>
            <Button
              disabled={busy}
              onClick={() => void settle(api.editPerson(who.id, { archived: true }), words.person.archived)}
            >
              {words.person.archive}
            </Button>
            <Button variant="ghost" onClick={skip}>
              {t.later}
            </Button>
          </div>
          <p className="mt-6 text-meta text-muted">{t.left((data?.all ?? 0) - 1 - later.length)}</p>
        </section>
      ) : data ? (
        <Empty
          icon={<Icon name="check" size="md" />}
          title={t.done}
          line={later.length ? t.doneLater : t.doneLine}
          action={<Button onClick={() => go('/')}>{words.nav.today}</Button>}
        />
      ) : (
        failed != null && <p className="text-body text-muted">{words.offline}</p>
      )}
      <Strangers />
    </Page>
  )
}

/** What helps to say who they are: what they do, where, and when the owner meets them. */
function Known({ of: p }: { of: Loose }) {
  const { today } = useApp()
  const line = [[p.role, p.work].filter(Boolean).join(', '), p.place].filter(Boolean).join(' · ')
  return (
    <>
      <Avatar of={p} size="xl" />
      <button
        type="button"
        onClick={() => go(`/people/${p.id}`)}
        className="mt-4 cursor-pointer text-display wrap-anywhere text-strong hover:underline"
      >
        {p.name}
      </button>
      {line && <p className="mt-0.5 text-body text-muted">{line}</p>}
      {p.next && (
        <p className="mt-2 flex items-center gap-1.5 text-body text-default">
          <Icon name="calendar" size="xs" className="shrink-0 text-accent" />
          <span className="min-w-0 wrap-anywhere">
            {p.next.title} · {near(p.next.day, today)}
          </span>
        </p>
      )}
    </>
  )
}

/** Who is in the owner's appointments and not here: to add with one touch, or never again. */
function Strangers() {
  const { words, today, act, fail } = useApp()
  const { data } = useLoad('strangers', api.strangers)
  const t = words.closeness
  if (!data?.strangers.length) return null
  const add = (s: Stranger) =>
    act(api.addPerson({ name: s.name, ways: [{ kind: 'email', value: s.email }] }), words.person.added(s.name))
  return (
    <Part title={t.strangers}>
      <ul className="divide-y divide-soft">
        {data.strangers.map((s) => (
          <li key={s.email} className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3">
            <span className="min-w-0 flex-1 basis-52">
              <span className="block truncate text-body font-medium text-strong">{s.name}</span>
              <span className="block text-meta wrap-anywhere text-muted">
                {[s.email, s.title, near(s.day, today)].filter(Boolean).join(' · ')}
              </span>
            </span>
            <span className="flex gap-1">
              <Button size="sm" className="max-lg:min-h-10" onClick={() => void add(s)}>
                {words.add}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                className="max-lg:min-h-10"
                onClick={() => void api.passStranger(s.email).then(changed, fail)}
              >
                {t.not}
              </Button>
            </span>
          </li>
        ))}
      </ul>
    </Part>
  )
}
