import { useState, type FormEvent } from 'react'
import { api, type Note, type NoteEdit, type NoteKind } from '../api'
import { between, near } from '../app/day'
import { go } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Dialog, Field, Icon, Select, Switch } from '../ui'
import { Avatar } from './Avatar'

/** Something to keep in mind of someone. What can be done has a round box: a promise kept, something talked about, a
 * present given. What is remembered has none. */
export function NoteRow({ note: n, named = false }: { note: Note; named?: boolean }) {
  const { words, today, act, personOf } = useApp()
  const [editing, setEditing] = useState(false)
  const who = named ? personOf(n.person) : undefined
  const label = words.note.did[n.kind as 'next' | 'promise' | 'gift']
  return (
    <li className="group flex items-start gap-3 px-4 py-2.5">
      {n.kind !== 'remember' && (
        <button
          type="button"
          role="checkbox"
          aria-checked={!!n.done}
          aria-label={`${label}: ${n.text}`}
          onClick={() =>
            void act(
              api.editNote(n.id, { done: !n.done }),
              n.done ? words.note.open : words.note.done[n.kind as 'next'],
            )
          }
          className={`relative mt-0.5 grid size-[1.125rem] shrink-0 cursor-pointer place-items-center rounded-full border transition-colors after:absolute after:-inset-3 ${n.done ? 'border-accent bg-accent text-on-accent' : 'border-strong text-transparent hover:border-accent hover:text-accent'}`}
        >
          <Icon name="check" size="xs" />
        </button>
      )}
      <div className="min-w-0 flex-1">
        <p
          className={`text-body wrap-anywhere whitespace-pre-line ${n.done ? 'text-muted line-through' : 'text-default'}`}
        >
          {n.topic && <span className="me-1.5 text-muted">{n.topic}</span>}
          {n.text}
        </p>
        <p className="flex flex-wrap items-center gap-x-2.5 gap-y-1 text-meta text-muted empty:hidden">
          {who && (
            <button
              type="button"
              onClick={() => go(`/people/${who.id}`)}
              className="inline-flex cursor-pointer items-center gap-1.5 hover:text-default"
            >
              <Avatar of={who} size="xs" /> {who.name}
            </button>
          )}
          {n.kind === 'promise' && !named && (
            <span>{n.who === 'them' ? words.promise.theirs : words.promise.mine}</span>
          )}
          {n.day && (
            <span>
              {between(today, n.day) < 0 && !n.done ? words.promise.was(near(n.day, today)) : near(n.day, today)}
            </span>
          )}
          {n.url && (
            <a
              href={n.url}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1 text-accent hover:underline"
            >
              <Icon name="link" size="xs" /> {hostOf(n.url)}
            </a>
          )}
          {n.task && (
            <a
              href={n.task}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1 hover:text-default"
            >
              <Icon name="external-link" size="xs" /> OpenTodo
            </a>
          )}
          {n.private && <Icon name="lock" size="xs" label={words.private.label} />}
        </p>
      </div>
      <button
        type="button"
        aria-label={`${words.change}: ${n.text}`}
        onClick={() => setEditing(true)}
        className="-me-2 grid size-7 shrink-0 cursor-pointer place-items-center rounded-control text-muted opacity-0 group-hover:opacity-100 hover:bg-hover hover:text-default focus-visible:opacity-100 pointer-coarse:opacity-100"
      >
        <Icon name="pencil" size="xs" />
      </button>
      {editing && <NoteDialog note={n} onClose={() => setEditing(false)} />}
    </li>
  )
}

const hostOf = (url: string) => {
  try {
    return new URL(url).host.replace(/^www\./, '')
  } catch {
    return url
  }
}

/** A note to write or to change. */
export function NoteDialog({
  note,
  person,
  kind: first = 'remember',
  start,
  onClose,
}: {
  note?: Note
  person?: number
  kind?: NoteKind
  start?: { text?: string; url?: string }
  onClose: () => void
}) {
  const { words, act } = useApp()
  const [kind, setKind] = useState<NoteKind>(note?.kind ?? first)
  const [hidden, setHidden] = useState(note?.private ?? false)
  const [busy, setBusy] = useState(false)

  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    const text = (name: string) => String(f.get(name) ?? '').trim()
    const edit: NoteEdit = {
      kind,
      text: text('text'),
      private: hidden,
      ...(kind === 'remember' && { topic: text('topic') }),
      ...(kind === 'promise' && { who: text('who') as 'me' | 'them', day: text('day') }),
      ...((kind === 'gift' || kind === 'next') && { url: text('url') }),
    }
    setBusy(true)
    const done = await act(note ? api.editNote(note.id, edit) : api.addNote(person!, edit), words.saved)
    setBusy(false)
    if (done) onClose()
  }
  return (
    <Dialog title={note ? words.note.change : words.note.add[kind]} words={words} onClose={onClose}>
      <form className="flex flex-col gap-4" onSubmit={(e) => void save(e)}>
        <div className="flex flex-col gap-1.5">
          <label htmlFor="note-text" className="sr-only">
            {words.capture.text}
          </label>
          <textarea
            id="note-text"
            name="text"
            data-focus
            required
            rows={2}
            maxLength={5000}
            defaultValue={note?.text ?? start?.text}
            placeholder={words.note.hint[kind]}
            className="ui-input [field-sizing:content] max-h-72 min-h-16 resize-y"
          />
        </div>
        {note && (
          <div className="flex flex-col gap-1.5">
            <label htmlFor="note-kind" className="text-meta font-medium">
              {words.capture.kind}
            </label>
            <Select id="note-kind" value={kind} onChange={(e) => setKind(e.target.value as NoteKind)}>
              {(['remember', 'next', 'promise', 'gift'] as const).map((k) => (
                <option key={k} value={k}>
                  {words.capture.kinds[k]}
                </option>
              ))}
            </Select>
          </div>
        )}
        {kind === 'remember' && (
          <Field
            label={words.note.topic}
            name="topic"
            defaultValue={note?.topic}
            placeholder={words.note.topicHint}
            maxLength={60}
            autoComplete="off"
          />
        )}
        {kind === 'promise' && (
          <div className="grid grid-cols-2 gap-3">
            <div className="flex flex-col gap-1.5">
              <label htmlFor="note-who" className="text-meta font-medium">
                {words.promise.who}
              </label>
              <Select id="note-who" name="who" defaultValue={note?.who ?? 'me'}>
                <option value="me">{words.promise.mine}</option>
                <option value="them">{words.promise.theirs}</option>
              </Select>
            </div>
            <Field label={words.promise.by} name="day" type="date" defaultValue={note?.day} />
          </div>
        )}
        {(kind === 'gift' || kind === 'next') && (
          <Field
            label={words.note.link}
            name="url"
            type="url"
            defaultValue={note?.url ?? start?.url}
            placeholder="https://"
            maxLength={2000}
          />
        )}
        <Switch checked={hidden} onChange={setHidden} label={words.private.label} description={words.private.note} />
        <div className="flex items-center justify-between gap-2">
          {note ? (
            <Button
              variant="danger"
              onClick={() => void act(api.removeNote(note.id), words.note.removed).then((d) => d && onClose())}
            >
              {words.remove}
            </Button>
          ) : (
            <span />
          )}
          <Button variant="primary" type="submit" disabled={busy}>
            {words.save}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
