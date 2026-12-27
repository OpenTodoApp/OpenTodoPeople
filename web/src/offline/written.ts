import { useSyncExternalStore } from 'react'
import { api, Refusal, type Captured, type Who } from '../api'
import { dayOf, lang } from '../app/day'
import { copyState } from './copy'
import { reach } from './reach'

/** What was written without a network, in the one field: it waits on this device and goes to the server when it answers
 * again (OpenSpec: capture, "Without a network"). These words are nowhere else yet, so a sign-in that ends leaves them,
 * and signing out takes them away. */
export type Written = {
  id: string
  text: string
  about?: Who
  /** The day it was written, which "yesterday" is said from. */
  day: string
  /** What the owner had already seen understood, when only the answer was lost. */
  items?: Captured[]
  /** The server could not tell what or whom it is about: the owner says. */
  unclear?: boolean
}

const KEY = 'otpe-written'
const MOST = 200
let list: Written[] = read()
const listeners = new Set<() => void>()

function read(): Written[] {
  try {
    const kept: unknown = JSON.parse(localStorage.getItem(KEY) ?? '[]')
    return Array.isArray(kept) ? (kept as Written[]) : []
  } catch {
    return []
  }
}

/** Changes what waits, from what is there now: another window may have changed it. Says whether there was room. */
function write(change: (now: Written[]) => Written[]): boolean {
  const next = change(read())
  try {
    if (next.length) localStorage.setItem(KEY, JSON.stringify(next))
    else localStorage.removeItem(KEY)
  } catch {
    return false
  }
  list = next
  for (const l of listeners) l()
  return true
}

/** A name for one writing, so that sent twice it is kept once. */
export const nameOne = () =>
  Array.from(crypto.getRandomValues(new Uint8Array(12)), (b) => b.toString(16).padStart(2, '0')).join('')

/** Whether a request ended without an answer. */
export const unanswered = (e: unknown) => e instanceof Refusal && e.status === 0

/** Keeps a sentence for later; false where nothing may stay on this device, or there is no room. */
export function writeLater(w: Omit<Written, 'day'> & { day?: string }): boolean {
  if (!copyState().can || !copyState().on || read().length >= MOST) return false
  return write((now) => [...now, { ...w, day: w.day ?? dayOf(new Date()) }])
}

export const leaveOut = (id: string) => void write((now) => now.filter((w) => w.id !== id))
export const forgetWritten = () => void write(() => [])

/** Whether everyone in what was understood is known, so that it can be kept. */
export const clear = (items: Captured[]) =>
  items.length > 0 && items.every((i) => !i.unsure.length && i.people.length + i.new.length > 0)

let sending = false
/** Sends what waits, in order, and says how many were kept. What is not clear stays, for the owner to say. */
export async function sendWritten(): Promise<number> {
  if (sending || reach() !== 'server') return 0
  sending = true
  let kept = 0
  try {
    for (const w of read()) {
      if (w.unclear) continue
      try {
        const items = w.items ?? (await api.capture(w.text, w.about ? [w.about.id] : [], lang(), false, w.day)).items
        if (clear(items)) {
          await api.saveCapture(items, w.id)
          leaveOut(w.id)
          kept++
          continue
        }
      } catch (e) {
        if (!(e instanceof Refusal) || e.status === 0 || e.status === 401 || e.status === 429 || e.status >= 500) break
      }
      write((now) => now.map((x) => (x.id === w.id ? { ...x, items: undefined, unclear: true } : x)))
    }
  } finally {
    sending = false
  }
  return kept
}

function subscribe(changed: () => void) {
  const other = (e: StorageEvent) => {
    if (e.key !== KEY && e.key !== null) return
    list = read()
    changed()
  }
  listeners.add(changed)
  addEventListener('storage', other)
  return () => {
    listeners.delete(changed)
    removeEventListener('storage', other)
  }
}

export const useWritten = (): Written[] => useSyncExternalStore(subscribe, () => list)
