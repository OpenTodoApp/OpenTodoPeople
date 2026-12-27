import { useState, type FormEvent } from 'react'
import { api, OPEN, Refusal, type Matter, type OpenTask, type PersonView } from '../api'
import { near } from '../app/day'
import { useLoad } from '../app/data'
import { Page, Part } from '../app/Page'
import { go } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Icon } from '../ui'
import { byDay, first, MatterRows, partOf, partOfTask } from './Matters'
import { MomentDialog } from './MomentDialog'
import { MomentRow } from './MomentRow'

/** What to have in front while talking with someone: what to bring up, what to ask for, what to give, each ticked as it
 * is said. At the end, the moment is kept with what was talked about already written. */
export function TalkPage({ id }: { id: number }) {
  const { words } = useApp()
  const { data, failed } = useLoad(`person ${id}`, () => api.person(id))
  if (!data)
    return (
      <Page title={failed ? words.person.gone : ''} from={`/people/${id}`}>
        {failed ? (
          <p className="text-body text-muted">
            {failed instanceof Refusal && failed.status === 404 ? words.person.goneLine : words.offline}
          </p>
        ) : null}
      </Page>
    )
  return <Talk view={data} />
}

function Talk({ view }: { view: PersonView }) {
  const { words, today, act } = useApp()
  const p = view.person
  const [began] = useState(() => new Date().toISOString())
  /** The tasks ticked here, which are no longer among the open ones. */
  const [ticked, setTicked] = useState<OpenTask[]>([])
  const [adding, setAdding] = useState('')
  const [keeping, setKeeping] = useState(false)

  const said = p.notes.filter((n) => n.done && n.done >= began && partOf(n))
  const of = (kind: (typeof OPEN)[number]): Matter[] => [
    ...[
      ...p.notes.filter((n) => partOf(n) === kind && !n.done).map((note) => ({ note })),
      ...view.tasks
        .filter((t) => !t.done && partOfTask(t) === kind && !ticked.some((x) => x.id === t.id))
        .map((task) => ({ task })),
    ].sort(byDay),
    ...said.filter((n) => partOf(n) === kind).map((note) => ({ note })),
    ...ticked.filter((t) => partOfTask(t) === kind).map((t) => ({ task: { ...t, done: true } })),
  ]
  const parts = { talk: of('talk'), waiting: of('waiting'), mine: of('mine') }
  const next = view.appointments[0]
  const last = view.moments[0]
  const about = [...said.map((n) => n.text), ...ticked.map((t) => t.title)].join('\n')

  async function add(e: FormEvent) {
    e.preventDefault()
    const text = adding.trim()
    if (text && (await act(api.addNote(p.id, { kind: 'next', text })))) setAdding('')
  }
  return (
    <Page
      title={words.matters.with(p.name)}
      line={
        next
          ? [next.title, next.day === today ? '' : near(next.day, today), next.time, next.place]
              .filter(Boolean)
              .join(' · ')
          : last && words.day.last(near(last.day, today))
      }
      help="matters"
      from={`/people/${p.id}`}
      actions={
        <Button variant="primary" onClick={() => setKeeping(true)}>
          <Icon name="check" size="xs" /> {words.matters.end}
        </Button>
      }
    >
      <Part title={words.matters.of.talk(first(p.name))}>
        {parts.talk.length > 0 && (
          <MatterRows list={parts.talk} of={p} onTicked={(t, on) => setTicked((l) => swap(l, t, on))} />
        )}
        <form className="flex items-center gap-2 px-4 py-2" onSubmit={(e) => void add(e)}>
          <Icon name="plus" size="xs" className="text-muted" />
          <input
            className="min-h-9 min-w-0 flex-1 bg-transparent text-body text-default outline-none placeholder:text-muted"
            aria-label={words.matters.add}
            placeholder={words.matters.add}
            value={adding}
            onChange={(e) => setAdding(e.target.value)}
            maxLength={5000}
            enterKeyHint="done"
            autoComplete="off"
          />
          {adding.trim() && (
            <Button size="sm" type="submit">
              {words.add}
            </Button>
          )}
        </form>
      </Part>
      {(['waiting', 'mine'] as const).map(
        (kind) =>
          parts[kind].length > 0 && (
            <Part key={kind} title={words.matters.of[kind](first(p.name))}>
              <MatterRows list={parts[kind]} of={p} onTicked={(t, on) => setTicked((l) => swap(l, t, on))} />
            </Part>
          ),
      )}
      {p.notes.some((n) => n.kind === 'remember') && (
        <Part title={words.sections.remember}>
          <MatterRows list={p.notes.filter((n) => n.kind === 'remember').map((note) => ({ note }))} of={p} />
        </Part>
      )}
      {last && (
        <Part title={words.matters.last}>
          <ul className="divide-y divide-soft">
            {view.moments.slice(0, 2).map((m) => (
              <MomentRow key={m.id} moment={m} of={p.id} />
            ))}
          </ul>
        </Part>
      )}
      <p className="mt-8 text-center">
        <Button variant="link" onClick={() => go(`/people/${p.id}`)}>
          {words.matters.page(first(p.name))}
        </Button>
      </p>
      {keeping && <MomentDialog people={[p]} text={about} onClose={() => setKeeping(false)} />}
    </Page>
  )
}

const swap = (list: OpenTask[], t: OpenTask, on: boolean) => [...list.filter((x) => x.id !== t.id), ...(on ? [t] : [])]
