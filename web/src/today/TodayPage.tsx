import { useState } from 'react'
import { api, type Appointment, type Coming, type Hello, type Matters, type Today } from '../api'
import { Near, near, rhythm, said, title, yearDay } from '../app/day'
import { Empty, Page, Part } from '../app/Page'
import { useLoad } from '../app/data'
import { go } from '../app/route'
import { useApp } from '../app/useApp'
import { Avatar, Avatars } from '../people/Avatar'
import { leaveOut, useWritten } from '../offline/written'
import { Capture } from '../people/Capture'
import { momentIcon, momentName, out, talk, wayName } from '../people/kinds'
import { MattersBeside } from '../people/Matters'
import { MomentDialog } from '../people/MomentDialog'
import { MomentRow } from '../people/MomentRow'
import { NoteRow } from '../people/NoteRow'
import { Button, Icon, Problem } from '../ui'

/** The day: write something down, a few people to say hello to, the dates that come, what was promised. It ends. */
export function TodayPage({ onMenu }: { onMenu: () => void }) {
  const { words, today, people, ready, open } = useApp()
  const { data: day, failed } = useLoad('today', api.today)
  const nobody = ready && people.length === 0
  return (
    <Page title={words.nav.today} line={title(today, today)} help="today" onMenu={onMenu}>
      {nobody ? (
        <Empty
          icon={<Icon name="users-round" size="md" />}
          title={words.welcome.title}
          line={words.welcome.line}
          action={
            <>
              <Button variant="primary" size="lg" onClick={() => open({ kind: 'person' })}>
                <Icon name="user-plus" /> {words.welcome.first}
              </Button>
              <Button size="lg" onClick={() => go('/settings/data')}>
                <Icon name="upload" /> {words.welcome.import}
              </Button>
              <Button size="lg" onClick={() => go('/settings/contacts')}>
                <Icon name="users" /> {words.welcome.book}
              </Button>
            </>
          }
        />
      ) : (
        <>
          <Capture />
          <Waiting />
          <Problem>{!day && failed ? words.offline : ''}</Problem>
          {day && <Day day={day} />}
        </>
      )}
    </Page>
  )
}

/** What was written without a network and waits on this device: for the server, or for the owner to say whom it is about. */
function Waiting() {
  const { words } = useApp()
  const waiting = useWritten()
  if (!waiting.length) return null
  const unclear = waiting.some((w) => w.unclear)
  return (
    <Part title={words.capture.waiting} count={waiting.length} plain={unclear}>
      {unclear && <p className="mb-3 px-1 text-meta text-muted">{words.capture.unclear}</p>}
      <ul className={unclear ? 'grid gap-3' : 'divide-y divide-soft'}>
        {waiting.map((w) => (
          <li key={w.id} className="flex items-start gap-1">
            <div className="min-w-0 flex-1">
              {w.unclear ? (
                <Capture about={w.about} start={w.text} day={w.day} onKept={() => leaveOut(w.id)} />
              ) : (
                <p className="px-4 py-3 text-body wrap-anywhere text-default">
                  {w.text}
                  {w.about && <span className="block text-meta text-muted">{w.about.name}</span>}
                </p>
              )}
            </div>
            <Button
              variant="ghost"
              className="ui-btn--icon mt-1.5"
              aria-label={words.capture.leaveOut}
              onClick={() => leaveOut(w.id)}
            >
              <Icon name="x" size="xs" />
            </Button>
          </li>
        ))}
      </ul>
    </Part>
  )
}

function Day({ day }: { day: Today }) {
  const { words, act } = useApp()
  const open = day.hellos.filter((h) => h.state === 'open')
  const quiet =
    !day.dates.length &&
    !day.promises.length &&
    !day.appointments.length &&
    !day.suggested.length &&
    !day.memories.length
  return (
    <div className="mt-8">
      {day.suggested.length > 0 && (
        <Part title={words.day.suggested}>
          <ul className="divide-y divide-soft">
            {day.suggested.map((a) => (
              <Suggested key={a.id} of={a} />
            ))}
          </ul>
        </Part>
      )}
      {(day.hellos.length > 0 || day.more) && (
        <Part
          title={words.day.hellos}
          action={
            !open.length &&
            day.more && (
              <Button variant="ghost" size="sm" onClick={() => void act(api.oneMore())}>
                <Icon name="plus" size="xs" /> {words.day.oneMore}
              </Button>
            )
          }
        >
          <ul className="divide-y divide-soft">
            {day.hellos.map((h) => (
              <HelloRow key={h.id} hello={h} />
            ))}
          </ul>
          {!open.length && (
            <p className="flex items-center gap-2 px-4 py-3 text-body text-muted">
              <Icon name="check" className="text-success" /> {words.day.allDone}
            </p>
          )}
        </Part>
      )}
      {day.appointments.length > 0 && (
        <Part title={words.day.appointments}>
          <ul className="divide-y divide-soft">
            {day.appointments.map((a) => (
              <AppointmentRow key={a.id} of={a} matters={day.matters} />
            ))}
          </ul>
        </Part>
      )}
      {day.dates.length > 0 && (
        <Part title={words.day.dates}>
          <ul className="divide-y divide-soft">
            {day.dates.map((d) => (
              <DateRow key={d.id} date={d} />
            ))}
          </ul>
        </Part>
      )}
      {day.promises.length > 0 && (
        <Part title={words.nav.promises}>
          <ul className="divide-y divide-soft">
            {day.promises.map((n) => (
              <NoteRow key={n.id} note={n} named />
            ))}
          </ul>
        </Part>
      )}
      {day.memories.length > 0 && (
        <Part title={words.day.memories}>
          <ul className="divide-y divide-soft">
            {day.memories.map((m) => (
              <MomentRow key={m.id} moment={m} />
            ))}
          </ul>
        </Part>
      )}
      {!open.length && quiet && !day.hellos.length && (
        <p className="py-16 text-center text-body text-muted">{words.day.nothing}</p>
      )}
      {!(!open.length && quiet && !day.hellos.length) && (
        <p className="mt-10 text-center text-meta text-faint">{words.day.end}</p>
      )}
    </div>
  )
}

/** Someone to say hello to: why today, what to bring up, how to reach them, and what was done about it. */
export function HelloRow({ hello: h }: { hello: Hello }) {
  const { words, today, act, choices } = useApp()
  const [writing, setWriting] = useState(false)
  // How to reach them is asked with the person: the day says only who.
  const { data } = useLoad(h.state === 'open' ? `person ${h.id}` : '', () => api.person(h.id))
  const ways = talk(data?.person.ways ?? []).slice(0, 2)
  const since = h.last ? words.day.last(near(h.last, today)) : words.day.never
  const wrote = (kind: string) => void act(api.addMoment({ people: [h.id], kind, day: today }), words.day.said(h.name))

  if (h.state !== 'open')
    return (
      <li className="flex items-center gap-3 px-4 py-2.5 text-muted">
        <span className="grid size-9 shrink-0 place-items-center">
          <Avatar of={h} size="sm" className="opacity-70" />
        </span>
        <button
          type="button"
          onClick={() => go(`/people/${h.id}`)}
          className="min-w-0 flex-1 cursor-pointer truncate text-start text-body hover:text-default"
        >
          {h.name}
        </button>
        <span className="inline-flex items-center gap-1.5 text-meta">
          <Icon name={h.state === 'done' ? (h.moment ? momentIcon(h.moment.kind) : 'check') : 'clock'} size="xs" />
          {h.state === 'done' ? words.day.done : words.day.later}
        </span>
      </li>
    )
  return (
    <li className="px-4 py-3.5">
      <div className="flex items-start gap-3">
        <Avatar of={h} size="lg" />
        <div className="min-w-0 flex-1">
          <button
            type="button"
            onClick={() => go(`/people/${h.id}`)}
            className="max-w-full cursor-pointer truncate text-start text-h3 text-strong hover:underline"
          >
            {h.name}
          </button>
          <p className="text-meta text-muted">
            {since}
            {h.every > 0 && ` · ${rhythm(h.every, words)}`}
          </p>
          {h.life && (
            <p className="mt-1.5 flex items-start gap-1.5 text-body text-default">
              <Icon name={momentIcon(h.life.kind)} size="xs" className="mt-1 text-accent" />
              <span className="min-w-0 wrap-anywhere">
                {h.life.text || momentName(h.life.kind, words, choices)}
                <span className="text-muted">
                  {' · '}
                  {h.life.day.length === 10 ? near(h.life.day, today) : said(h.life.day, today)}
                </span>
              </span>
            </p>
          )}
          {h.next.slice(0, 2).map((n) => (
            <p key={n.id} className="mt-1.5 flex items-start gap-1.5 text-body text-default">
              <Icon name="message-square" size="xs" className="mt-1 text-accent" />
              <span className="min-w-0 wrap-anywhere">{n.text}</span>
            </p>
          ))}
        </div>
      </div>
      <div className="mt-3 flex flex-wrap items-center gap-2 lg:ps-15">
        <Button size="sm" className="max-lg:min-h-10" onClick={() => wrote('message')}>
          <Icon name="check" size="xs" className="text-success" /> {words.day.didIt}
        </Button>
        {ways.map(({ way, href }) => (
          <a key={way.kind + way.value} className="ui-btn ui-btn--secondary ui-btn--sm max-lg:min-h-10" {...out(href)}>
            <Icon name={way.kind === 'phone' ? 'phone' : way.kind === 'email' ? 'mail' : 'message-square'} size="xs" />
            {wayName({ ...way, label: '' }, words)}
          </a>
        ))}
        <Button variant="ghost" size="sm" className="max-lg:min-h-10" onClick={() => setWriting(true)}>
          {words.day.write}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          className="max-lg:min-h-10"
          onClick={() => void act(api.rest(h.id, { days: 7 }), words.day.rested(h.name))}
        >
          {words.day.notNow}
        </Button>
      </div>
      {writing && <MomentDialog people={[h]} onClose={() => setWriting(false)} />}
    </li>
  )
}

/** Something that was in the calendar with someone: a moment, if it happened. */
function Suggested({ of: a }: { of: Appointment }) {
  const { words, today, act } = useApp()
  return (
    <li className="flex flex-wrap items-center gap-3 px-4 py-3">
      <Avatars of={a.with} most={3} />
      <span className="min-w-0 flex-1 basis-40">
        <span className="block truncate text-body text-strong">{a.title}</span>
        <span className="block truncate text-meta text-muted">
          {near(a.day, today)} · {a.with.map((w) => w.name).join(', ')}
        </span>
      </span>
      <span className="flex gap-1">
        <Button
          size="sm"
          className="max-lg:min-h-10"
          onClick={() => void act(api.keepAppointment(a.id, a.title), words.moment.kept)}
        >
          {words.day.itWas}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          className="max-lg:min-h-10"
          onClick={() => void act(api.dropAppointment(a.id))}
        >
          {words.day.itWasNot}
        </Button>
      </span>
    </li>
  )
}

/** Something in the calendar with someone, and what is open with them under it. */
export function AppointmentRow({ of: a, matters = [] }: { of: Appointment; matters?: Matters[] }) {
  const { today } = useApp()
  const open = matters.filter((m) => a.with.some((w) => w.id === m.person.id))
  return (
    <li className="px-4 py-2.5">
      <div className="flex items-center gap-3">
        <Avatars of={a.with} most={3} />
        <span className="min-w-0 flex-1">
          <span className="block truncate text-body text-default">{a.title}</span>
          <span className="block truncate text-meta text-muted">
            {[a.day === today ? '' : Near(a.day, today), a.time, a.place].filter(Boolean).join(' · ')}
          </span>
        </span>
      </div>
      <MattersBeside of={open} />
    </li>
  )
}

/** A date that comes: whose, what it is, and how far it is. */
export function DateRow({ date: d }: { date: Coming }) {
  const { words, today } = useApp()
  const soon = d.next === today
  return (
    <li>
      <button
        type="button"
        onClick={() => go(`/people/${d.person}`)}
        className="flex w-full cursor-pointer items-center gap-3 px-4 py-2.5 text-start hover:bg-hover"
      >
        <Avatar of={{ id: d.person, name: d.name, photo: d.photo, hue: d.hue }} />
        <span className="min-w-0 flex-1">
          <span className="block truncate text-body text-strong">{d.name}</span>
          <span className="block truncate text-meta text-muted">{dateLine(d, words)}</span>
        </span>
        <span className={`shrink-0 text-meta ${soon ? 'font-medium text-accent' : 'text-muted'}`} data-tip={yearDay(d)}>
          {Near(d.next, today)}
        </span>
      </button>
    </li>
  )
}

export function dateLine(
  d: Pick<Coming, 'kind' | 'label' | 'turns' | 'died'>,
  words: ReturnType<typeof useApp>['words'],
): string {
  const what = d.label || words.dates[d.kind as 'birthday'] || words.dates.other
  if (d.died && d.kind === 'birthday') return d.turns ? words.dates.wouldTurn(d.turns) : what
  if (!d.turns) return what
  return d.kind === 'birthday' ? words.dates.turns(d.turns) : `${what} · ${words.dates.years(d.turns)}`
}
