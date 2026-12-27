import { useState, type ReactNode } from 'react'
import { api, OPEN, type Matter, type Matters, type Note, type NoteKind, type OpenTask, type Who } from '../api'
import { between, near } from '../app/day'
import { Part } from '../app/Page'
import { useLoad } from '../app/data'
import { go } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Dialog, Icon, type IconName } from '../ui'
import { Avatar } from './Avatar'
import { NoteRow } from './NoteRow'
import { Tick } from './Tick'

// What is open with someone: what the owner waits for, what they want to talk about, what they have to do. Some of it
// is written here and some are tasks of their OpenTodo, side by side: whose it is matters less than what it says.

export const OPEN_ICONS: Record<(typeof OPEN)[number], IconName> = {
  waiting: 'clock',
  talk: 'message-square',
  mine: 'hand',
}

const keyOf = (m: Matter) => (m.note ? `n${m.note.id}` : `t${m.task.id}`)
const dayOf = (m: Matter) => (m.note ? m.note.day : m.task.day) || '9'
export const byDay = (a: Matter, b: Matter) => dayOf(a).localeCompare(dayOf(b))

/** The open matters of one kind, each once though it is about two. */
export function gather(people: Matters[], kind: (typeof OPEN)[number]): Matter[] {
  const seen = new Set<string>()
  return people
    .flatMap((p) => p[kind])
    .filter((m) => !seen.has(keyOf(m)) && seen.add(keyOf(m)))
    .sort(byDay)
}

/** Rows of what is open; of says on whose page they are, where their name says nothing. */
export function MatterRows({
  list,
  of,
  onTicked,
}: {
  list: Matter[]
  of?: Who
  onTicked?: (task: OpenTask, done: boolean) => void
}) {
  return (
    <ul className="divide-y divide-soft">
      {list.map((m) =>
        m.note ? (
          <NoteRow key={keyOf(m)} note={m.note} named={!of} />
        ) : (
          <TaskRow key={keyOf(m)} task={m.task} of={of} onTicked={onTicked} />
        ),
      )}
    </ul>
  )
}

/** A task of OpenTodo about someone. Its box completes it there. */
export function TaskRow({
  task: t,
  of,
  onTicked,
}: {
  task: OpenTask
  of?: Who
  onTicked?: (task: OpenTask, done: boolean) => void
}) {
  const { words, today, act } = useApp()
  const tick = (done: boolean) => api.tickTask(t.id, done).then(() => onTicked?.(t, done))
  const others = t.with.filter((w) => w.id !== of?.id)
  return (
    <li className="group flex items-start gap-3 px-4 py-2.5">
      <Tick
        done={!!t.done}
        label={`${words.day.done}: ${t.title}`}
        onTick={() => void act(tick(!t.done), t.done ? words.note.open : words.matters.ticked, () => tick(!!t.done))}
      />
      <div className="min-w-0 flex-1">
        <p className={`text-body wrap-anywhere ${t.done ? 'text-muted line-through' : 'text-default'}`}>{t.title}</p>
        <p className="flex flex-wrap items-center gap-x-2.5 gap-y-1 text-meta text-muted">
          {others.map((w) => (
            <button
              key={w.id}
              type="button"
              onClick={() => go(`/people/${w.id}`)}
              className="inline-flex cursor-pointer items-center gap-1.5 hover:text-default"
            >
              <Avatar of={w} size="xs" /> {w.name}
            </button>
          ))}
          {t.day && (
            <span>{between(today, t.day) < 0 ? words.promise.was(near(t.day, today)) : near(t.day, today)}</span>
          )}
          {t.url ? (
            <a
              href={t.url}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1 hover:text-default"
            >
              <Icon name="external-link" size="xs" /> OpenTodo
            </a>
          ) : (
            <span>OpenTodo</span>
          )}
        </p>
      </div>
      {of && (
        <button
          type="button"
          aria-label={words.matters.notAbout(of.name)}
          data-tip={words.matters.notAbout(of.name)}
          onClick={() => void act(api.linkTask(of.id, t.id, false), words.matters.taken(of.name))}
          className="-me-2 grid size-7 shrink-0 cursor-pointer place-items-center rounded-control text-muted opacity-0 group-hover:opacity-100 hover:bg-hover hover:text-default focus-visible:opacity-100 pointer-coarse:opacity-100"
        >
          <Icon name="x" size="xs" />
        </button>
      )}
    </li>
  )
}

/** What is open with someone of one kind, on their page: the tasks and the notes, then the notes done. */
export function OpenPart({
  kind,
  person,
  notes,
  tasks,
  action,
}: {
  kind: (typeof OPEN)[number]
  person: Who
  notes: Note[]
  tasks: OpenTask[]
  action?: ReactNode
}) {
  const { words } = useApp()
  const [all, setAll] = useState(false)
  const mine = notes.filter((n) => partOf(n) === kind)
  const open: Matter[] = [
    ...mine.filter((n) => !n.done).map((note) => ({ note })),
    ...tasks.filter((t) => !t.done && partOfTask(t) === kind).map((task) => ({ task })),
  ].sort(byDay)
  const done = mine.filter((n) => n.done)
  const list = [...open, ...(all ? done.map((note) => ({ note })) : [])]
  return (
    <Part
      title={words.matters.of[kind](first(person.name))}
      count={open.length}
      action={action}
      plain={!open.length && !done.length}
    >
      {list.length > 0 && <MatterRows list={list} of={person} />}
      {done.length > 0 && !all && (
        <button
          type="button"
          onClick={() => setAll(true)}
          className="w-full cursor-pointer px-4 py-2 text-start text-meta text-muted hover:bg-hover"
        >
          {words.note.doneOnes(done.length)}
        </button>
      )}
    </Part>
  )
}

export const first = (name: string) => name.split(' ')[0]

/** Which part a note is in; none when it is not something open. */
export function partOf(n: { kind: NoteKind; who: Note['who'] }): (typeof OPEN)[number] | undefined {
  if (n.kind === 'next') return 'talk'
  if (n.kind === 'promise') return n.who === 'them' ? 'waiting' : 'mine'
}

export const partOfTask = (t: OpenTask) => (t.kind === 'do' ? 'mine' : t.kind)

/** In a few lines what is open with those of an appointment, to have at hand before it. */
export function MattersBeside({ of: list, most = 4 }: { of: Matters[]; most?: number }) {
  const { words } = useApp()
  return list.map((p) => {
    const all = OPEN.flatMap((kind) => p[kind].map((m) => ({ kind, m })))
    if (!all.length) return null
    return (
      <button
        key={p.person.id}
        type="button"
        onClick={() => go(`/people/${p.person.id}/talk`)}
        className="relative mt-1 block w-full cursor-pointer rounded-control px-2 py-1.5 text-start hover:bg-hover max-lg:-mx-2"
      >
        <span className="sr-only">{`${words.matters.talk}: ${p.person.name}. `}</span>
        {list.length > 1 && <span className="mb-0.5 block text-meta font-medium text-default">{p.person.name}</span>}
        {all.slice(0, most).map(({ kind, m }) => (
          <span key={keyOf(m)} className="flex items-start gap-2 py-0.5 text-body text-default">
            <Icon
              name={OPEN_ICONS[kind]}
              size="xs"
              className="mt-1 text-accent"
              label={words.matters.of[kind](first(p.person.name))}
            />
            <span className="min-w-0 wrap-anywhere">{m.note ? m.note.text : m.task.title}</span>
          </span>
        ))}
        {all.length > most && (
          <span className="block ps-5.5 text-meta text-muted">{words.matters.more(all.length - most)}</span>
        )}
      </button>
    )
  })
}

/** A task of OpenTodo to say that it is about someone, found by its words. */
export function TaskDialog({ person: p, onClose }: { person: Who; onClose: () => void }) {
  const { words, act } = useApp()
  const [typed, setTyped] = useState('')
  const { data } = useLoad('open tasks', () => api.tasks())
  const q = typed.trim().toLowerCase()
  const free = data?.tasks.filter((t) => !t.with.some((w) => w.id === p.id))
  const list = free?.filter((t) => t.title.toLowerCase().includes(q)).slice(0, 40)
  return (
    <Dialog title={words.matters.link} words={words} onClose={onClose}>
      {data && !data.tasks.length ? (
        <>
          <p className="text-body text-muted">{words.matters.noTasks}</p>
          <div className="flex justify-end">
            <Button
              variant="primary"
              onClick={() => {
                onClose()
                go('/settings/opentodo')
              }}
            >
              OpenTodo
            </Button>
          </div>
        </>
      ) : (
        <>
          <p className="text-body text-muted">{words.matters.linkLine(p.name)}</p>
          <input
            className="ui-input"
            type="search"
            aria-label={words.matters.find}
            placeholder={words.matters.find}
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            autoComplete="off"
            data-focus
          />
          <ul className="-mx-2 h-72 overflow-y-auto">
            {list?.map((t) => (
              <li key={t.id}>
                <button
                  type="button"
                  onClick={() =>
                    void act(api.linkTask(p.id, t.id, true), words.matters.linked(p.name)).then((d) => d && onClose())
                  }
                  className="flex min-h-10 w-full cursor-pointer items-center gap-3 rounded-control px-2 py-1.5 text-start text-body text-default hover:bg-hover max-lg:min-h-11"
                >
                  <span className="min-w-0 flex-1 wrap-anywhere">{t.title}</span>
                  {t.with.length > 0 && (
                    <span className="shrink-0 text-meta text-muted">{t.with.map((w) => first(w.name)).join(', ')}</span>
                  )}
                </button>
              </li>
            ))}
            {list && !list.length && <li className="px-2 py-2 text-body text-muted">{words.noResults}</li>}
          </ul>
        </>
      )}
    </Dialog>
  )
}
