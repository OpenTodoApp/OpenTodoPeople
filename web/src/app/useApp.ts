import { createContext, useContext } from 'react'
import type { Choices, Circle, Field, Me, Person, Status, Who } from '../api'
import type { Words } from '../i18n/words'

/** What is open over the page. */
export type Over =
  | { kind: 'capture'; text?: string; about?: Who }
  | { kind: 'moment'; with: Who[]; moment?: string }
  | { kind: 'person'; name?: string; circle?: number }
  | { kind: 'commands' }
  | { kind: 'keys' }

/** What every screen has at hand: the words, who is known, and how to change something and say so. */
export type AppState = {
  words: Words
  me: Me
  status: Status
  today: string
  people: Person[]
  /** Whether they have been read: an empty list before that says nothing. */
  ready: boolean
  circles: Circle[]
  fields: Field[]
  choices?: Choices
  personOf: (id: number) => Person | undefined
  /** Waits for a change, reads the screens again and says what was done, with a way to undo it. What was refused is
   * said too, and answers undefined. What is not of the history here says itself how to go back. */
  act: <T>(work: Promise<T>, said?: string, back?: () => Promise<unknown>) => Promise<T | undefined>
  note: (text: string) => void
  fail: (e: unknown) => void
  open: (over: Over) => void
}

export const AppContext = createContext<AppState | null>(null)

export function useApp(): AppState {
  const app = useContext(AppContext)
  if (!app) throw new Error('useApp outside the app')
  return app
}
