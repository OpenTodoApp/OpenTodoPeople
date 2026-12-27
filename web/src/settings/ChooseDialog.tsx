import { useMemo, useState } from 'react'
import { useApp } from '../app/useApp'
import { Button, Dialog, Icon } from '../ui'

export type Choosable = { id: string; name: string; detail?: string; here?: boolean }

const plain = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

/** Whom to take out of many: an address book or a file. It finds them by their words, and what is chosen stays chosen
 * while others are looked for. */
export function ChooseDialog({
  title,
  line,
  all,
  chosen: first,
  onKeep,
  onClose,
}: {
  title: string
  line?: string
  all: Choosable[]
  chosen: string[]
  /** Keeps the choice; the dialog closes when it is done. */
  onKeep: (chosen: string[]) => Promise<unknown>
  onClose: () => void
}) {
  const { words } = useApp()
  const t = words.set.choose
  const [chosen, setChosen] = useState(() => new Set(first))
  const [typed, setTyped] = useState('')
  const [busy, setBusy] = useState(false)
  const found = useMemo(() => {
    const q = plain(typed.trim())
    return q ? all.filter((c) => plain(`${c.name} ${c.detail ?? ''}`).includes(q)) : all
  }, [all, typed])
  const every = found.length > 0 && found.every((c) => chosen.has(c.id))
  const set = (ids: string[], on: boolean) => {
    const next = new Set(chosen)
    for (const id of ids) {
      if (on) next.add(id)
      else next.delete(id)
    }
    setChosen(next)
  }
  return (
    <Dialog title={title} words={words} onClose={onClose}>
      {line && <p className="text-body text-muted">{line}</p>}
      {all.length > 8 && (
        <div className="flex items-center gap-2">
          <input
            type="search"
            className="ui-input min-w-0 flex-1"
            aria-label={t.find}
            placeholder={t.find}
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            autoComplete="off"
            data-focus
          />
          <Button
            variant="ghost"
            onClick={() =>
              set(
                found.map((c) => c.id),
                !every,
              )
            }
            disabled={!found.length}
          >
            {every ? t.none : t.all}
          </Button>
        </div>
      )}
      <ul className={`-mx-2 overflow-y-auto ${all.length > 8 ? 'h-[min(24rem,50dvh)]' : ''}`} aria-label={title}>
        {found.map((c) => {
          const on = chosen.has(c.id)
          return (
            <li key={c.id} className="[contain-intrinsic-size:auto_3rem] [content-visibility:auto]">
              <button
                type="button"
                role="checkbox"
                aria-checked={on}
                onClick={() => set([c.id], !on)}
                className="flex min-h-12 w-full cursor-pointer items-center gap-3 rounded-control px-2 py-1.5 text-start -outline-offset-2 hover:bg-hover"
              >
                <span
                  className={`grid size-5 shrink-0 place-items-center rounded-chip border ${on ? 'border-accent bg-accent text-on-accent' : 'border-input'}`}
                >
                  {on && <Icon name="check" size="xs" />}
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-body text-default">{c.name}</span>
                  {c.detail && <span className="block truncate text-meta text-muted">{c.detail}</span>}
                </span>
                {c.here && <span className="shrink-0 text-meta text-muted">{t.here}</span>}
              </button>
            </li>
          )
        })}
        {!found.length && <li className="px-2 py-2 text-body text-muted">{words.noResults}</li>}
      </ul>
      <div className="flex items-center justify-between gap-3">
        <span aria-live="polite" className="text-meta text-muted">
          {t.count(chosen.size, all.length)}
        </span>
        <Button
          variant="primary"
          disabled={busy}
          onClick={() => {
            setBusy(true)
            void onKeep(all.filter((c) => chosen.has(c.id)).map((c) => c.id)).finally(() => setBusy(false))
          }}
        >
          {busy ? words.trying : words.save}
        </Button>
      </div>
    </Dialog>
  )
}
