import { useRef, useState, type FormEvent } from 'react'
import { api, type Moment, type MomentEdit, type Who } from '../api'
import { lang } from '../app/day'
import { useApp } from '../app/useApp'
import { Button, Dialog, Field, Icon, Select, Switch } from '../ui'
import { LIFE, momentIcon, momentName } from './kinds'
import { PhotoField } from './Photos'
import { PeoplePicker } from './PeoplePicker'

/** A moment to write down, or one to change: what it was, with whom, when, and what is worth remembering of it. With
 * life, it is something that changed in theirs, of which the year may be all that is known. */
export function MomentDialog({
  moment,
  people = [],
  kind,
  text: start,
  life = moment?.life ?? false,
  onClose,
}: {
  moment?: Moment
  people?: Who[]
  kind?: string
  /** What to begin with. */
  text?: string
  life?: boolean
  onClose: () => void
}) {
  const { words, today, choices, act, status } = useApp()
  const [k, setK] = useState(moment?.kind ?? kind ?? (life ? 'home' : 'met'))
  const [who, setWho] = useState<Who[]>(moment?.with ?? people)
  const [hidden, setHidden] = useState(moment?.private ?? false)
  const [kept, setKept] = useState(moment?.photos ?? [])
  const [chosen, setChosen] = useState<Blob[]>([])
  /** What a try that broke off had already written, so that the next one goes on from there. */
  const written = useRef<{ id?: number; photos: Set<Blob>; changes: number[] }>({ photos: new Set(), changes: [] })
  const [busy, setBusy] = useState(false)
  const kinds: readonly string[] = life
    ? LIFE
    : [...(choices?.moments ?? ['met', 'call', 'message', 'other']), ...(choices?.kinds.map((x) => x.id) ?? [])]

  /** The moment, then what changed of its photos: together they are one thing to undo. */
  async function write(edit: MomentEdit) {
    const { photos, changes } = written.current
    const known = moment?.id ?? written.current.id
    const done = await (known ? api.editMoment(known, edit) : api.addMoment(edit))
    const id = known ?? done.id!
    written.current.id = id
    changes.push(done.change)
    for (const p of moment?.photos ?? [])
      if (!kept.includes(p)) changes.push((await api.removeMomentPhoto(p.id)).change)
    for (const b of chosen.filter((x) => !photos.has(x))) {
      changes.push((await api.addMomentPhoto(id, b)).change)
      photos.add(b)
    }
    return { changes: changes.filter(Boolean) }
  }

  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    const text = (name: string) => String(f.get(name) ?? '').trim()
    const edit = {
      kind: k,
      people: who.map((p) => p.id),
      day: life ? [text('year'), text('month'), text('month') && text('of')].filter(Boolean).join('-') : text('day'),
      ...(!life && { time: text('time') }),
      place: text('place'),
      text: text('text'),
      private: hidden,
    }
    setBusy(true)
    const done = await act(write(edit), moment ? words.saved : life ? words.life.kept : words.moment.kept)
    setBusy(false)
    if (done) onClose()
  }

  return (
    <Dialog
      title={life ? (moment ? words.life.change : words.life.add) : moment ? words.moment.change : words.moment.add}
      words={words}
      onClose={onClose}
    >
      <form className="flex flex-col gap-4" onSubmit={(e) => void save(e)}>
        <div role="radiogroup" aria-label={words.moment.kind} className="flex flex-wrap gap-1.5">
          {kinds.map((x) => (
            <label
              key={x}
              className="flex min-h-8 cursor-pointer items-center gap-1.5 rounded-full border border-default px-3 text-meta text-muted has-checked:border-accent has-checked:bg-accent-soft has-checked:font-medium has-checked:text-on-accent-soft has-focus-visible:ring-2 has-focus-visible:ring-focus max-lg:min-h-10"
            >
              <input
                type="radio"
                name="kind"
                className="sr-only"
                checked={k === x}
                onChange={() => setK(x)}
                {...(k === x && { 'data-focus': '' })}
              />
              <Icon name={momentIcon(x)} size="xs" />
              {momentName(x, words, choices)}
            </label>
          ))}
        </div>
        <PeoplePicker label={life ? words.life.whose : words.moment.with} value={who} onChange={setWho} />
        <div className="flex flex-col gap-1.5">
          <label htmlFor="moment-text" className="text-meta font-medium text-default">
            {life ? words.life.text : words.moment.text}
          </label>
          <textarea
            id="moment-text"
            name="text"
            rows={3}
            maxLength={10000}
            defaultValue={moment?.text ?? start}
            placeholder={life ? words.life.textHint : words.moment.textHint}
            className="ui-input resize-y [field-sizing:content] max-h-72 min-h-20"
          />
        </div>
        {life ? (
          <When day={moment?.day ?? today.slice(0, 7)} />
        ) : (
          <div className="grid grid-cols-2 gap-3">
            <Field label={words.day.label} name="day" type="date" defaultValue={moment?.day ?? today} required />
            <Field label={words.moment.time} name="time" type="time" defaultValue={moment?.time} />
          </div>
        )}
        <Field
          label={words.moment.place}
          name="place"
          defaultValue={moment?.place}
          maxLength={200}
          autoComplete="off"
        />
        {!status.demo && <PhotoField kept={kept} chosen={chosen} onKept={setKept} onChosen={setChosen} />}
        <Switch checked={hidden} onChange={setHidden} label={words.private.label} description={words.private.moment} />
        <div className="flex items-center justify-between gap-2">
          {moment ? (
            <Button
              variant="danger"
              onClick={() => void act(api.removeMoment(moment.id), words.moment.removed).then((d) => d && onClose())}
            >
              {words.remove}
            </Button>
          ) : (
            <span />
          )}
          <Button variant="primary" type="submit" disabled={busy || !who.length}>
            {words.save}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

/** A year, and its month and day for who knows them. */
function When({ day }: { day: string }) {
  const { words } = useApp()
  const [year, month = '', of = ''] = day.split('-')
  const [m, setM] = useState(month)
  return (
    <fieldset>
      <legend className="mb-1.5 text-meta font-medium">{words.life.when}</legend>
      <div className="flex gap-2">
        <input
          name="year"
          aria-label={words.life.year}
          placeholder={words.life.year}
          inputMode="numeric"
          pattern="[0-9]{4}"
          required
          className="ui-input w-24! shrink-0"
          defaultValue={year}
        />
        <Select
          name="month"
          className="min-w-0"
          aria-label={words.dates.month}
          value={m}
          onChange={(e) => setM(e.target.value)}
        >
          <option value="">{words.life.noMonth}</option>
          {Array.from({ length: 12 }, (_, i) => (
            <option key={i} value={String(i + 1).padStart(2, '0')}>
              {new Date(2024, i, 1).toLocaleDateString(lang(), { month: 'long' })}
            </option>
          ))}
        </Select>
        <Select name="of" aria-label={words.dates.day} disabled={!m} className="w-28! shrink-0" defaultValue={of}>
          <option value="">{words.life.noDay}</option>
          {Array.from({ length: 31 }, (_, i) => (
            <option key={i} value={String(i + 1).padStart(2, '0')}>
              {i + 1}
            </option>
          ))}
        </Select>
      </div>
    </fieldset>
  )
}
