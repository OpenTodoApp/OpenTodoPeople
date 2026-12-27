import { useCallback, useEffect, useId, useRef, useState, type KeyboardEvent } from 'react'
import { api, type Captured, type CapturedKind, type Who } from '../api'
import { useApp } from '../app/useApp'
import { lang, near, yearDay } from '../app/day'
import { reach } from '../offline/reach'
import { nameOne, unanswered, writeLater } from '../offline/written'
import { Button, Icon, type IconName } from '../ui'
import { Avatar } from './Avatar'
import { momentIcon, momentName } from './kinds'

const icons: Record<CapturedKind, IconName> = {
  moment: 'users',
  promise: 'handshake',
  remember: 'lightbulb',
  next: 'message-square',
  gift: 'gift',
  birthday: 'cake',
}
export const KINDS = Object.keys(icons) as CapturedKind[]
const WAIT = 250

/** The one field that takes anything about anyone: a sentence, and under it what was understood, while it is written.
 * Return keeps what is on the screen; each thing understood can be corrected before. It is read by the server, without
 * an AI; with one, a button reads it better. */
export function Capture({
  about,
  start = '',
  focus = false,
  day,
  onKept,
}: {
  /** Who it is about when nobody is named. */
  about?: Who
  start?: string
  focus?: boolean
  /** The day it was written, when that is not today. */
  day?: string
  onKept?: () => void
}) {
  const { words, status, act, fail, note } = useApp()
  const [text, setText] = useState(start)
  const [items, setItems] = useState<Captured[]>([])
  /** The text the items are of. */
  const read = useRef('')
  const [busy, setBusy] = useState<'keep' | 'ai' | null>(null)
  const [problem, setProblem] = useState('')
  const field = useRef<HTMLTextAreaElement>(null)
  const id = useId()
  const aboutId = about?.id

  const look = useCallback(
    async (what: string, ai = false) => {
      const said = what.trim()
      if (!said) {
        read.current = ''
        setItems([])
        return []
      }
      const got = (await api.capture(said, aboutId ? [aboutId] : [], lang(), ai, day)).items
      read.current = what
      setItems(got)
      return got
    },
    [aboutId, day],
  )

  // While it is written, a moment after the last letter. An answer to an older text is left alone.
  useEffect(() => {
    if (text === read.current) return
    let gone = false
    const t = setTimeout(() => {
      const said = text.trim()
      if (!said) return setItems([])
      api.capture(said, aboutId ? [aboutId] : [], lang(), false, day).then(
        (r) => {
          if (gone) return
          read.current = text
          setItems(r.items)
        },
        () => {}, // keeping it says what is wrong
      )
    }, WAIT)
    return () => {
      gone = true
      clearTimeout(t)
    }
  }, [text, aboutId, day])

  function done() {
    setText('')
    setItems([])
    read.current = ''
    onKept?.()
  }
  /** Without a server the sentence waits on this device, where that is allowed. */
  function later(id: string, seen?: Captured[]) {
    if (!writeLater({ id, text: text.trim(), about, day, items: seen })) return false
    note(words.capture.later)
    done()
    return true
  }
  async function keep() {
    if (!text.trim() || busy) return
    setProblem('')
    const id = nameOne()
    if (reach() !== 'server' && later(id)) return
    setBusy('keep')
    try {
      const all = read.current === text ? items : await look(text)
      const who = (i: Captured) => i.people.length + i.new.length > 0
      if (!all.length || !all.every((i) => who(i) || i.unsure.length)) return setProblem(words.capture.who)
      const unsure = all.find((i) => i.unsure.length)
      if (unsure) return setProblem(words.capture.which(unsure.unsure[0].word))
      const sent = api.saveCapture(all, id)
      if ((await sent.then(() => false, unanswered)) && later(id, all)) return
      if (await act(sent, words.capture.kept(all.length))) done()
    } catch (e) {
      if (!(unanswered(e) && later(id))) fail(e)
    } finally {
      setBusy(null)
    }
  }
  async function better() {
    setBusy('ai')
    setProblem('')
    try {
      await look(text, true)
    } catch (e) {
      fail(e)
    } finally {
      setBusy(null)
    }
  }
  function onKeyDown(e: KeyboardEvent) {
    if (e.key !== 'Enter' || e.shiftKey || e.nativeEvent.isComposing) return
    e.preventDefault()
    void keep()
  }
  const change = (i: number, c: Captured | null) => {
    setProblem('')
    setItems((list) => (c ? list.map((x, j) => (j === i ? c : x)) : list.filter((_, j) => j !== i)))
  }

  return (
    <div
      className="rounded-surface border border-default bg-surface transition-shadow focus-within:border-focus focus-within:shadow-2 max-lg:rounded-phone-card"
      data-holds-notice={text ? '' : undefined}
    >
      <div className="flex items-start gap-1 p-2">
        <label htmlFor={id} className="sr-only">
          {about ? words.capture.about(about.name) : words.capture.title}
        </label>
        <textarea
          ref={field}
          id={id}
          data-focus={focus ? '' : undefined}
          autoFocus={focus}
          rows={1}
          maxLength={2000}
          value={text}
          placeholder={about ? words.capture.hintAbout : words.capture.hint}
          onChange={(e) => {
            setText(e.target.value)
            setProblem('')
          }}
          onKeyDown={onKeyDown}
          aria-describedby={problem ? `${id}-problem` : undefined}
          className="[field-sizing:content] max-h-48 min-h-9 min-w-0 flex-1 resize-none bg-transparent px-2 py-2 text-body text-default outline-none placeholder:text-faint"
        />
        {text.trim() && (
          <>
            {status.ai && (
              <Button
                variant="ghost"
                className="ui-btn--icon"
                aria-label={words.capture.better}
                aria-busy={busy === 'ai'}
                disabled={!!busy}
                onClick={() => void better()}
              >
                <Icon
                  name="wand-sparkles"
                  className={busy === 'ai' ? 'animate-pulse motion-reduce:animate-none' : ''}
                />
              </Button>
            )}
            <Button variant="primary" disabled={!!busy} onClick={() => void keep()}>
              {words.keep}
            </Button>
          </>
        )}
      </div>
      {problem && (
        <p id={`${id}-problem`} role="alert" className="px-4 pb-3 text-meta text-danger">
          {problem}
        </p>
      )}
      {items.length > 0 && text.trim() && (
        <ul
          aria-label={words.capture.understood}
          aria-live="polite"
          className="divide-y divide-soft border-t border-soft"
        >
          {items.map((it, i) => (
            <Understood key={i} item={it} onChange={(c) => change(i, c)} />
          ))}
        </ul>
      )}
    </div>
  )
}

/** One thing understood, each part of it a control: what it is, about whom, when, and the words kept. */
function Understood({ item, onChange }: { item: Captured; onChange: (item: Captured | null) => void }) {
  const { words, today, personOf, choices } = useApp()
  const quiet = 'ui-input--quiet ui-input min-h-7 max-w-full truncate py-0 text-meta font-medium max-lg:min-h-9'
  const day = item.day ?? (item.kind === 'moment' ? today : '')
  return (
    <li className="flex items-start gap-2.5 py-2 ps-3 pe-2">
      <span className="mt-1 grid size-6 shrink-0 place-items-center rounded-full bg-accent-soft text-on-accent-soft">
        <Icon name={item.kind === 'moment' ? momentIcon(item.moment ?? 'other') : icons[item.kind]} size="xs" />
      </span>
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-x-1 gap-y-1 text-meta">
          <select
            aria-label={words.capture.kind}
            value={item.kind === 'moment' ? `moment ${item.moment ?? 'other'}` : item.kind}
            onChange={(e) => {
              const [kind, moment] = e.target.value.split(' ')
              onChange({ ...item, kind: kind as CapturedKind, moment })
            }}
            className={quiet}
          >
            <optgroup label={words.capture.kinds.moment}>
              {[
                ...(choices?.moments ?? ['met', 'call', 'message', 'other']),
                ...(choices?.kinds.map((k) => k.id) ?? []),
              ].map((m) => (
                <option key={m} value={`moment ${m}`}>
                  {momentName(m, words, choices)}
                </option>
              ))}
            </optgroup>
            {KINDS.filter((k) => k !== 'moment').map((k) => (
              <option key={k} value={k}>
                {words.capture.kinds[k]}
              </option>
            ))}
          </select>
          {item.people.map((p) => {
            const who = personOf(p)
            return (
              who && (
                <Chosen
                  key={p}
                  label={who.name}
                  onRemove={() => onChange({ ...item, people: item.people.filter((x) => x !== p) })}
                >
                  <Avatar of={who} size="xs" />
                </Chosen>
              )
            )
          })}
          {item.unsure.map((u) => (
            <select
              key={u.word}
              aria-label={words.capture.which(u.word)}
              value=""
              onChange={(e) =>
                onChange({
                  ...item,
                  people: [...item.people, Number(e.target.value)],
                  unsure: item.unsure.filter((x) => x !== u),
                })
              }
              className={`${quiet} rounded-full border-dashed border-input text-default`}
            >
              <option value="">{words.capture.which(u.word)}</option>
              {u.ids.map((x) => (
                <option key={x} value={x}>
                  {personOf(x)?.name}
                </option>
              ))}
            </select>
          ))}
          {item.new.map((n) => (
            <Chosen
              key={n}
              label={words.capture.adds(n)}
              dashed
              onRemove={() => onChange({ ...item, new: item.new.filter((x) => x !== n) })}
            >
              <Icon name="user-plus" size="xs" className="ms-1" />
            </Chosen>
          ))}
          {item.kind === 'promise' && (
            <select
              aria-label={words.promise.who}
              value={item.who ?? 'me'}
              onChange={(e) => onChange({ ...item, who: e.target.value as 'me' | 'them' })}
              className={quiet}
            >
              <option value="me">{words.promise.mine}</option>
              <option value="them">{words.promise.theirs}</option>
            </select>
          )}
          {item.kind === 'birthday' && item.on && (
            <span className="px-1.5 text-default">{yearDay(parseOn(item.on))}</span>
          )}
          {(item.kind === 'moment' || item.kind === 'promise') && (
            <label className="relative inline-flex min-h-7 cursor-pointer items-center rounded-control px-1.5 text-muted focus-within:ring-2 focus-within:ring-focus hover:bg-hover max-lg:min-h-9">
              {day ? near(day, today) : words.promise.noDay}
              <input
                type="date"
                aria-label={words.day.label}
                value={day}
                onChange={(e) => onChange({ ...item, day: e.target.value || undefined })}
                onClick={(e) => e.currentTarget.showPicker?.()}
                className="absolute inset-0 cursor-pointer opacity-0"
              />
            </label>
          )}
        </div>
        {item.kind !== 'birthday' && (
          <input
            aria-label={words.capture.text}
            value={item.text}
            maxLength={2000}
            placeholder={words.capture.noText}
            onChange={(e) => onChange({ ...item, text: e.target.value })}
            className="mt-0.5 w-full bg-transparent px-1.5 py-0.5 text-body text-default outline-none placeholder:text-faint focus:bg-sunken max-lg:min-h-9"
          />
        )}
      </div>
      <Button
        variant="ghost"
        size="sm"
        className="ui-btn--icon"
        aria-label={words.capture.leaveOut}
        onClick={() => onChange(null)}
      >
        <Icon name="x" size="xs" />
      </Button>
    </li>
  )
}

/** "--04-12" or "1986-04-12" as a day of the year. */
export function parseOn(on: string): { month: number; day: number; year?: number } {
  const [, y, m, d] = /^(?:(\d{4})|-)-(\d\d)-(\d\d)$/.exec(on) ?? []
  return { month: Number(m) || 1, day: Number(d) || 1, ...(y && { year: Number(y) }) }
}

function Chosen({
  label,
  dashed = false,
  onRemove,
  children,
}: {
  label: string
  dashed?: boolean
  onRemove: () => void
  children: React.ReactNode
}) {
  const { words } = useApp()
  return (
    <span
      className={`inline-flex max-w-full items-center gap-1 rounded-full py-0.5 ps-0.5 pe-0.5 text-default ${dashed ? 'border border-dashed border-input' : 'bg-sunken'}`}
    >
      {children}
      <span className="truncate">{label}</span>
      <button
        type="button"
        aria-label={words.takeOut(label)}
        onClick={onRemove}
        className="grid size-5 shrink-0 cursor-pointer place-items-center rounded-full text-muted hover:bg-hover hover:text-default"
      >
        <Icon name="x" size="xs" />
      </button>
    </span>
  )
}
