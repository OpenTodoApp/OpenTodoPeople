import { lazy, Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { api, Refusal, type Me, type Status } from '../api'
import type { Words } from '../i18n/words'
import { CommandBar } from '../keys/CommandBar'
import type { Command } from '../keys/commands'
import { KeySheet } from '../keys/KeySheet'
import { useKeys } from '../keys/useKeys'
import { copyState } from '../offline/copy'
import { useReach } from '../offline/reach'
import { sendWritten, useWritten } from '../offline/written'
import { Capture } from '../people/Capture'
import { CirclesPage } from '../people/CirclesPage'
import { ClosePage } from '../people/ClosePage'
import { DiaryPage } from '../people/DiaryPage'
import { MomentDialog } from '../people/MomentDialog'
import { OrbitPage } from '../people/OrbitPage'
import { PeoplePage } from '../people/PeoplePage'
import { PersonDialog } from '../people/PersonDialog'
import { PersonPage } from '../people/PersonPage'
import { PlacesPage } from '../people/PlacesPage'
import { PromisesPage } from '../people/PromisesPage'
import { SearchPage } from '../people/SearchPage'
import { TalkPage } from '../people/TalkPage'
import { TidyPage } from '../people/TidyPage'
import { TodayPage } from '../today/TodayPage'
import { Button, Dialog, Drawer, Icon, PullToRefresh, Sheet } from '../ui'
import { changed, useLoad } from './data'
import { dayOf } from './day'
import { pathTo, places, Sidebar, TabBar, tabBarRoom } from './Menu'
import { go, useRoute, wasAt } from './route'
import { AppContext, type AppState, type Over } from './useApp'

const SettingsView = lazy(() => import('../settings/SettingsView').then((m) => ({ default: m.SettingsView })))

type Said = { text: string; undo?: () => Promise<unknown>; bad?: boolean }

/** The app of who is signed in: the menu, the page the address says, and what opens over it. */
export function Shell({
  words,
  status,
  me,
  onMe,
  onOut,
}: {
  words: Words
  status: Status
  me: Me
  onMe: (me: Me) => void
  onOut: () => void
}) {
  const route = useRoute()
  const reach = useReach()
  const { data: known } = useLoad('people', () => api.people())
  const { data: ordered } = useLoad('circles', api.circles)
  const { data: own } = useLoad('fields', api.fields)
  const { data: choices } = useLoad('choices', api.choices)
  /** Until the server says which day it is. */
  const [here] = useState(() => dayOf(new Date()))
  const [over, setOver] = useState<Over | null>(() => shared())
  const [drawer, setDrawer] = useState(false)
  const [said, setSaid] = useState<Said | null>(null)

  const fail = useCallback(
    (e: unknown) => {
      if (e instanceof Refusal && e.status === 401) return onOut()
      setSaid({ text: e instanceof Refusal && e.message ? e.message : words.offline, bad: true })
    },
    [words, onOut],
  )
  const people = useMemo(() => known?.people ?? [], [known])
  const byId = useMemo(() => new Map(people.map((p) => [p.id, p])), [people])

  const app = useMemo<AppState>(
    () => ({
      words,
      me,
      status,
      today: choices?.today ?? here,
      people,
      ready: !!known,
      circles: ordered?.circles ?? [],
      fields: own?.fields ?? [],
      choices,
      personOf: (id) => byId.get(id),
      act: async (work, text, back) => {
        try {
          const done = await work
          changed()
          const { change, changes } = (done ?? {}) as { change?: number; changes?: number[] }
          const list = changes ?? (change ? [change] : [])
          const undo = async () => {
            for (const c of [...list].reverse()) await api.undo(c)
          }
          setSaid(text ? { text, undo: back ?? (list.length ? undo : undefined) } : null)
          return done
        } catch (e) {
          fail(e)
        }
      },
      note: (text) => setSaid({ text }),
      fail,
      open: setOver,
    }),
    [words, me, status, here, choices, people, known, ordered, own, byId, fail],
  )

  useEffect(() => {
    if (!said) return
    const t = setTimeout(() => setSaid(null), said.undo ? 9000 : 6000)
    return () => clearTimeout(t)
  }, [said])

  // Someone may have changed something elsewhere, or the day: read again when the app is looked at after a while.
  const seen = useRef(0)
  useEffect(() => {
    seen.current = Date.now()
    const on = () => {
      if (document.visibilityState !== 'visible') seen.current = Date.now()
      else if (Date.now() - seen.current > 60_000) changed()
    }
    document.addEventListener('visibilitychange', on)
    return () => document.removeEventListener('visibilitychange', on)
  }, [])

  async function undo(back: () => Promise<unknown>) {
    setSaid(null)
    try {
      await back()
      setSaid({ text: words.undone })
    } catch (e) {
      fail(e)
    }
    changed()
  }

  // What was written without a network goes when the server answers again.
  const waiting = useWritten().some((w) => !w.unclear)
  useEffect(() => {
    if (reach !== 'server' || !waiting) return
    void sendWritten().then((n) => {
      if (!n) return
      changed()
      setSaid({ text: words.capture.sent(n) })
    })
  }, [reach, waiting, words])

  // A page begins at its top, and going back finds it where it was.
  const column = useRef<HTMLDivElement>(null)
  const at = `${route.page} ${route.person ?? ''} ${route.person ? (route.section ?? '') : ''}`
  useEffect(() => {
    const top = wasAt()
    column.current?.scrollTo?.({ top })
    if (typeof matchMedia === 'function' && !matchMedia('(min-width: 64rem)').matches) window.scrollTo?.({ top })
    const name = route.person ? byId.get(route.person)?.name : places.find((p) => p.id === route.page)?.label(words)
    document.title = name ? `${name} · ${words.name}` : words.name
    // The name of someone may come after their page: only the title follows it.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [at])

  useKeys({
    commands: () => setOver({ kind: 'commands' }),
    capture: () => setOver({ kind: 'capture', about: route.person ? byId.get(route.person) : undefined }),
    addPerson: () => setOver({ kind: 'person' }),
    search: () => go('/search'),
    help: () => setOver({ kind: 'keys' }),
    goToday: () => go('/'),
    goPeople: () => go('/people'),
    goPromises: () => go('/promises'),
    goDiary: () => go('/diary'),
    goOrbit: () => go('/orbit'),
    goCircles: () => go('/circles'),
    goPlaces: () => go('/places'),
    goSettings: () => go('/settings'),
  })

  // The first time, the day is the one of the device the owner is on.
  const unset = choices?.timezone === '' && !status.demo
  useEffect(() => {
    if (!unset) return
    const { timeZone } = Intl.DateTimeFormat().resolvedOptions()
    const language = document.documentElement.lang === 'it' ? 'it' : 'en'
    api.choose({ timezone: timeZone, language }).then(changed, () => {}) // the next time
  }, [unset])

  const close = () => setOver(null)
  const menu = () => setDrawer(true)
  const page = () => {
    switch (route.page) {
      case 'today':
        return <TodayPage onMenu={menu} />
      case 'people':
        if (route.person && route.section === 'talk') return <TalkPage key={route.person} id={route.person} />
        return route.person ? (
          <PersonPage key={route.person} id={route.person} />
        ) : (
          <PeoplePage key={route.query.get('q') === null ? 'all' : 'found'} query={route.query} onMenu={menu} />
        )
      case 'circles':
        return <CirclesPage onMenu={menu} />
      case 'orbit':
        return <OrbitPage query={route.query} onMenu={menu} />
      case 'places':
        return <PlacesPage onMenu={menu} />
      case 'promises':
        return <PromisesPage query={route.query} onMenu={menu} />
      case 'diary':
        return <DiaryPage query={route.query} onMenu={menu} />
      case 'search':
        return <SearchPage query={route.query} onMenu={menu} />
      case 'tidy':
        return <TidyPage onMenu={menu} />
      case 'close':
        return <ClosePage />
      case 'settings':
        return (
          <Suspense fallback={<div className="flex-1" />}>
            <SettingsView
              words={words}
              me={me}
              demo={status.demo}
              version={status.version}
              section={route.section}
              onMe={onMe}
              onOut={onOut}
            />
          </Suspense>
        )
    }
  }
  const settings = route.page === 'settings'
  return (
    <AppContext value={app}>
      <div
        className={`flex min-h-dvh flex-col bg-canvas max-lg:bg-ground lg:h-dvh lg:min-h-0 lg:bg-sidebar ${settings ? '' : tabBarRoom}`}
      >
        <a
          href="#page"
          className="sr-only focus:not-sr-only focus:absolute focus:z-overlay focus:m-2 focus:rounded-control focus:bg-pop focus:p-2"
        >
          {words.skipTo}
        </a>
        {status.demo && (
          <p role="status" className="bg-info-soft px-4 py-1.5 text-center text-meta text-on-info-soft">
            {words.demo}
          </p>
        )}
        {reach !== 'server' && (
          <p role="status" className="bg-warning-soft px-4 py-1.5 text-center text-meta text-on-warning-soft">
            {reach === 'no-network' ? words.copyNoNetwork : words.copyNoServer}{' '}
            {copyState().can && copyState().on ? words.copyWrite : words.copyNoWrite}
          </p>
        )}
        <div className="flex w-full flex-1 lg:min-h-0">
          <aside data-sidebar aria-label={words.name} className="hidden w-60 shrink-0 lg:block lg:min-h-0">
            <Sidebar route={route} />
          </aside>
          <Sheet>
            <div
              ref={column}
              data-column
              id="page"
              tabIndex={-1}
              className={`w-full min-w-0 outline-none lg:min-h-0 ${settings ? 'flex' : 'lg:overflow-y-auto'}`}
            >
              <PullToRefresh words={words} onRefresh={async () => changed()} />
              {page()}
            </div>
          </Sheet>
        </div>
        {!settings && <TabBar page={route.page} />}

        {drawer && (
          <Drawer words={words} onClose={() => setDrawer(false)}>
            <Sidebar route={route} onClose={() => setDrawer(false)} />
          </Drawer>
        )}
        {over?.kind === 'capture' && (
          <Dialog
            title={over.about ? words.capture.about(over.about.name) : words.capture.title}
            words={words}
            onClose={close}
          >
            <Capture about={over.about} start={over.text} focus onKept={close} />
            <p className="text-meta leading-relaxed text-muted">{words.capture.tips}</p>
          </Dialog>
        )}
        {over?.kind === 'moment' && <MomentDialog people={over.with} kind={over.moment} onClose={close} />}
        {over?.kind === 'person' && <PersonDialog name={over.name} circle={over.circle} onClose={close} />}
        {over?.kind === 'keys' && <KeySheet words={words} onClose={close} />}
        {over?.kind === 'commands' && <CommandBar words={words} commands={commandsOf(app)} onClose={close} />}
        <Toast
          words={words}
          said={said}
          high={!settings}
          onUndo={(back) => void undo(back)}
          onClose={() => setSaid(null)}
        />
      </div>
    </AppContext>
  )
}

/** Everything the command bar can do: go to a place or to someone, and begin something. */
function commandsOf({ words, people, circles, open }: AppState): Command[] {
  return [
    {
      id: 'capture',
      group: 'do',
      icon: 'plus',
      label: words.capture.title,
      shortcut: 'capture',
      run: () => open({ kind: 'capture' }),
    },
    {
      id: 'person',
      group: 'do',
      icon: 'user-plus',
      label: words.people.add,
      shortcut: 'addPerson',
      run: () => open({ kind: 'person' }),
    },
    {
      id: 'keys',
      group: 'do',
      icon: 'circle-help',
      label: words.allKeys,
      shortcut: 'help',
      run: () => open({ kind: 'keys' }),
    },
    ...places.map((p): Command => ({
      id: p.id,
      group: 'go',
      icon: p.icon,
      label: p.label(words),
      run: () => go(pathTo(p.id)),
    })),
    { id: 'search', group: 'go', icon: 'search', label: words.search, shortcut: 'search', run: () => go('/search') },
    { id: 'close', group: 'go', icon: 'circle-dot', label: words.closeness.title, run: () => go('/close') },
    { id: 'tidy', group: 'go', icon: 'history', label: words.nav.tidy, run: () => go('/tidy') },
    {
      id: 'settings',
      group: 'go',
      icon: 'settings',
      label: words.settings,
      shortcut: 'goSettings',
      run: () => go('/settings'),
    },
    ...circles.map((c): Command => ({
      id: `c${c.id}`,
      group: 'people',
      icon: 'circle-dot',
      kind: words.nav.circle,
      label: c.name,
      typed: true,
      run: () => go(`/people?circle=${c.id}`),
    })),
    ...people.map((p): Command => ({
      id: `p${p.id}`,
      group: 'people',
      icon: 'user-round',
      kind: p.work,
      label: p.nickname ? `${p.name} “${p.nickname}”` : p.name,
      typed: true,
      run: () => go(`/people/${p.id}`),
    })),
  ]
}

/** What was just done, with the way to undo it, for some seconds at the foot of the window. The region is always there,
 * so a screen reader hears what comes into it. */
function Toast({
  words,
  said,
  high,
  onUndo,
  onClose,
}: {
  words: Words
  said: Said | null
  high: boolean
  onUndo: (back: () => Promise<unknown>) => void
  onClose: () => void
}) {
  // Over a dialog too, which is above everything else of the page: a popover is above both.
  const box = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (said) box.current?.showPopover?.()
    else if (box.current?.matches(':popover-open')) box.current.hidePopover()
  }, [said])
  return (
    <div
      ref={box}
      popover="manual"
      aria-live="polite"
      className={`pointer-events-none fixed inset-auto inset-x-4 m-0 w-auto justify-center border-0 bg-transparent p-0 ${said ? 'flex' : ''} ${high ? 'bottom-[calc(1rem+env(safe-area-inset-bottom))] max-lg:bottom-[calc(6rem+env(safe-area-inset-bottom))]' : 'bottom-[calc(1rem+env(safe-area-inset-bottom))]'}`}
    >
      {said && (
        <div
          data-holds-notice
          className="toast-in pointer-events-auto flex max-w-md items-center gap-2 rounded-surface border border-default bg-pop py-1.5 ps-3 pe-1.5 text-body text-default shadow-3"
        >
          <span className={said.bad ? 'text-danger' : 'text-success'}>
            <Icon name={said.bad ? 'x' : 'check'} />
          </span>
          <p role={said.bad ? 'alert' : undefined} className="min-w-0 py-1 wrap-anywhere">
            {said.text}
          </p>
          {said.undo && (
            <Button
              variant="ghost"
              size="sm"
              className="text-accent! max-lg:min-h-10"
              onClick={() => onUndo(said.undo!)}
            >
              {words.undo}
            </Button>
          )}
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.close} onClick={onClose}>
            <Icon name="x" size="xs" />
          </Button>
        </div>
      )}
    </div>
  )
}

/** What another app shared here, or an address that asks to write something: /share?text=…, /add?text=… */
function shared(): Over | null {
  if (!/^\/(share|add)\/?$/.test(location.pathname)) return null
  const q = new URLSearchParams(location.search)
  const text = [...new Set(['title', 'text', 'url'].map((k) => q.get(k)?.trim()).filter(Boolean))].join(' ')
  history.replaceState(null, '', '/')
  return { kind: 'capture', text: text.slice(0, 2000) }
}
