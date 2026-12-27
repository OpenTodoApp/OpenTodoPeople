import { useState } from 'react'
import { api, type Moment, type MomentsAsked } from '../api'
import { useApp } from '../app/useApp'

/** Moments a page at a time: the first is given, and more reads the next one, until there is none. */
export function useOlder(first: { moments: Moment[]; next?: string } | undefined, asked: MomentsAsked) {
  const { fail } = useApp()
  const [older, setOlder] = useState<{ of: string; moments: Moment[]; next?: string } | null>(null)
  // What was read before the first page changed starts again.
  const of = `${JSON.stringify(asked)} ${first?.moments[0]?.id} ${first?.moments.length} ${first?.next}`
  const now = older?.of === of ? older : null
  const next = now ? now.next : first?.next
  return {
    all: [...(first?.moments ?? []), ...(now?.moments ?? [])],
    more: next
      ? () =>
          void api
            .moments({ ...asked, before: next })
            .then((r) => setOlder({ of, moments: [...(now?.moments ?? []), ...r.moments], next: r.next }), fail)
      : undefined,
  }
}
