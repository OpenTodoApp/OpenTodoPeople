import { useEffect, useState } from 'react'
import { slide } from './motion'

/** The pages of the app, by their address. */
export const PAGES = [
  'today',
  'people',
  'circles',
  'orbit',
  'places',
  'diary',
  'promises',
  'search',
  'tidy',
  'close',
  'settings',
] as const
export type PageId = (typeof PAGES)[number]
export type Route = {
  page: PageId
  /** Who, at /people/12. */
  person?: number
  /** Which, at /settings/ai; talk, at /people/12/talk. */
  section?: string
  /** What follows the question mark. */
  query: URLSearchParams
}

export function parse(path: string, search = ''): Route {
  const [first = '', second, third] = path.split('/').filter(Boolean)
  const query = new URLSearchParams(search)
  if (first === 'people' && /^\d+$/.test(second ?? '')) {
    return { page: 'people', person: Number(second), ...(third === 'talk' && { section: third }), query }
  }
  if (first === 'settings') return { page: 'settings', section: second, query }
  return { page: PAGES.find((p) => p === first) ?? 'today', query }
}

const here = () => parse(location.pathname, location.search)

/** Where the page scrolls: its column beside the sidebar, or the window on a phone. */
const scrolled = () => document.querySelector('[data-column]')?.scrollTop || window.scrollY

/** How far down the page was when the person went on from it; 0 for one just opened. */
export const wasAt = () => (history.state as { top?: number } | null)?.top ?? 0

/** Goes to an address of the app, keeping Back in the browser. */
export function go(path: string) {
  if (path === location.pathname + location.search) return
  history.replaceState({ ...(history.state as object | null), top: scrolled() }, '')
  history.pushState({ inside: true }, '', path)
  dispatchEvent(new PopStateEvent('popstate'))
}

/** Changes what the address says of the same page, as a filter chosen: Back does not go through each. */
export function say(path: string) {
  history.replaceState(history.state, '', path)
  dispatchEvent(new PopStateEvent('popstate'))
}

/** Back to where the person was, or to a page when they came from outside. */
export function back(to: string) {
  if ((history.state as { inside?: boolean } | null)?.inside) history.back()
  else go(to)
}

/** From where the sidebar and the list of settings are beside a page. */
const WIDE = '(min-width: 64rem)'

/** How deep a page is: a place, someone or the settings, one section of them on a phone. */
function depth(r: Route): number {
  if (r.page === 'settings') return r.section && !matches(WIDE) ? 2 : 1
  return r.person ? (r.section ? 2 : 1) : 0
}

const matches = (query: string) => typeof matchMedia === 'function' && matchMedia(query).matches

export function useRoute(): Route {
  const [route, setRoute] = useState(here)
  useEffect(() => {
    let shown = here()
    const on = (e: PopStateEvent) => {
      const next = here()
      // A swipe that the browser animates itself is not animated twice.
      const by = e.hasUAVisualTransition ? 0 : depth(next) - depth(shown)
      shown = next
      // The address again, not `next`: by the time a slide starts, there may be a newer one.
      slide(by, () => setRoute(here()))
    }
    addEventListener('popstate', on)
    return () => removeEventListener('popstate', on)
  }, [])
  return route
}

/** Whether the screen is at least as wide as the query says; false where there is no matchMedia (tests). */
export function useWide(query = WIDE): boolean {
  const [wide, setWide] = useState(() => matches(query))
  useEffect(() => {
    if (typeof matchMedia !== 'function') return
    const m = matchMedia(query)
    const on = () => setWide(m.matches)
    m.addEventListener('change', on)
    return () => m.removeEventListener('change', on)
  }, [query])
  return wide
}
