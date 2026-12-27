import { useId, useState, type KeyboardEvent } from 'react'
import type { Who } from '../api'
import { useApp } from '../app/useApp'
import { Icon } from '../ui'
import { Avatar } from './Avatar'

const plain = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

/** Who it is about: those chosen, and a field that finds others by a piece of their name. */
export function PeoplePicker({
  label,
  value,
  onChange,
  one = false,
  not = [],
}: {
  label: string
  value: Who[]
  onChange: (people: Who[]) => void
  /** Only one can be chosen. */
  one?: boolean
  not?: number[]
}) {
  const { words, people } = useApp()
  const id = useId()
  const [typed, setTyped] = useState('')
  const [chosen, setChosen] = useState(0)
  const [near, setNear] = useState(false)
  const q = plain(typed.trim())
  const rows = people
    .filter((p) => !not.includes(p.id) && !value.some((v) => v.id === p.id))
    .filter((p) => q && [p.name, p.nickname ?? ''].some((n) => plain(n).includes(q)))
    .sort((a, b) => Number(plain(b.name).startsWith(q)) - Number(plain(a.name).startsWith(q)))
    .slice(0, 6)
  const at = Math.min(chosen, rows.length - 1)
  const open = near && rows.length > 0

  function choose(p: Who) {
    onChange(one ? [p] : [...value, p])
    setTyped('')
    setChosen(0)
  }
  function onKeyDown(e: KeyboardEvent) {
    if (e.nativeEvent.isComposing) return
    if (e.key === 'Backspace' && !typed && value.length) onChange(value.slice(0, -1))
    if (!open) return
    const step = { ArrowDown: 1, ArrowUp: -1 }[e.key]
    if (step) setChosen((at + step + rows.length) % rows.length)
    else if (e.key === 'Enter') choose(rows[at])
    else return
    e.preventDefault()
  }
  return (
    <div className="relative flex flex-col gap-1.5">
      <label htmlFor={id} className="text-meta font-medium text-default">
        {label}
      </label>
      <div className="flex flex-wrap items-center gap-1.5 rounded-control border border-input bg-surface px-2 py-1.5 focus-within:border-focus focus-within:ring-2 focus-within:ring-focus/30">
        {value.map((p) => (
          <span
            key={p.id}
            className="inline-flex items-center gap-1.5 rounded-full bg-sunken py-0.5 ps-0.5 pe-1 text-meta"
          >
            <Avatar of={p} size="xs" />
            {p.name}
            <button
              type="button"
              aria-label={words.takeOut(p.name)}
              onClick={() => onChange(value.filter((v) => v.id !== p.id))}
              className="grid size-5 cursor-pointer place-items-center rounded-full text-muted hover:bg-hover hover:text-default"
            >
              <Icon name="x" size="xs" />
            </button>
          </span>
        ))}
        {!(one && value.length) && (
          <input
            id={id}
            role="combobox"
            aria-expanded={open}
            aria-controls={`${id}-list`}
            aria-autocomplete="list"
            aria-activedescendant={open ? `${id}-${at}` : undefined}
            autoComplete="off"
            value={typed}
            placeholder={value.length ? '' : words.findSomeone}
            onChange={(e) => {
              setTyped(e.target.value)
              setChosen(0)
            }}
            onFocus={() => setNear(true)}
            onBlur={() => setNear(false)}
            onKeyDown={onKeyDown}
            className="min-h-7 min-w-24 flex-1 bg-transparent px-1 text-body text-default outline-none placeholder:text-faint"
          />
        )}
      </div>
      <ul
        id={`${id}-list`}
        role="listbox"
        aria-label={label}
        className={`absolute inset-x-0 top-full z-panel mt-1 max-h-64 overflow-y-auto rounded-surface border border-default bg-pop p-1 shadow-3 ${open ? '' : 'hidden'}`}
      >
        {rows.map((p, i) => (
          <li
            key={p.id}
            id={`${id}-${i}`}
            role="option"
            aria-selected={i === at}
            // Before the field loses the focus, which would close the list.
            onPointerDown={(e) => e.preventDefault()}
            onClick={() => choose(p)}
            className={`flex min-h-9 cursor-pointer items-center gap-2 rounded-control px-2 text-body max-lg:min-h-11 ${i === at ? 'bg-selected' : ''}`}
          >
            <Avatar of={p} size="sm" />
            <span className="min-w-0 truncate">{p.name}</span>
            {p.work && <span className="ms-auto truncate text-meta text-muted">{p.work}</span>}
          </li>
        ))}
      </ul>
    </div>
  )
}
