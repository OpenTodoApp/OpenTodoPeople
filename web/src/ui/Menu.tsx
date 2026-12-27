import { useEffect, useId, useRef, useState, type KeyboardEvent, type ReactNode } from 'react'
import { Button } from './Button'
import { Icon, type IconName } from './Icon'

export type MenuItem = {
  label: string
  icon: IconName
  danger?: boolean
  /** Set for something that is on or off. */
  on?: boolean
  run: () => void
} | null

/** The rest of what can be done, behind three dots: a menu with the arrows, Home, End and Escape. A line, null, parts
 * two groups. */
export function Menu({ label, items, children }: { label: string; items: MenuItem[]; children?: ReactNode }) {
  const [open, setOpen] = useState(false)
  const id = useId()
  const box = useRef<HTMLDivElement>(null)
  const list = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    list.current?.querySelector<HTMLElement>('[role^=menuitem]')?.focus()
    const away = (e: PointerEvent) => !box.current?.contains(e.target as Node) && setOpen(false)
    document.addEventListener('pointerdown', away)
    return () => document.removeEventListener('pointerdown', away)
  }, [open])

  function shut() {
    setOpen(false)
    box.current?.querySelector<HTMLElement>('[aria-haspopup]')?.focus()
  }
  function onKeyDown(e: KeyboardEvent) {
    const all = [...(list.current?.querySelectorAll<HTMLElement>('[role^=menuitem]') ?? [])]
    const at = all.indexOf(document.activeElement as HTMLElement)
    const to = { ArrowDown: at + 1, ArrowUp: at - 1, Home: 0, End: all.length - 1 }[e.key]
    if (to !== undefined) all.at(to % all.length)?.focus()
    else if (e.key === 'Escape') shut()
    else if (e.key === 'Tab') return setOpen(false)
    else return
    e.preventDefault()
    e.stopPropagation()
  }
  return (
    <div ref={box} className="relative">
      <Button
        className="ui-btn--icon"
        aria-label={label}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? id : undefined}
        onClick={() => setOpen(!open)}
      >
        {children ?? <Icon name="ellipsis" />}
      </Button>
      {open && (
        <div
          ref={list}
          id={id}
          role="menu"
          aria-label={label}
          onKeyDown={onKeyDown}
          className="toast-in absolute end-0 top-full z-panel mt-1 w-max max-w-[calc(100vw-2rem)] min-w-52 rounded-surface border border-default bg-pop p-1 shadow-3"
        >
          {items.map((it, i) =>
            it ? (
              <button
                key={it.label}
                type="button"
                role={it.on === undefined ? 'menuitem' : 'menuitemcheckbox'}
                aria-checked={it.on}
                tabIndex={-1}
                onClick={() => {
                  shut()
                  it.run()
                }}
                className={`flex min-h-9 w-full cursor-pointer items-center gap-2.5 rounded-control px-2.5 text-start text-body outline-none hover:bg-hover focus:bg-hover max-lg:min-h-11 ${it.danger ? 'text-danger' : 'text-default'}`}
              >
                <Icon name={it.icon} className={it.danger ? '' : 'text-muted'} />
                <span className="min-w-0 flex-1">{it.label}</span>
                {it.on && <Icon name="check" size="xs" className="text-accent" />}
              </button>
            ) : (
              <div key={i} role="separator" className="mx-2 my-1 border-t border-soft" />
            ),
          )}
        </div>
      )}
    </div>
  )
}
