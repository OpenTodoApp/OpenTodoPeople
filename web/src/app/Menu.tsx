import type { ReactNode } from 'react'
import { feel } from '../feel'
import type { Words } from '../i18n/words'
import { BrandLine, Button, Face, Icon, Logo, SidebarGroup, SidebarItem, type IconName } from '../ui'
import { go, type PageId, type Route } from './route'
import { useApp } from './useApp'

type Place = { id: PageId; icon: IconName; label: (w: Words) => string }
export const places: Place[] = [
  { id: 'today', icon: 'sun', label: (w) => w.nav.today },
  { id: 'people', icon: 'users-round', label: (w) => w.nav.people },
  { id: 'promises', icon: 'handshake', label: (w) => w.nav.promises },
  { id: 'diary', icon: 'notebook-pen', label: (w) => w.nav.diary },
  { id: 'orbit', icon: 'orbit', label: (w) => w.nav.orbit },
  { id: 'circles', icon: 'circle-dot', label: (w) => w.nav.circles },
  { id: 'places', icon: 'map-pin', label: (w) => w.nav.places },
]
export const pathTo = (id: PageId) => (id === 'today' ? '/' : `/${id}`)

/** The app's sidebar, as OpenTodo's: the logo and the name, the one button to write something down, the places, the
 * circles, those with a star, and the owner with the settings at the foot. On a phone it is the drawer. */
export function Sidebar({ route, onClose }: { route: Route; onClose?: () => void }) {
  const { words, me, status, circles, people, open } = useApp()
  const to = (path: string) => {
    onClose?.()
    go(path)
  }
  const circle = route.page === 'people' && !route.person ? Number(route.query.get('circle')) : 0
  const starred = people.filter((p) => p.starred && !p.archived)
  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex items-center gap-1 px-3 pt-3 lg:pt-5">
        <span className="flex min-w-0 flex-1">
          <button
            type="button"
            onClick={() => to('/')}
            className="flex min-h-8 min-w-0 cursor-pointer items-center gap-2 rounded-control px-2 hover:bg-hover max-lg:min-h-11"
          >
            <Logo size={22} />
            <span className="truncate font-semibold tracking-tight text-strong">{words.name}</span>
          </button>
        </span>
        {onClose ? (
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.close} onClick={onClose}>
            <Icon name="x" />
          </Button>
        ) : (
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon"
            aria-label={words.search}
            aria-keyshortcuts="/"
            onClick={() => to('/search')}
          >
            <Icon name="search" />
          </Button>
        )}
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-3 pt-2 pb-2 [scrollbar-gutter:stable]">
        <SidebarItem
          icon="plus"
          label={words.capture.title}
          aria-keyshortcuts="n"
          onClick={() => {
            onClose?.()
            open({ kind: 'capture' })
          }}
          className="mb-1 text-accent!"
        />
        <nav aria-label={words.menu} className="space-y-0.5">
          {places.map((p) => (
            <SidebarItem
              key={p.id}
              icon={p.icon}
              label={p.label(words)}
              active={route.page === p.id && !circle}
              onClick={() => to(pathTo(p.id))}
            />
          ))}
        </nav>
        {circles.length > 0 && (
          <SidebarGroup title={words.nav.circles}>
            {circles.map((c) => (
              <SidebarItem
                key={c.id}
                tone="own"
                label={c.name}
                count={c.people}
                active={circle === c.id}
                leading={<span data-hue={c.hue} className="size-2 rounded-full bg-hue-solid" />}
                onClick={() => to(`/people?circle=${c.id}`)}
              />
            ))}
          </SidebarGroup>
        )}
        {starred.length > 0 && (
          <SidebarGroup title={words.people.only.starred}>
            {starred.slice(0, 12).map((p) => (
              <SidebarItem
                key={p.id}
                tone="own"
                label={p.name}
                active={route.person === p.id}
                leading={<Icon name="star" size="xs" className="fill-current text-warning" />}
                onClick={() => to(`/people/${p.id}`)}
              />
            ))}
          </SidebarGroup>
        )}
      </div>
      <div className="shrink-0 px-3 pt-2 pb-3 max-lg:pb-[max(0.75rem,env(safe-area-inset-bottom))]">
        <div className="flex items-center gap-0.5">
          <button
            type="button"
            onClick={() => to('/settings/account')}
            className="flex min-h-8 min-w-0 flex-1 cursor-pointer items-center gap-2 rounded-control px-1.5 text-body text-default hover:bg-hover max-lg:min-h-11"
          >
            <Face of={me} />
            <span className="truncate">{me.name || me.email}</span>
          </button>
          <Button
            variant="ghost"
            size="sm"
            className={`ui-btn--icon ${route.page === 'tidy' ? 'bg-selected text-strong' : ''}`}
            aria-label={words.nav.tidy}
            onClick={() => to('/tidy')}
          >
            <Icon name="history" />
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className={`ui-btn--icon ${route.page === 'settings' ? 'bg-selected text-strong' : ''}`}
            aria-label={words.settings}
            aria-current={route.page === 'settings' ? 'page' : undefined}
            onClick={() => to('/settings')}
          >
            <Icon name="settings" />
          </Button>
        </div>
        <BrandLine name={words.name} version={status.version} onClick={() => to('/settings/about')} />
      </div>
    </div>
  )
}

/** The room the bar keeps under the content on a phone: its height, the gap under it and the safe area. */
export const tabBarRoom = 'max-lg:pb-[calc(6.5rem+env(safe-area-inset-bottom))]'

/** The phone's places, as OpenTodo's: a floating bar with the four most used, as icons whose names are read out, and
 * beside it the round button that writes something down. The rest is in the drawer. */
export function TabBar({ page }: { page: PageId }) {
  const { words, open } = useApp()
  return (
    <Floating>
      <nav
        aria-label={words.menu}
        className="pointer-events-auto flex flex-1 items-center rounded-full border border-soft bg-pop p-1 shadow-3"
      >
        {places.slice(0, 4).map((t) => {
          const on = page === t.id
          return (
            <button
              key={t.id}
              type="button"
              aria-current={on ? 'page' : undefined}
              onClick={() => {
                if (!on) feel('selection')
                go(pathTo(t.id))
              }}
              className={`relative flex h-12 min-w-0 flex-1 cursor-pointer flex-col items-center justify-center rounded-full select-none [-webkit-tap-highlight-color:transparent] [-webkit-touch-callout:none] ${
                on ? 'bg-raised text-accent shadow-2' : 'text-muted'
              }`}
            >
              <Icon name={t.icon} size="md" />
              <span className="sr-only">{t.label(words)}</span>
            </button>
          )
        })}
      </nav>
      <button
        type="button"
        aria-label={words.capture.title}
        onClick={() => open({ kind: 'capture' })}
        className="pointer-events-auto grid size-14 shrink-0 cursor-pointer place-items-center rounded-full bg-accent text-on-accent shadow-3 [-webkit-tap-highlight-color:transparent] active:scale-95"
      >
        <Icon name="plus" size="lg" />
      </button>
    </Floating>
  )
}

/** Fixed at the foot of a phone; the content fades under it so no text shows through. */
const Floating = ({ children }: { children: ReactNode }) => (
  <div data-phone-bar className="pointer-events-none fixed inset-x-0 bottom-0 z-bar lg:hidden">
    <div
      aria-hidden="true"
      className="absolute inset-x-0 bottom-0 h-[calc(7rem+env(safe-area-inset-bottom))] bg-linear-to-t from-ground via-ground/80 to-transparent"
    />
    <div className="relative mx-auto flex max-w-[30rem] items-center gap-3 px-4 pb-[calc(1rem+env(safe-area-inset-bottom))]">
      {children}
    </div>
  </div>
)
