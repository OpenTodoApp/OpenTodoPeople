import { useEffect, useSyncExternalStore } from 'react'
import { api, type Person } from '../api'
import { reach } from './reach'

/** The copy on this device: everyone and their pages, to read without a network (OpenSpec: shell, "Offline"). The
 * service worker (public/sw.js) keeps every answer the app reads; this takes the pages of people nobody opened yet,
 * quietly, and only those that changed. It is about other people: it goes when the owner signs out, or says so. */
export const DATA = 'otpe-data-1'
const INDEX = '/offline/index'
/** Its being there tells the service worker to keep nothing. */
const OFF = '/offline/off'
const SHELL = 'otpe-shell-1'

const AT_ONCE = 2
const EVERY = 30 * 60_000
const MOST = 2000

/** The version of each person's page that is here. */
type Index = Record<string, string>
export type CopyState = { on: boolean; can: boolean; working: boolean; people: number }

const can = () => typeof caches !== 'undefined' && 'serviceWorker' in navigator
let state: CopyState = { on: true, can: can(), working: false, people: 0 }
const listeners = new Set<() => void>()
function set(change: Partial<CopyState>) {
  state = { ...state, ...change }
  for (const l of listeners) l()
}

/** What is so now, outside of a component. */
export const copyState = () => state

async function look() {
  if (!can()) return
  const off = await (await caches.open(SHELL)).match(OFF)
  set({ on: !off, people: Object.keys(await readIndex()).length })
}

async function readIndex(): Promise<Index> {
  const r = await (await caches.open(DATA)).match(INDEX)
  return r ? ((await r.json()) as Index) : {}
}

const versionOf = (p: Person) => `${p.updated} ${p.last ?? ''}`

let run = 0
/** Takes what is new. One pass at a time: a second ends the first. */
export async function takeCopy() {
  if (!can() || reach() !== 'server') return
  await look()
  if (!state.on) return
  const mine = ++run
  const { people } = await api.people()
  const cache = await caches.open(DATA)
  const have = await readIndex()
  const index: Index = {}
  const due: Person[] = []
  for (const p of people.slice(0, MOST)) {
    if (have[p.id] === versionOf(p)) index[p.id] = have[p.id]
    else due.push(p)
  }
  for (const gone of Object.keys(have))
    if (!people.some((p) => String(p.id) === gone)) await cache.delete(`/api/v1/people/${gone}`)
  set({ working: due.length > 0 })
  const next = async (): Promise<void> => {
    const p = due.shift()
    if (!p || mine !== run) return
    const path = `/api/v1/people/${p.id}`
    const r = await fetch(path)
    if (!r.ok || r.headers.has('Otpe-Copy')) return void (due.length = 0) // the server is gone, or the session is
    if (mine !== run) return
    await cache.put(path, r)
    if (p.photo) {
      const photo = `/api/v1/photos/${p.photo}`
      if (!(await cache.match(photo))) await cache.add(photo).catch(() => {})
    }
    index[p.id] = versionOf(p)
    return next()
  }
  try {
    await Promise.all(Array.from({ length: AT_ONCE }, next))
    if (mine === run) {
      await cache.put(INDEX, new Response(JSON.stringify(index)))
      set({ people: Object.keys(index).length })
    }
  } finally {
    if (mine === run) set({ working: false })
  }
}

/** Keeps the copy new while someone is signed in: soon after the app opens, then now and then. */
export function useCopy(signedIn: boolean) {
  useEffect(() => {
    if (!signedIn || !can()) return
    const take = () => void takeCopy().catch(() => {}) // no room or no network: the next time
    const soon = setTimeout(take, 4000)
    const often = setInterval(take, EVERY)
    return () => {
      clearTimeout(soon)
      clearInterval(often)
    }
  }, [signedIn])
}

export function useCopyState(): CopyState {
  useEffect(() => void look().catch(() => {}), [])
  return useSyncExternalStore(
    (l) => {
      listeners.add(l)
      return () => void listeners.delete(l)
    },
    () => state,
  )
}

export async function turnCopy(on: boolean) {
  const shell = await caches.open(SHELL)
  if (on) {
    await shell.delete(OFF)
    set({ on })
    return takeCopy()
  }
  await shell.put(OFF, new Response('off'))
  set({ on, people: 0 })
  forgetCopy()
}

/** Everything about anyone goes from this device. */
export function forgetCopy() {
  run++
  if (!can()) return
  void caches.delete(DATA)
  navigator.serviceWorker.controller?.postMessage('forget')
}
