import { useId, useState, type FormEvent, type ReactNode } from 'react'
import { api, type Dossier, type Person, type PersonEdit, type Way } from '../api'
import { RHYTHMS, rhythm } from '../app/day'
import { go } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Dialog, Field, HUES, Icon, Notice, Select, Switch } from '../ui'
import { Avatar } from './Avatar'
import { wayKind } from './kinds'

const zones = (): string[] => {
  try {
    return Intl.supportedValuesOf('timeZone')
  } catch {
    return []
  }
}

/** Someone new, with as little as a name, or everything about who they are. What they lived together and what to
 * remember is on their page. */
export function PersonDialog({
  person,
  name = '',
  circle,
  onClose,
}: {
  person?: Dossier
  name?: string
  circle?: number
  onClose: () => void
}) {
  const { words, circles, fields, choices, act } = useApp()
  const id = useId()
  const [ways, setWays] = useState<Way[]>(person?.ways ?? [])
  const [mine, setMine] = useState<number[]>(person?.circles ?? (circle ? [circle] : []))
  const [hidden, setHidden] = useState(person?.private ?? false)
  const [hue, setHue] = useState<string>(person?.hue ?? '')
  const [more, setMore] = useState(!!person)
  const [busy, setBusy] = useState(false)
  const [alike, setAlike] = useState<{ id: number; people: Person[] } | null>(null)
  const kinds = ['phone', 'email', 'address', 'link', ...(choices?.services ?? [])]
  const born = person?.dates.find((d) => d.kind === 'birthday')

  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    const text = (n: string) => String(f.get(n) ?? '').trim()
    const edit: PersonEdit = {
      name: text('name'),
      circles: mine,
      private: hidden,
      ways: ways.filter((w) => w.value.trim()),
      ...(hue && { hue }),
    }
    // Only what is on the screen: a part never opened says nothing.
    for (const k of [
      'nickname',
      'pronouns',
      'work',
      'role',
      'place',
      'timezone',
      'about',
      'howMet',
      'metOn',
      'diedOn',
    ] as const)
      if (f.has(k)) edit[k] = text(k)
    if (f.has('interests'))
      edit.interests = text('interests')
        .split(/[,;\n]/)
        .map((s) => s.trim())
        .filter(Boolean)
    if (f.has('rhythm')) edit.rhythm = Number(text('rhythm'))
    if (f.has('day')) {
      const [month, day, year] = [text('month'), text('day'), text('year')]
      const two = (s: string) => s.padStart(2, '0')
      edit.birthday = month && day ? `${year ? year.padStart(4, '0') : '-'}-${two(month)}-${two(day)}` : ''
    }
    if (fields.some((x) => f.has(`field-${x.id}`)))
      edit.fields = Object.fromEntries(fields.map((x) => [x.id, text(`field-${x.id}`)]))
    setBusy(true)
    if (person) {
      const done = await act(api.editPerson(person.id, edit), words.saved)
      setBusy(false)
      if (done) onClose()
      return
    }
    const made = await act(api.addPerson(edit), words.person.added(edit.name!))
    setBusy(false)
    if (!made) return
    if (made.alike.length) return setAlike({ id: made.id, people: made.alike })
    onClose()
    go(`/people/${made.id}`)
  }

  if (alike)
    return (
      <Dialog title={words.person.alike} words={words} onClose={onClose}>
        <p className="text-body text-muted">{words.person.alikeLine}</p>
        <ul className="divide-y divide-soft rounded-card border border-soft">
          {alike.people.map((p) => (
            <li key={p.id} className="flex items-center gap-3 px-3 py-2">
              <Avatar of={p} />
              <span className="min-w-0 flex-1 text-body">
                <span className="block truncate text-strong">{p.name}</span>
                <span className="block truncate text-meta text-muted">
                  {[p.work, p.place].filter(Boolean).join(' · ')}
                </span>
              </span>
              <Button
                size="sm"
                onClick={() =>
                  void act(api.merge(p.id, alike.id), words.tidy.merged).then((d) => {
                    if (!d) return
                    onClose()
                    go(`/people/${p.id}`)
                  })
                }
              >
                {words.person.same}
              </Button>
            </li>
          ))}
        </ul>
        <div className="flex justify-end">
          <Button
            variant="primary"
            data-focus
            onClick={() => {
              onClose()
              go(`/people/${alike.id}`)
            }}
          >
            {words.person.another}
          </Button>
        </div>
      </Dialog>
    )

  return (
    <Dialog title={person ? words.person.edit : words.person.add} words={words} onClose={onClose} wide={more}>
      <form className="flex flex-col gap-6" onSubmit={(e) => void save(e)}>
        <Group>
          <Field
            label={words.nameLabel}
            name="name"
            defaultValue={person?.name ?? name}
            required
            maxLength={200}
            autoComplete="off"
            data-focus
          />
          {more && (
            <Field
              label={words.person.nickname}
              name="nickname"
              defaultValue={person?.nickname}
              maxLength={200}
              autoComplete="off"
            />
          )}
          {!more && (
            <Field
              label={words.person.howMet}
              name="howMet"
              maxLength={2000}
              placeholder={words.person.howMetHint}
              autoComplete="off"
            />
          )}
          {more && (
            <>
              <Field
                label={words.person.pronouns}
                name="pronouns"
                defaultValue={person?.pronouns}
                maxLength={60}
                autoComplete="off"
              />
              <Field
                label={words.person.place}
                name="place"
                defaultValue={person?.place}
                maxLength={200}
                autoComplete="off"
              />
              <Field
                label={words.person.role}
                name="role"
                defaultValue={person?.role}
                maxLength={200}
                autoComplete="off"
              />
              <Field
                label={words.person.work}
                name="work"
                defaultValue={person?.work}
                maxLength={200}
                autoComplete="off"
              />
            </>
          )}
        </Group>

        {circles.length > 0 && (
          <fieldset>
            <legend className="mb-2 text-meta font-medium">{words.nav.circles}</legend>
            <div className="flex flex-wrap gap-1.5">
              {circles.map((c) => (
                <label
                  key={c.id}
                  data-hue={c.hue}
                  className="flex min-h-8 cursor-pointer items-center gap-1.5 rounded-full border border-default px-3 text-meta text-muted has-checked:border-transparent has-checked:bg-hue-soft has-checked:text-hue has-focus-visible:ring-2 has-focus-visible:ring-focus max-lg:min-h-10"
                >
                  <input
                    type="checkbox"
                    className="sr-only"
                    checked={mine.includes(c.id)}
                    onChange={(e) => setMine(e.target.checked ? [...mine, c.id] : mine.filter((x) => x !== c.id))}
                  />
                  <span className="size-2 rounded-full bg-hue-solid" />
                  {c.name}
                </label>
              ))}
            </div>
          </fieldset>
        )}

        <fieldset className="flex flex-col gap-2">
          <legend className="mb-2 text-meta font-medium">{words.person.ways}</legend>
          {ways.map((w, i) => {
            const set = (c: Partial<Way>) => setWays(ways.map((x, j) => (j === i ? { ...x, ...c } : x)))
            return (
              <div key={i} className="flex flex-wrap items-center gap-2">
                <Select
                  aria-label={words.capture.kind}
                  className="w-32! shrink-0"
                  value={w.kind}
                  onChange={(e) => set({ kind: e.target.value })}
                >
                  {kinds.map((k) => (
                    <option key={k} value={k}>
                      {wayKind(k, words)}
                    </option>
                  ))}
                </Select>
                <input
                  aria-label={wayKind(w.kind, words)}
                  className="ui-input min-w-40 flex-1"
                  value={w.value}
                  maxLength={500}
                  autoFocus={!w.value}
                  inputMode={w.kind === 'phone' ? 'tel' : w.kind === 'email' ? 'email' : undefined}
                  onChange={(e) => set({ value: e.target.value })}
                />
                {more && (
                  <input
                    aria-label={words.person.wayLabel}
                    placeholder={words.person.wayLabel}
                    className="ui-input w-28!"
                    value={w.label ?? ''}
                    maxLength={60}
                    onChange={(e) => set({ label: e.target.value })}
                  />
                )}
                <Button
                  variant="ghost"
                  size="sm"
                  className="ui-btn--icon"
                  aria-label={words.remove}
                  onClick={() => setWays(ways.filter((_, j) => j !== i))}
                >
                  <Icon name="x" />
                </Button>
              </div>
            )
          })}
          <div>
            <Button size="sm" onClick={() => setWays([...ways, { kind: ways.length ? 'email' : 'phone', value: '' }])}>
              <Icon name="plus" size="xs" /> {words.person.addWay}
            </Button>
          </div>
        </fieldset>

        {more ? (
          <>
            <Group>
              <fieldset className="flex flex-col gap-1.5">
                <legend className="mb-1.5 text-meta font-medium">{words.dates.birthday}</legend>
                <div className="flex gap-2">
                  <input
                    name="day"
                    aria-label={words.dates.day}
                    placeholder={words.dates.day}
                    inputMode="numeric"
                    pattern="[0-9]{1,2}"
                    className="ui-input w-16!"
                    defaultValue={born?.day || ''}
                  />
                  <Select name="month" aria-label={words.dates.month} defaultValue={born?.month || ''}>
                    <option value="">{words.dates.month}</option>
                    {months().map((m, i) => (
                      <option key={m} value={i + 1}>
                        {m}
                      </option>
                    ))}
                  </Select>
                  <input
                    name="year"
                    aria-label={words.dates.year}
                    placeholder={words.dates.year}
                    inputMode="numeric"
                    pattern="[0-9]{4}"
                    className="ui-input w-20!"
                    defaultValue={born?.year || ''}
                  />
                </div>
              </fieldset>
              <Labelled label={words.person.rhythm} id={`${id}-rhythm`}>
                <Select id={`${id}-rhythm`} name="rhythm" defaultValue={person?.rhythm ?? -1}>
                  <option value={-1}>{words.person.asCircles}</option>
                  <option value={0}>{words.rhythmNone}</option>
                  {[...new Set([...RHYTHMS, ...(person?.rhythm ? [person.rhythm] : [])])]
                    .sort((a, b) => a - b)
                    .map((d) => (
                      <option key={d} value={d}>
                        {rhythm(d, words)}
                      </option>
                    ))}
                </Select>
              </Labelled>
              <Field
                label={words.person.howMet}
                name="howMet"
                defaultValue={person?.howMet}
                maxLength={2000}
                autoComplete="off"
              />
              <Field
                label={words.person.metOn}
                name="metOn"
                defaultValue={person?.metOn}
                placeholder="2019, 2019-06"
                pattern="\d{4}(-\d{2}(-\d{2})?)?"
                autoComplete="off"
              />
              <Labelled label={words.person.timezone} id={`${id}-zone`}>
                <input
                  id={`${id}-zone`}
                  name="timezone"
                  list={`${id}-zones`}
                  className="ui-input"
                  defaultValue={person?.timezone}
                  placeholder="Europe/Lisbon"
                  autoComplete="off"
                />
                <datalist id={`${id}-zones`}>
                  {zones().map((z) => (
                    <option key={z} value={z} />
                  ))}
                </datalist>
              </Labelled>
              <Field
                label={words.person.interests}
                name="interests"
                defaultValue={person?.interests.join(', ')}
                hint={words.person.interestsHint}
                maxLength={1000}
                autoComplete="off"
              />
            </Group>
            <Labelled label={words.person.about} id={`${id}-about`}>
              <textarea
                id={`${id}-about`}
                name="about"
                rows={2}
                maxLength={5000}
                defaultValue={person?.about}
                className="ui-input [field-sizing:content] min-h-16 resize-y"
              />
            </Labelled>
            {fields.length > 0 && (
              <Group>
                {fields.map((x) => {
                  const value = person?.fields[x.id] ?? ''
                  const n = `field-${x.id}`
                  if (x.kind === 'choice' || x.kind === 'yesno')
                    return (
                      <Labelled key={x.id} label={x.name} id={`${id}-${n}`}>
                        <Select id={`${id}-${n}`} name={n} defaultValue={value}>
                          <option value="" />
                          {(x.kind === 'yesno' ? ['yes', 'no'] : x.options).map((o) => (
                            <option key={o} value={o}>
                              {x.kind === 'yesno' ? words.yesno[o as 'yes'] : o}
                            </option>
                          ))}
                        </Select>
                      </Labelled>
                    )
                  return (
                    <Field
                      key={x.id}
                      label={x.name}
                      name={n}
                      defaultValue={value}
                      type={x.kind === 'date' ? 'date' : x.kind === 'link' ? 'url' : 'text'}
                      inputMode={x.kind === 'number' ? 'decimal' : undefined}
                      maxLength={1000}
                      autoComplete="off"
                    />
                  )
                })}
              </Group>
            )}
            <fieldset>
              <legend className="mb-2 text-meta font-medium">{words.person.colour}</legend>
              <div className="flex flex-wrap gap-1.5">
                {HUES.map((h) => (
                  <label
                    key={h}
                    data-hue={h}
                    className="grid size-8 cursor-pointer place-items-center rounded-full bg-hue-soft has-checked:ring-2 has-checked:ring-(--hue-solid) has-focus-visible:outline-2 max-lg:size-10"
                  >
                    <input
                      type="radio"
                      name="hue"
                      className="sr-only"
                      aria-label={words.hues[h]}
                      checked={hue === h}
                      onChange={() => setHue(h)}
                    />
                    <span className="size-3.5 rounded-full bg-hue-solid" />
                  </label>
                ))}
              </div>
            </fieldset>
            <Field
              label={words.person.diedOn}
              name="diedOn"
              defaultValue={person?.diedOn}
              hint={words.person.diedOnHint}
              pattern="\d{4}(-\d{2}(-\d{2})?)?"
              placeholder="2021, 2021-03-04"
              autoComplete="off"
            />
            <Switch
              checked={hidden}
              onChange={setHidden}
              label={words.private.label}
              description={words.private.person}
            />
            {hidden && !person?.private && <Notice>{words.private.note}</Notice>}
          </>
        ) : null}

        <div className="flex items-center justify-between gap-2">
          {more ? (
            <span />
          ) : (
            <Button variant="link" onClick={() => setMore(true)}>
              {words.person.more}
            </Button>
          )}
          <Button variant="primary" type="submit" disabled={busy}>
            {person ? words.save : words.add}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

const months = () =>
  Array.from({ length: 12 }, (_, m) =>
    new Date(2024, m, 1).toLocaleDateString(document.documentElement.lang || 'en', { month: 'long' }),
  )

const Group = ({ children }: { children: ReactNode }) => <div className="grid gap-4 sm:grid-cols-2">{children}</div>

function Labelled({ label, id, children }: { label: string; id: string; children: ReactNode }) {
  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      <label htmlFor={id} className="text-meta font-medium">
        {label}
      </label>
      {children}
    </div>
  )
}
