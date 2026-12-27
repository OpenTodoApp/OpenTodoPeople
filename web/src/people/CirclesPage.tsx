import { useState } from 'react'
import { api, type Circle } from '../api'
import { RHYTHMS, rhythm } from '../app/day'
import { Empty, Page } from '../app/Page'
import { go } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Dialog, Field, HUES, Icon, Select } from '../ui'
import { Avatars } from './Avatar'

/** The groups the owner sees their people in, each with how often they would like to be in touch. */
export function CirclesPage({ onMenu }: { onMenu: () => void }) {
  const { words, circles, people, ready } = useApp()
  const [editing, setEditing] = useState<Circle | 'new' | null>(null)
  return (
    <Page
      title={words.nav.circles}
      help="circles"
      onMenu={onMenu}
      actions={
        <Button variant="primary" onClick={() => setEditing('new')}>
          <Icon name="plus" size="xs" /> {words.circles.add}
        </Button>
      }
    >
      {ready && !circles.length && (
        <Empty
          icon={<Icon name="circle-dot" size="md" />}
          title={words.circles.none}
          line={words.circles.noneLine}
          action={<Starters />}
        />
      )}
      <ul className="grid grid-cols-[minmax(0,1fr)] gap-3 sm:grid-cols-2">
        {circles.map((c) => {
          const who = people.filter((p) => p.circles.includes(c.id) && !p.archived)
          return (
            <li
              key={c.id}
              data-hue={c.hue}
              className="relative flex flex-col gap-3 rounded-card border border-soft bg-surface p-4 hover:border-strong max-lg:rounded-phone-card max-lg:border-0"
            >
              <div className="flex items-start justify-between gap-2">
                <button
                  type="button"
                  onClick={() => go(`/people?circle=${c.id}`)}
                  className="min-w-0 cursor-pointer text-start after:absolute after:inset-0 after:rounded-card"
                >
                  <span className="flex items-center gap-2 text-h3 text-strong">
                    <span className="size-2.5 shrink-0 rounded-full bg-hue-solid" />
                    <span className="truncate">{c.name}</span>
                  </span>
                  <span className="mt-0.5 block text-meta text-muted">
                    {words.people.count(who.length)}
                    {c.rhythm > 0 && ` · ${rhythm(c.rhythm, words)}`}
                  </span>
                </button>
                <Button
                  variant="ghost"
                  size="sm"
                  className="ui-btn--icon relative z-raised -me-1 -mt-1"
                  aria-label={words.circles.edit(c.name)}
                  onClick={() => setEditing(c)}
                >
                  <Icon name="pencil" size="xs" />
                </Button>
              </div>
              <div className="flex min-h-7 items-center">
                <Avatars of={who} most={7} />
              </div>
            </li>
          )
        })}
      </ul>
      {editing && <CircleDialog circle={editing === 'new' ? undefined : editing} onClose={() => setEditing(null)} />}
    </Page>
  )
}

/** Three circles most people have, to begin with one touch. */
export function Starters() {
  const { words, act } = useApp()
  const [busy, setBusy] = useState(false)
  async function make() {
    setBusy(true)
    for (const [name, hue, days] of [
      [words.circles.starters[0], 'orange', 14],
      [words.circles.starters[1], 'teal', 60],
      [words.circles.starters[2], 'blue', 180],
    ] as const)
      await act(api.addCircle({ name, hue, rhythm: days }))
    setBusy(false)
  }
  return (
    <Button disabled={busy} onClick={() => void make()}>
      {words.circles.start}
    </Button>
  )
}

function CircleDialog({ circle: c, onClose }: { circle?: Circle; onClose: () => void }) {
  const { words, act } = useApp()
  const [hue, setHue] = useState<string>(c?.hue ?? 'teal')
  const close = (done: unknown) => done && onClose()
  return (
    <Dialog title={c ? c.name : words.circles.add} words={words} onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          const f = new FormData(e.currentTarget)
          const edit = { name: String(f.get('name')).trim(), hue, rhythm: Number(f.get('rhythm')) }
          void act(c ? api.editCircle(c.id, edit) : api.addCircle(edit), words.saved).then(close)
        }}
      >
        <Field
          label={words.nameLabel}
          name="name"
          defaultValue={c?.name}
          required
          maxLength={60}
          autoComplete="off"
          data-focus
        />
        <div className="flex flex-col gap-1.5">
          <label htmlFor="circle-rhythm" className="text-meta font-medium">
            {words.person.rhythm}
          </label>
          <Select id="circle-rhythm" name="rhythm" defaultValue={c?.rhythm ?? 60}>
            <option value={0}>{words.rhythmNone}</option>
            {[...new Set([...RHYTHMS, ...(c?.rhythm ? [c.rhythm] : [])])]
              .sort((a, b) => a - b)
              .map((d) => (
                <option key={d} value={d}>
                  {rhythm(d, words)}
                </option>
              ))}
          </Select>
        </div>
        <fieldset>
          <legend className="mb-2 text-meta font-medium">{words.colour}</legend>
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
        <div className="flex items-center justify-between gap-2">
          {c ? (
            <Button
              variant="danger"
              onClick={() => void act(api.removeCircle(c.id), words.circles.removed(c.name)).then(close)}
            >
              {words.remove}
            </Button>
          ) : (
            <span />
          )}
          <Button variant="primary" type="submit">
            {words.save}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
