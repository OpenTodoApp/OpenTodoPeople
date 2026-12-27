import type { Choices, Circle, Me, Person, Status, Today } from '../api'
import type { Words } from '../i18n/words'
import type { AppState } from './useApp'

// A server for the tests and the workbench: a few people, and an empty answer to whatever else the app asks.

export const TODAY = '2026-12-27'
export const me: Me = { email: 'ada@example.com', name: 'Ada' }
export const status: Status = { version: '1', demo: false, setup: false, me }

export const someone = (id: number, name: string, more: Partial<Person> = {}): Person => ({
  id,
  name,
  hue: 'teal',
  interests: [],
  rhythm: null,
  every: 0,
  circles: [],
  created: `${TODAY}T08:00:00Z`,
  updated: `${TODAY}T08:00:00Z`,
  ...more,
})
export const marta = someone(1, 'Marta Ferri', { every: 14, circles: [1], last: '2026-12-01', starred: true })
export const tom = someone(2, 'Tom Okafor', { every: 60, circles: [2], last: '2026-11-20', place: 'London' })
export const people = [marta, tom]
export const circles: Circle[] = [
  { id: 1, name: 'Close friends', hue: 'orange', rhythm: 14, people: 1 },
  { id: 2, name: 'Friends', hue: 'teal', rhythm: 60, people: 1 },
]
export const choices: Choices = {
  today: TODAY,
  hellos: 3,
  before: 14,
  memories: true,
  timezone: 'Europe/Rome',
  digest: '08:30',
  ahead: 0,
  language: 'en',
  sort: 'name',
  kinds: [],
  page: ['next', 'promises', 'remember', 'moments'],
  sections: ['next', 'promises', 'remember', 'moments', 'gifts'],
  moments: ['met', 'call', 'message'],
  services: ['signal'],
  ties: ['friend'],
  hues: ['orange', 'teal'],
}
export const day: Today = {
  day: TODAY,
  hellos: [{ ...marta, state: 'open', next: [] }],
  more: false,
  dates: [],
  promises: [],
  appointments: [],
  suggested: [],
  matters: [],
  memories: [],
}

const answers: Record<string, unknown> = {
  status,
  people: { people },
  circles: { circles },
  fields: { fields: [] },
  choices,
  today: day,
  appearance: {
    mode: 'system',
    light: 'builtin:opentodo-light',
    dark: 'builtin:opentodo-dark',
    accent: '',
    themes: [],
  },
  push: { key: '', devices: [] },
  hooks: { hooks: [] },
  tokens: { tokens: [] },
  calendars: { calendars: [] },
  books: { books: [] },
  notes: { notes: [] },
  matters: { people: [] },
  tasks: { tasks: [] },
  ties: { ties: [] },
  moments: { moments: [] },
  history: { history: [] },
}

/** The answer to a read, or nothing when it is for the test to answer. */
export function answer(url: string, method = 'GET'): Response | undefined {
  const what = /^\/api\/v1\/([\w/]+)/.exec(url)?.[1] ?? ''
  if (method === 'GET' && what in answers) return new Response(JSON.stringify(answers[what]))
}

/** What a screen has at hand, for one drawn alone. */
export const pretend = (words: Words, more: Partial<AppState> = {}): AppState => ({
  words,
  me,
  status,
  today: TODAY,
  people,
  ready: true,
  circles,
  fields: [],
  choices,
  personOf: (id) => people.find((p) => p.id === id),
  act: (work) => work.catch(() => undefined),
  note: () => {},
  fail: () => {},
  open: () => {},
  ...more,
})
