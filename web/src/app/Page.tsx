import type { ReactNode } from 'react'
import { HelpLink } from '../help/HelpLink'
import type { GuidePage } from '../help/pages'
import { Button, Face, Icon } from '../ui'
import { back } from './route'
import { useApp } from './useApp'

/** A page beside the sidebar: its title with its actions at the end, then one column. On a phone a small bar over the
 * title holds the way back, or the owner's face, which opens the menu. */
export function Page({
  title,
  line,
  help,
  actions,
  from,
  wide = false,
  onMenu,
  children,
}: {
  title: ReactNode
  /** Under the title, a few words that change. */
  line?: ReactNode
  help?: GuidePage
  actions?: ReactNode
  /** Where Back goes when the person came here from outside; without it, this is a place of the menu. */
  from?: string
  wide?: boolean
  onMenu?: () => void
  children: ReactNode
}) {
  const { words, me, open } = useApp()
  return (
    <main
      className={`mx-auto w-full min-w-0 px-4 pt-[env(safe-area-inset-top)] pb-10 lg:px-10 lg:pt-8 lg:pb-16 ${wide ? 'max-w-[72rem]' : 'max-w-[52rem]'}`}
    >
      <div className="flex h-14 items-center justify-between lg:hidden">
        {from ? (
          <Button variant="ghost" className="ui-btn--icon -ms-2" aria-label={words.back} onClick={() => back(from)}>
            <Icon name="arrow-left" size="md" />
          </Button>
        ) : (
          <button
            type="button"
            aria-label={words.menu}
            onClick={onMenu}
            className="-m-1.5 cursor-pointer rounded-full p-1.5"
          >
            <Face of={me} size="md" />
          </button>
        )}
        <Button
          variant="ghost"
          className="ui-btn--icon -me-2"
          aria-label={words.commandBar.title}
          onClick={() => open({ kind: 'commands' })}
        >
          <Icon name="search" size="md" />
        </Button>
      </div>
      {title && (
        <header className="mb-5 flex min-h-9 flex-wrap items-start justify-between gap-x-4 gap-y-3 max-lg:px-1 lg:mb-6">
          <div className="min-w-0">
            <div className="flex items-center gap-1">
              <h1 className="min-w-0 text-h1 text-strong max-lg:text-display">{title}</h1>
              {help && <HelpLink words={words} page={help} topic={typeof title === 'string' ? title : words.name} />}
            </div>
            {line && <p className="mt-0.5 text-body text-muted">{line}</p>}
          </div>
          {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
        </header>
      )}
      {children}
    </main>
  )
}

/** A part of a page: a small title, how many when it says something, an action at the end, and what it holds. */
export function Part({
  title,
  count,
  action,
  plain = false,
  children,
}: {
  title: string
  count?: number
  action?: ReactNode
  /** Without the surface under it. */
  plain?: boolean
  children: ReactNode
}) {
  return (
    <section aria-label={title} className="mt-8 first:mt-0">
      <div className="mb-2 flex min-h-8 items-center justify-between gap-3 px-1">
        <h2 className="text-body font-semibold text-strong max-lg:text-meta max-lg:font-medium max-lg:text-muted">
          {title}
          {count ? <span className="ms-2 font-normal text-muted tabular-nums">{count}</span> : null}
        </h2>
        {action}
      </div>
      {plain ? (
        children
      ) : (
        <div className="divide-y divide-soft overflow-hidden rounded-card border border-soft bg-surface max-lg:rounded-phone-card max-lg:border-0">
          {children}
        </div>
      )}
    </section>
  )
}

/** Nothing here yet: what this is for, and the one thing to do about it. */
export function Empty({
  icon,
  title,
  line,
  action,
}: {
  icon: ReactNode
  title: string
  line: string
  action?: ReactNode
}) {
  return (
    <div className="flex flex-col items-center rounded-card border border-dashed border-default px-6 py-12 text-center max-lg:rounded-phone-card">
      <span className="mb-4 grid size-12 place-items-center rounded-full bg-accent-soft text-on-accent-soft">
        {icon}
      </span>
      <h2 className="text-title text-strong">{title}</h2>
      <p className="mt-1 max-w-[44ch] text-body text-pretty text-muted">{line}</p>
      {action && <div className="mt-5 flex flex-wrap justify-center gap-2">{action}</div>}
    </div>
  )
}
