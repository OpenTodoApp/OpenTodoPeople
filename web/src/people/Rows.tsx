import { useEffect, useRef, useState, type ReactNode } from 'react'
import { wasAt } from '../app/route'
import { useApp } from '../app/useApp'
import { Button } from '../ui'

const STEP = 80
/** How many each list had shown: going back to one finds its place again. */
const had = new Map<string, number>()

/** The rows of a list that may have thousands: the first ones, and the next as its end comes near. Everyone else is one
 * press away for who does not scroll. */
export function Rows<T>({ name, of, children }: { name: string; of: T[]; children: (one: T) => ReactNode }) {
  const { words } = useApp()
  const [shown, setShown] = useState(() => (wasAt() && had.get(name)) || STEP)
  const end = useRef<HTMLLIElement>(null)
  const left = of.length - shown
  useEffect(() => {
    const at = end.current
    if (left <= 0 || !at || typeof IntersectionObserver === 'undefined') return
    const next = () => {
      had.set(name, shown + STEP)
      setShown(shown + STEP)
    }
    const near = new IntersectionObserver(([e]) => e.isIntersecting && next(), { rootMargin: '1200px' })
    near.observe(at)
    return () => near.disconnect()
  }, [name, shown, left])
  return (
    <>
      {of.slice(0, shown).map(children)}
      {left > 0 && (
        <li ref={end} className="p-2 text-center">
          <Button variant="ghost" onClick={() => setShown(of.length)}>
            {words.people.rest(left)}
          </Button>
        </li>
      )}
    </>
  )
}
