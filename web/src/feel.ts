/** The feedback a gesture gives under the finger: a tick (a pull far enough), a selection (a place chosen in the bar). */
export type Feel = 'tick' | 'selection'

/** A short vibration in a browser that has one (Android), and nothing elsewhere. */
export function feel(_: Feel) {
  if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function') navigator.vibrate(8)
}
