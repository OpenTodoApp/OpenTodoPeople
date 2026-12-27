import { useState } from 'react'
import type { Moment } from '../api'
import { near, said, shortDay } from '../app/day'
import { go } from '../app/route'
import { useApp } from '../app/useApp'
import { Icon } from '../ui'
import { Avatar } from './Avatar'
import { momentIcon, momentName } from './kinds'
import { MomentDialog } from './MomentDialog'
import { MomentPhotos } from './Photos'

/** A moment in a list: what it was, with whom when more than one, when, and its words whole. */
export function MomentRow({ moment: m, of }: { moment: Moment; of?: number }) {
  const { words, choices, today } = useApp()
  const [editing, setEditing] = useState(false)
  const others = m.with.filter((w) => w.id !== of)
  return (
    <li className="group flex gap-3 px-4 py-3">
      <span className="mt-0.5 grid size-7 shrink-0 place-items-center rounded-full bg-sunken text-muted">
        <Icon name={momentIcon(m.kind)} size="xs" />
      </span>
      <div className="min-w-0 flex-1">
        <p className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-meta text-muted">
          <span className="font-medium text-default">{momentName(m.kind, words, choices)}</span>
          <time
            dateTime={m.day}
            data-tip={m.day.length === 10 ? shortDay(m.day, today) + (m.time ? ` ${m.time}` : '') : undefined}
          >
            {m.day.length === 10 ? near(m.day, today) : said(m.day, today)}
          </time>
          {m.place && <span>{m.place}</span>}
          {others.map((w) => (
            <button
              key={w.id}
              type="button"
              onClick={() => go(`/people/${w.id}`)}
              className="inline-flex cursor-pointer items-center gap-1 rounded-full bg-sunken py-0.5 ps-0.5 pe-2 text-default hover:bg-hover"
            >
              <Avatar of={w} size="xs" /> {w.name}
            </button>
          ))}
          {m.private && <Icon name="lock" size="xs" label={words.private.label} />}
        </p>
        {m.text && <p className="mt-1 text-body wrap-anywhere whitespace-pre-line text-default">{m.text}</p>}
        <MomentPhotos moment={m} />
      </div>
      <button
        type="button"
        aria-label={words.moment.change}
        onClick={() => setEditing(true)}
        className="-me-2 grid size-8 shrink-0 cursor-pointer place-items-center rounded-control text-muted opacity-0 group-hover:opacity-100 hover:bg-hover hover:text-default focus-visible:opacity-100 pointer-coarse:opacity-100"
      >
        <Icon name="pencil" size="xs" />
      </button>
      {editing && <MomentDialog moment={m} onClose={() => setEditing(false)} />}
    </li>
  )
}
