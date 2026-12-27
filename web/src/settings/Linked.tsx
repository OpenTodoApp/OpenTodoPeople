import { useId, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { Refusal } from '../api'
import { lang } from '../app/day'
import type { Words } from '../i18n/words'
import { Button, Notice, Problem, SettingRow } from '../ui'

/** When something linked was last read, as a person says it: the hour today, or the day. */
export function when(at: string): string {
  const d = new Date(at)
  const today = d.toDateString() === new Date().toDateString()
  return d.toLocaleString(lang(), today ? { timeStyle: 'short' } : { day: 'numeric', month: 'short' })
}

/** Something linked: its name, when it was read, what went wrong, and the way to unlink it, which asks once more. */
export function Linked({
  words,
  name,
  line,
  checked,
  problem,
  children,
  onRemove,
}: {
  words: Words
  name: string
  line?: string
  checked?: string
  problem?: string
  /** More to do with it, before Remove. */
  children?: ReactNode
  onRemove: () => void
}) {
  const [sure, setSure] = useState(false)
  return (
    <>
      <SettingRow
        label={<span className="wrap-anywhere">{name}</span>}
        description={[line, checked && words.set.checked(when(checked))].filter(Boolean).join(' · ')}
        control={
          <div className="flex flex-wrap justify-end gap-2">
            {children}
            <Button
              size="sm"
              variant={sure ? 'danger' : 'ghost'}
              onBlur={() => setSure(false)}
              onClick={() => (sure ? onRemove() : setSure(true))}
            >
              {sure ? words.removeSure : words.remove}
            </Button>
          </div>
        }
        inline
      />
      {problem && (
        <div className="py-3">
          <Notice tone="warning">{problem}</Notice>
        </div>
      )}
    </>
  )
}

export type Asked = {
  name: string
  label: string
  hint?: string
  type?: 'url' | 'text' | 'password'
  placeholder?: string
  optional?: boolean
  /** What it is for the services people use most, one press away. */
  known?: [name: string, value: string][]
}

/** What linking something asks for. It says beside the fields why it did not work, and empties them when it did. */
export function LinkForm({
  words,
  fields,
  action,
  children,
  onLink,
}: {
  words: Words
  fields: Asked[]
  action: string
  /** More to say of it, before the button. */
  children?: ReactNode
  onLink: (values: Record<string, string>) => Promise<unknown>
}) {
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const at = useId()
  const form = useRef<HTMLFormElement>(null)
  async function link(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const it = e.currentTarget
    setBusy(true)
    setProblem('')
    try {
      await onLink(Object.fromEntries([...new FormData(it)].map(([k, v]) => [k, String(v).trim()])))
      it.reset()
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setBusy(false)
    }
  }
  return (
    <form ref={form} className="grid gap-4 py-4 sm:grid-cols-2" onSubmit={(e) => void link(e)}>
      {fields.map((f) => (
        <div key={f.name} className={`flex min-w-0 flex-col gap-1.5 ${f.type === 'url' ? 'sm:col-span-2' : ''}`}>
          <label htmlFor={`${at}-${f.name}`} className="text-meta font-medium">
            {f.label}
          </label>
          <input
            id={`${at}-${f.name}`}
            name={f.name}
            className="ui-input"
            type={f.type === 'url' ? 'text' : (f.type ?? 'text')}
            inputMode={f.type === 'url' ? 'url' : undefined}
            autoComplete="off"
            autoCapitalize="none"
            spellCheck={false}
            placeholder={f.placeholder}
            required={!f.optional}
            aria-describedby={f.hint ? `${at}-${f.name}-hint` : undefined}
          />
          {f.known && (
            <div className="flex flex-wrap gap-1.5">
              {f.known.map(([name, value]) => (
                <Button
                  key={name}
                  size="sm"
                  onClick={() => {
                    const input = form.current?.elements.namedItem(f.name) as HTMLInputElement
                    input.value = value
                    input.focus()
                  }}
                >
                  {name}
                </Button>
              ))}
            </div>
          )}
          {f.hint && (
            <span id={`${at}-${f.name}-hint`} className="text-meta text-muted">
              {f.hint}
            </span>
          )}
        </div>
      ))}
      {children && <div className="sm:col-span-2">{children}</div>}
      <div className="flex flex-col items-start gap-3 sm:col-span-2">
        <Problem>{problem}</Problem>
        <Button type="submit" variant="primary" disabled={busy}>
          {busy ? words.trying : action}
        </Button>
      </div>
    </form>
  )
}
