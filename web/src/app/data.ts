import { useCallback, useEffect, useState, useSyncExternalStore } from 'react'

// What the screens read. Each asks for its own, shows the last answer at once and asks again after any change: a
// change to someone is seen by the list, the day and the circles alike, without telling each.

let version = 0
const listeners = new Set<() => void>()
const answers = new Map<string, unknown>()

/** Something was written: whatever is on the screen is read again. */
export function changed() {
  version++
  for (const l of listeners) l()
}

/** Forgets everything read, as when the person signs out. */
export function forgetAnswers() {
  answers.clear()
}

const subscribe = (l: () => void) => {
  listeners.add(l)
  return () => void listeners.delete(l)
}

export type Loaded<T> = { data?: T; failed: unknown; again: () => Promise<void> }

/** Reads something, and again after every change. The key says what it is; an empty one reads nothing. */
export function useLoad<T>(key: string, read: () => Promise<T>): Loaded<T> {
  const at = useSyncExternalStore(subscribe, () => version)
  const [, setSeen] = useState(0)
  const [failed, setFailed] = useState<unknown>(null)
  const again = useCallback(async () => {
    if (!key) return
    try {
      answers.set(key, await read())
      setFailed(null)
    } catch (e) {
      setFailed(e)
    }
    setSeen((n) => n + 1)
    // The key says what read reads: a new function for the same key is no reason to ask again.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [key])
  useEffect(() => {
    let gone = false
    if (!key) return
    const mine = at
    read().then(
      (answer) => {
        // An answer older than the last change would show what was there before it.
        if (mine !== version && answers.has(key)) return
        answers.set(key, answer)
        if (gone) return
        setFailed(null)
        setSeen((n) => n + 1)
      },
      (e: unknown) => !gone && setFailed(e),
    )
    return () => {
      gone = true
    }
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [key, at])
  return { data: answers.get(key) as T | undefined, failed, again }
}
