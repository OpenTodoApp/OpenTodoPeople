import { useRef, useState, type ReactNode } from 'react'
import {
  api,
  OPEN,
  Refusal,
  type Dossier,
  type ImportantDate,
  type Moment,
  type Note,
  type NoteKind,
  type PersonView,
} from '../api'
import { between, dateOf, lang, near, rhythm, said, shortDay, timeThere, yearDay } from '../app/day'
import { useLoad } from '../app/data'
import { Page, Part } from '../app/Page'
import { go } from '../app/route'
import { useApp } from '../app/useApp'
import { AppointmentRow } from '../today/TodayPage'
import { Button, Chip, Dialog, Icon, Menu, Problem } from '../ui'
import { Avatar } from './Avatar'
import { Capture } from './Capture'
import { DateDialog } from './DateDialog'
import { momentIcon, momentName, out, reach, talk, tieName, wayIcon, wayName } from './kinds'
import { OpenPart, TaskDialog } from './Matters'
import { MomentDialog } from './MomentDialog'
import { PlanDialog } from './PlanDialog'
import { MomentRow } from './MomentRow'
import { NoteDialog, NoteRow } from './NoteRow'
import { MergeDialog, TieDialog } from './Others'
import { PersonDialog } from './PersonDialog'
import { PhotoDialog } from './PhotoDialog'
import { MomentPhotos } from './Photos'
import { useOlder } from './useOlder'
import { Written } from './Written'

type Open =
  | 'edit'
  | 'moment'
  | 'life'
  | 'tie'
  | 'merge'
  | 'erase'
  | 'brief'
  | 'draft'
  | 'rest'
  | 'task'
  | 'plan'
  | { note: NoteKind; who?: Note['who'] }
  | { date?: ImportantDate }

/** Someone: who they are and when they were last in touch, then what there is of them in the order the owner chose. */
export function PersonPage({ id }: { id: number }) {
  const { words } = useApp()
  const { data, failed } = useLoad(`person ${id}`, () => api.person(id))
  if (!data)
    return (
      <Page title={failed ? words.person.gone : ''} from="/people">
        {failed ? (
          <p className="text-body text-muted">
            {failed instanceof Refusal && failed.status === 404 ? words.person.goneLine : words.offline}
          </p>
        ) : null}
      </Page>
    )
  return <Shown key={id} view={data} />
}

function Shown({ view }: { view: PersonView }) {
  const { words, status, today, circles, act, choices } = useApp()
  const p = view.person
  const [open, setOpen] = useState<Open | null>(null)
  const photo = useRef<HTMLInputElement>(null)
  const [chosen, setChosen] = useState<File | null>(null)
  const close = () => setOpen(null)
  const there = timeThere(p.timezone)
  const page = choices?.page ?? []
  const work = [p.role, p.work].filter(Boolean).join(', ')
  const main = page.filter((s) => MAIN.includes(s))
  const aside = page.filter((s) => !MAIN.includes(s))
  const section = (s: string) => <Section key={s} name={s} view={view} open={setOpen} />

  return (
    <Page title="" from="/people" wide>
      <div className="grid grid-cols-[minmax(0,1fr)] gap-x-12 lg:grid-cols-[minmax(0,1fr)_19rem]">
        <header className="lg:col-span-2">
          <div className="flex flex-wrap items-center gap-x-5 gap-y-4 max-lg:flex-col max-lg:text-center">
            <button
              type="button"
              aria-label={words.person.photo}
              onClick={() => photo.current?.click()}
              className="group relative cursor-pointer rounded-full"
            >
              <Avatar of={p} size="xl" />
              <span className="absolute inset-0 grid place-items-center rounded-full bg-scrim text-paper opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100">
                <Icon name="image" size="md" />
              </span>
            </button>
            <input
              ref={photo}
              type="file"
              accept="image/*"
              hidden
              aria-label={words.person.photo}
              onChange={(e) => {
                const f = e.target.files?.[0]
                e.target.value = ''
                if (f) setChosen(f)
              }}
            />
            <div className="min-w-0 flex-1 max-lg:w-full">
              <h1 className="flex flex-wrap items-baseline gap-x-2.5 text-display text-strong max-lg:justify-center">
                <span className="wrap-anywhere">{p.name}</span>
                {p.nickname && <span className="text-h2 font-normal text-muted">“{p.nickname}”</span>}
                {p.pronouns && <span className="text-body font-normal tracking-normal text-muted">{p.pronouns}</span>}
              </h1>
              <p className="mt-0.5 text-body text-muted">
                {[work, p.place && (there ? words.person.placeAt(p.place, there) : p.place)]
                  .filter(Boolean)
                  .join(' · ')}
              </p>
              <div className="mt-2 flex flex-wrap items-center gap-1.5 empty:hidden max-lg:justify-center">
                {p.circles.map((c) => {
                  const x = circles.find((y) => y.id === c)
                  return (
                    x && (
                      <button
                        key={c}
                        type="button"
                        className="cursor-pointer"
                        onClick={() => go(`/people?circle=${c}`)}
                      >
                        <Chip hue={x.hue}>{x.name}</Chip>
                      </button>
                    )
                  )
                })}
                {p.private && (
                  <Chip>
                    <Icon name="lock" size="xs" /> {words.private.label}
                  </Chip>
                )}
                {p.archived && <Chip>{words.people.only.archived}</Chip>}
                {p.diedOn && <Chip>{words.person.died(died(p.diedOn))}</Chip>}
              </div>
            </div>
            <div className="flex flex-wrap items-center gap-2 max-lg:w-full max-lg:justify-center">
              <span className="flex flex-wrap gap-2 max-lg:w-full max-lg:justify-center">
                <Button variant="primary" onClick={() => setOpen('moment')}>
                  <Icon name="plus" size="xs" /> {words.moment.add}
                </Button>
                <Button onClick={() => go(`/people/${p.id}/talk`)}>
                  <Icon name="messages-square" size="xs" /> {words.matters.talk}
                </Button>
              </span>
              <Button
                className="ui-btn--icon"
                aria-label={words.person.star}
                aria-pressed={!!p.starred}
                onClick={() => void act(api.editPerson(p.id, { starred: !p.starred }))}
              >
                <Icon name="star" className={p.starred ? 'fill-current text-warning' : ''} />
              </Button>
              <Button className="ui-btn--icon" aria-label={words.person.edit} onClick={() => setOpen('edit')}>
                <Icon name="pencil" />
              </Button>
              <Menu
                label={words.person.rest}
                items={[
                  ...(status.ai && !p.private
                    ? [
                        { label: words.byAI.brief, icon: 'sparkles' as const, run: () => setOpen('brief') },
                        { label: words.byAI.draft, icon: 'message-square' as const, run: () => setOpen('draft') },
                        null,
                      ]
                    : []),
                  { label: words.plan.title, icon: 'calendar', run: () => setOpen('plan') },
                  { label: words.matters.link, icon: 'check', run: () => setOpen('task') },
                  { label: words.person.pause, icon: 'clock', run: () => setOpen('rest') },
                  { label: words.person.addTie, icon: 'users', run: () => setOpen('tie') },
                  { label: words.person.merge, icon: 'merge', run: () => setOpen('merge') },
                  {
                    label: words.private.label,
                    icon: 'lock',
                    on: !!p.private,
                    run: () =>
                      void act(
                        api.editPerson(p.id, { private: !p.private }),
                        p.private ? words.private.off : words.private.on,
                      ),
                  },
                  ...(p.photo
                    ? [
                        {
                          label: words.person.noPhoto,
                          icon: 'image' as const,
                          run: () => void act(api.removePhoto(p.id), words.saved),
                        },
                      ]
                    : []),
                  null,
                  {
                    label: p.archived ? words.person.unarchive : words.person.archive,
                    icon: 'archive',
                    run: () =>
                      void act(
                        api.editPerson(p.id, { archived: !p.archived }),
                        p.archived ? words.person.back : words.person.archived,
                      ),
                  },
                  {
                    label: words.person.remove,
                    icon: 'trash-2',
                    danger: true,
                    run: () =>
                      void act(api.removePerson(p.id), words.person.removed(p.name)).then((d) => d && go('/people')),
                  },
                  ...(status.demo
                    ? []
                    : [
                        {
                          label: words.person.erase,
                          icon: 'trash-2' as const,
                          danger: true,
                          run: () => setOpen('erase'),
                        },
                      ]),
                ]}
              />
            </div>
          </div>
          <Ways person={p} />
          <Rhythm view={view} />
        </header>

        <div className="mt-6 min-w-0">
          <Capture about={p} />
          <div className="mt-8">
            {p.about && (
              <p className="mb-8 px-1 text-prose wrap-anywhere whitespace-pre-line text-default">{p.about}</p>
            )}
            {view.appointments.length > 0 && (
              <Part title={words.day.coming}>
                <ul className="divide-y divide-soft">
                  {view.appointments.map((a) => (
                    <AppointmentRow key={a.id} of={a} />
                  ))}
                </ul>
              </Part>
            )}
            {main.map(section)}
          </div>
        </div>
        <aside aria-label={words.person.facts} className="mt-8 min-w-0 lg:mt-6">
          <Facts person={p} today={today} />
          {aside.map(section)}
        </aside>
      </div>

      {chosen && <PhotoDialog person={p} file={chosen} onClose={() => setChosen(null)} />}
      {open === 'edit' && <PersonDialog person={p} onClose={close} />}
      {open === 'moment' && <MomentDialog people={[p]} onClose={close} />}
      {open === 'life' && <MomentDialog people={[p]} life onClose={close} />}
      {open === 'tie' && <TieDialog person={p} onClose={close} />}
      {open === 'task' && <TaskDialog person={p} onClose={close} />}
      {open === 'plan' && <PlanDialog person={p} onClose={close} />}
      {open === 'merge' && <MergeDialog person={p} onClose={close} />}
      {open === 'rest' && <RestDialog person={p} onClose={close} />}
      {open === 'erase' && <EraseDialog person={p} onClose={close} />}
      {(open === 'brief' || open === 'draft') && <Written kind={open} person={p} onClose={close} />}
      {open && typeof open === 'object' && 'note' in open && (
        <NoteDialog person={p.id} kind={open.note} start={{ who: open.who }} onClose={close} />
      )}
      {open && typeof open === 'object' && !('note' in open) && (
        <DateDialog person={p.id} date={open.date} onClose={close} />
      )}
    </Page>
  )
}

/** The parts that tell a story are wide; the rest is beside them. */
const MAIN = ['next', 'promises', 'remember', 'moments']

const died = (on: string) => (on.length === 10 ? shortDay(on, '0000') : on.slice(0, 4))

/** The ways to reach them, as buttons: the quickest first. */
function Ways({ person: p }: { person: Dossier }) {
  const { words } = useApp()
  if (!p.ways.length) return null
  const first = talk(p.ways)
  const rest = p.ways.filter((w) => !first.some((f) => f.way === w))
  return (
    <ul className="mt-4 flex flex-wrap gap-2 max-lg:justify-center">
      {[...first.map((f) => f.way), ...rest].map((w, i) => {
        const href = reach(w)
        const inside = (
          <>
            <Icon name={wayIcon(w.kind)} size="xs" className="text-muted" />
            <span className="truncate">{w.kind === 'address' ? w.value : wayName(w, words)}</span>
          </>
        )
        return (
          <li key={i} className="max-w-full">
            {href ? (
              <a className="ui-btn ui-btn--secondary ui-btn--sm max-lg:min-h-10" data-tip={w.value} {...out(href)}>
                {inside}
              </a>
            ) : (
              <span className="ui-btn ui-btn--sm border border-default max-lg:min-h-10" data-tip={w.value}>
                {inside} {w.value}
              </span>
            )}
          </li>
        )
      })}
    </ul>
  )
}

/** When they were last in touch, how often the owner wants to be, and the last twelve months: a dot each, larger with
 * more moments. It shows, and does not judge: an empty month is only an empty month. */
function Rhythm({ view }: { view: PersonView }) {
  const { words, today } = useApp()
  const p = view.person
  if (p.diedOn) return null
  const now = dateOf(today)
  const months = Array.from({ length: 12 }, (_, i) => new Date(now.getFullYear(), now.getMonth() - 11 + i, 1))
  const resting = p.restUntil && p.restUntil > today
  return (
    <div className="mt-5 flex flex-wrap items-center gap-x-6 gap-y-3 border-y border-soft py-3 text-meta text-muted max-lg:justify-center">
      <span className="text-body text-default">{p.last ? words.day.last(near(p.last, today)) : words.day.never}</span>
      {p.every > 0 && <span>{rhythm(p.every, words)}</span>}
      {resting && (
        <span>
          {between(today, p.restUntil!) > 3650
            ? words.person.restsForGood
            : words.person.restsUntil(near(p.restUntil!, today))}
        </span>
      )}
      <span
        role="img"
        aria-label={words.person.year(months.filter((m) => view.months[key(m)]).length)}
        className="flex max-w-full items-end gap-1 lg:ms-auto"
      >
        {months.map((m) => {
          const n = view.months[key(m)] ?? 0
          return (
            <span
              key={key(m)}
              data-tip={`${m.toLocaleDateString(lang(), { month: 'long', year: 'numeric' })}: ${words.person.moments(n)}`}
              className="flex w-5 min-w-0 flex-col items-center gap-1"
            >
              <span className="grid size-4 place-items-center">
                <span
                  className={`rounded-full ${n === 0 ? 'size-1 bg-(--ot-line-strong)' : n === 1 ? 'size-2 bg-stat-mid' : n < 4 ? 'size-3 bg-stat-top' : 'size-4 bg-stat-top'}`}
                />
              </span>
              <span className="text-[0.625rem] leading-none text-faint">
                {m.toLocaleDateString(lang(), { month: 'narrow' })}
              </span>
            </span>
          )
        })}
      </span>
    </div>
  )
}
const key = (m: Date) => `${m.getFullYear()}-${String(m.getMonth() + 1).padStart(2, '0')}`

/** What is known of them in a few words: how they met, what they care about. */
function Facts({ person: p, today }: { person: Dossier; today: string }) {
  const { words } = useApp()
  if (!p.howMet && !p.metOn && !p.interests.length) return null
  const met = p.metOn && (p.metOn.length === 10 ? shortDay(p.metOn, today) : p.metOn)
  return (
    <Part title={words.person.facts} plain>
      <dl className="space-y-3 px-1 text-body">
        {(p.howMet || met) && (
          <div>
            <dt className="text-meta text-muted">{words.person.howMet}</dt>
            <dd className="wrap-anywhere text-default">{[p.howMet, met].filter(Boolean).join(' · ')}</dd>
          </div>
        )}
        {p.interests.length > 0 && (
          <div>
            <dt className="mb-1 text-meta text-muted">{words.person.interests}</dt>
            <dd className="flex flex-wrap gap-1">
              {p.interests.map((i) => (
                <Chip key={i}>{i}</Chip>
              ))}
            </dd>
          </div>
        )}
      </dl>
    </Part>
  )
}

/** One part of the page. An empty one is only its title and its button. */
function Section({ name, view, open }: { name: string; view: PersonView; open: (o: Open) => void }) {
  const { words, fields, act } = useApp()
  const p = view.person
  const add = (label: string, what: Open) => (
    <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={label} onClick={() => open(what)}>
      <Icon name="plus" />
    </Button>
  )
  const notes = (kind: NoteKind, title: string) => {
    const all = p.notes.filter((n) => n.kind === kind)
    return <Notes key={kind} title={title} notes={all} action={add(words.note.add[kind], { note: kind })} />
  }
  const matters = (kind: (typeof OPEN)[number], label: string, what: Open) => (
    <OpenPart key={kind} kind={kind} person={p} notes={p.notes} tasks={view.tasks} action={add(label, what)} />
  )
  switch (name) {
    case 'next':
      return matters('talk', words.note.add.next, { note: 'next' })
    case 'promises':
      return (
        <>
          {matters('waiting', words.matters.addWaiting, { note: 'promise', who: 'them' })}
          {matters('mine', words.note.add.promise, { note: 'promise', who: 'me' })}
        </>
      )
    case 'remember':
      return notes('remember', words.sections.remember)
    case 'gifts':
      return notes('gift', words.sections.gifts)
    case 'moments':
      return <Moments view={view} action={add(words.moment.add, 'moment')} />
    case 'life':
      return <Life view={view} action={add(words.life.add, 'life')} />
    case 'dates':
      return (
        <Part title={words.sections.dates} action={add(words.dates.add, {})} plain={!p.dates.length}>
          {p.dates.length > 0 && (
            <ul className="divide-y divide-soft">
              {p.dates.map((d) => (
                <li key={d.id}>
                  <button
                    type="button"
                    onClick={() => open({ date: d })}
                    className="flex w-full cursor-pointer items-center gap-3 px-4 py-2.5 text-start hover:bg-hover"
                  >
                    <Icon name={d.kind === 'birthday' ? 'cake' : 'calendar'} className="text-muted" />
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-body text-default">
                        {d.label || words.dates[d.kind as 'birthday']}
                      </span>
                      <span className="block text-meta text-muted">{yearDay(d)}</span>
                    </span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </Part>
      )
    case 'ties':
      return (
        <Part
          title={words.sections.ties}
          action={add(words.person.addTie, 'tie')}
          plain={!p.ties.length && !view.maybe.length}
        >
          {p.ties.length + view.maybe.length > 0 && (
            <ul className="divide-y divide-soft">
              {p.ties.map((t) => (
                <li key={t.id} className="group flex items-center gap-1 pe-2 hover:bg-hover">
                  <button
                    type="button"
                    onClick={() => go(`/people/${t.person}`)}
                    className="flex min-w-0 flex-1 cursor-pointer items-center gap-3 py-2 ps-4 text-start"
                  >
                    <TieFace id={t.person} name={t.name} />
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-body text-default">{t.name}</span>
                      <span className="block truncate text-meta text-muted">{tieName(t.kind, words)}</span>
                    </span>
                  </button>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="ui-btn--icon opacity-0 group-hover:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100"
                    aria-label={words.takeOut(t.name)}
                    onClick={() => void act(api.removeTie(t.id), words.person.untied)}
                  >
                    <Icon name="x" size="xs" />
                  </Button>
                </li>
              ))}
              {view.maybe.map((t) => (
                <li key={`maybe-${t.id}`} className="flex items-center gap-3 py-2 ps-4 pe-2">
                  <Avatar of={t} size="sm" className="opacity-70" />
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-body text-default">{t.name}</span>
                    <span className="block text-meta text-muted">
                      {words.person.maybe(tieName(t.kind, words), t.through)}
                    </span>
                  </span>
                  <Button
                    size="sm"
                    aria-label={`${words.add}: ${t.name}`}
                    onClick={() => void act(api.addTie(p.id, t.id, t.kind), words.saved)}
                  >
                    {words.add}
                  </Button>
                </li>
              ))}
            </ul>
          )}
        </Part>
      )
    case 'fields': {
      const has = fields.filter((f) => p.fields[f.id])
      if (!has.length) return null
      return (
        <Part title={words.sections.fields} plain>
          <dl className="space-y-3 px-1 text-body">
            {has.map((f) => {
              const v = p.fields[f.id]
              return (
                <div key={f.id}>
                  <dt className="text-meta text-muted">{f.name}</dt>
                  <dd className="wrap-anywhere text-default">
                    {f.kind === 'link' ? (
                      <a className="text-accent hover:underline" href={v} target="_blank" rel="noopener noreferrer">
                        {v.replace(/^https?:\/\//, '')}
                      </a>
                    ) : f.kind === 'yesno' ? (
                      words.yesno[v as 'yes']
                    ) : f.kind === 'date' ? (
                      shortDay(v, '0000')
                    ) : (
                      v
                    )}
                  </dd>
                </div>
              )
            })}
          </dl>
        </Part>
      )
    }
    case 'reading':
      return p.interests.length ? <Reading id={p.id} /> : null
  }
  return null
}

function TieFace({ id, name }: { id: number; name: string }) {
  const { personOf } = useApp()
  return <Avatar of={personOf(id) ?? { id, name, hue: 'slate' }} size="sm" />
}

/** Notes of one kind: the open ones, then those done, closed until asked for. */
function Notes({ title, notes, action }: { title: string; notes: Note[]; action: ReactNode }) {
  const { words } = useApp()
  const [all, setAll] = useState(false)
  const open = notes.filter((n) => !n.done)
  const done = notes.filter((n) => n.done)
  return (
    <Part title={title} count={open.length} action={action} plain={!notes.length}>
      {notes.length > 0 && (
        <>
          <ul className="divide-y divide-soft">
            {[...open, ...(all ? done : [])].map((n) => (
              <NoteRow key={n.id} note={n} />
            ))}
          </ul>
          {done.length > 0 && !all && (
            <button
              type="button"
              onClick={() => setAll(true)}
              className="w-full cursor-pointer px-4 py-2 text-start text-meta text-muted hover:bg-hover"
            >
              {words.note.doneOnes(done.length)}
            </button>
          )}
        </>
      )}
    </Part>
  )
}

/** What changed in their life, the last first, along a line. */
function Life({ view, action }: { view: PersonView; action: ReactNode }) {
  const { words, choices, today } = useApp()
  const [editing, setEditing] = useState<Moment>()
  const id = view.person.id
  return (
    <Part title={words.sections.life} action={action} plain>
      {view.life.length > 0 && (
        <ol className="px-1">
          {view.life.map((m, i) => {
            const others = m.with.filter((w) => w.id !== id)
            return (
              <li key={m.id} className="relative">
                {i < view.life.length - 1 && (
                  <span aria-hidden className="absolute start-[1.375rem] top-9 bottom-0 w-px bg-(--ot-line)" />
                )}
                <button
                  type="button"
                  onClick={() => setEditing(m)}
                  className="flex w-full cursor-pointer items-start gap-3 rounded-control px-2 py-2 text-start hover:bg-hover"
                >
                  <span className="mt-0.5 grid size-7 shrink-0 place-items-center rounded-full bg-sunken text-muted">
                    <Icon name={momentIcon(m.kind)} size="xs" />
                  </span>
                  <span className="min-w-0 flex-1">
                    <span className="block text-body wrap-anywhere text-default">
                      {m.text || momentName(m.kind, words, choices)}
                    </span>
                    <span className="block text-meta text-muted">
                      {[said(m.day, today), m.place, others.map((w) => w.name).join(', ')].filter(Boolean).join(' · ')}
                      {m.private && <Icon name="lock" size="xs" label={words.private.label} className="ms-1 inline" />}
                    </span>
                  </span>
                </button>
                <div className="ps-12">
                  <MomentPhotos moment={m} />
                </div>
              </li>
            )
          })}
        </ol>
      )}
      {editing && <MomentDialog moment={editing} onClose={() => setEditing(undefined)} />}
    </Part>
  )
}

function Moments({ view, action }: { view: PersonView; action: ReactNode }) {
  const { words } = useApp()
  const id = view.person.id
  const { all, more } = useOlder(view, { person: id, life: false, limit: 50 })
  return (
    <Part title={words.sections.moments} action={action} plain={!all.length}>
      {all.length > 0 ? (
        <>
          <ul className="divide-y divide-soft">
            {all.map((m) => (
              <MomentRow key={m.id} moment={m} of={id} />
            ))}
          </ul>
          {more && (
            <button
              type="button"
              className="w-full cursor-pointer px-4 py-2.5 text-start text-meta text-muted hover:bg-hover"
              onClick={more}
            >
              {words.person.older}
            </button>
          )}
        </>
      ) : (
        <p className="px-1 text-body text-muted">{words.person.noMoments}</p>
      )}
    </Part>
  )
}

/** What was kept in OpenTodo Read about what they care about: something to send them. */
function Reading({ id }: { id: number }) {
  const { words } = useApp()
  const { data } = useLoad(`reading ${id}`, () => api.reading(id))
  if (!data?.articles.length) return null
  return (
    <Part title={words.sections.reading}>
      <ul className="divide-y divide-soft">
        {data.articles.map((a) => (
          <li key={a.url}>
            <a href={a.url} target="_blank" rel="noopener noreferrer" className="block px-4 py-2.5 hover:bg-hover">
              <span className="line-clamp-2 text-body text-default">{a.title}</span>
              <span className="block truncate text-meta text-muted">
                {a.source} · {a.interest}
              </span>
            </a>
          </li>
        ))}
      </ul>
    </Part>
  )
}

/** Out of the day for a while, or for good: nothing else changes. */
function RestDialog({ person: p, onClose }: { person: Dossier; onClose: () => void }) {
  const { words, act, today } = useApp()
  const rest = (r: Parameters<typeof api.rest>[1], said: string) =>
    void act(api.rest(p.id, r), said).then((d) => d && onClose())
  return (
    <Dialog title={words.person.pause} words={words} onClose={onClose} sheet>
      <p className="text-body text-muted">{words.person.pauseLine(p.name)}</p>
      <div className="flex flex-col gap-1">
        {[14, 30, 90, 180].map((days) => (
          <Button
            key={days}
            variant="ghost"
            size="lg"
            className="justify-start! text-default!"
            onClick={() => rest({ days }, words.day.rested(p.name))}
          >
            <Icon name="clock" /> {words.person.forDays[days]}
          </Button>
        ))}
        <Button
          variant="ghost"
          size="lg"
          className="justify-start! text-default!"
          onClick={() => rest({ never: true }, words.day.rested(p.name))}
        >
          <Icon name="moon" /> {words.person.never}
        </Button>
        {p.restUntil && p.restUntil > today && (
          <Button size="lg" onClick={() => rest({ until: today }, words.saved)}>
            {words.person.unrest}
          </Button>
        )}
      </div>
    </Dialog>
  )
}

/** For good, also from the history: said once, plainly, with their name to write. */
function EraseDialog({ person: p, onClose }: { person: Dossier; onClose: () => void }) {
  const { words, act } = useApp()
  const [typed, setTyped] = useState('')
  const [problem, setProblem] = useState('')
  const erase = async () => {
    if (typed.trim() !== p.name) return setProblem(words.person.eraseName(p.name))
    if (
      (await act(
        api.erasePerson(p.id).then(() => true),
        words.person.erased(p.name),
      )) === undefined
    )
      return
    onClose()
    go('/people')
  }
  return (
    <Dialog title={words.person.erase} words={words} onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          void erase()
        }}
      >
        <p className="text-body text-default">{words.person.eraseLine(p.name)}</p>
        <div className="flex flex-col gap-1.5">
          <label htmlFor="erase" className="text-meta font-medium">
            {words.person.eraseName(p.name)}
          </label>
          <input
            id="erase"
            className="ui-input"
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            autoComplete="off"
            data-focus
          />
        </div>
        <Problem>{problem}</Problem>
        <div className="flex justify-end gap-2">
          <Button onClick={onClose}>{words.cancel}</Button>
          <Button variant="danger" type="submit">
            {words.person.erase}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
