import { useState, type FormEvent, type ReactNode } from 'react'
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
  async function link(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = e.currentTarget
    setBusy(true)
    setProblem('')
    try {
      await onLink(Object.fromEntries([...new FormData(form)].map(([k, v]) => [k, String(v).trim()])))
      form.reset()
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setBusy(false)
    }
  }
  return (
    <form className="grid gap-4 py-4 sm:grid-cols-2" onSubmit={(e) => void link(e)}>
      {fields.map((f) => (
        <label key={f.name} className={`flex min-w-0 flex-col gap-1.5 ${f.type === 'url' ? 'sm:col-span-2' : ''}`}>
          <span className="text-meta font-medium">{f.label}</span>
          <input
            name={f.name}
            className="ui-input"
            type={f.type === 'url' ? 'text' : (f.type ?? 'text')}
            inputMode={f.type === 'url' ? 'url' : undefined}
            autoComplete="off"
            autoCapitalize="none"
            spellCheck={false}
            placeholder={f.placeholder}
            required={!f.optional}
          />
          {f.hint && <span className="text-meta text-muted">{f.hint}</span>}
        </label>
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
