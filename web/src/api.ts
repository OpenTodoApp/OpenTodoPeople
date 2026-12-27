import { heard } from './offline/reach'
import type { Hue } from './ui'
import type { ThemeDocument } from './theme/kit/theme-kit.js'

/** The server's API, as the app uses it. Every call is same-origin; the cookie signs in. */

/** The covers the app draws for its owner, beside their initials (ui/Face.tsx). */
export type Cover = 'sun' | 'arches' | 'tiles' | 'peaks' | 'moon'
export type Drawn = { kind: 'initials' | Cover; hue: Hue }
/** How the owner is drawn; their photo's version changes with it. */
export type FaceOf = Drawn | { kind: 'photo'; version: string }
/** Who is signed in: the owner, the one person of this server. */
export type Me = { email: string; name: string; face?: FaceOf; demo?: boolean; sso?: SSO }
/** The owner's OpenID Connect provider: whether they connected it, and as whom. */
export type SSO = { name: string; only: boolean; connected: boolean; as?: string }
export type Status = {
  version: string
  demo: boolean
  setup: boolean
  me?: Me
  ai?: boolean
  sso?: Pick<SSO, 'name' | 'only'>
}

/** How the app looks: a theme for each side, `builtin:<id>` or `user:<id>`. */
export type Mode = 'system' | 'light' | 'dark'
export type Side = 'light' | 'dark'
export type Theme = { id: string; name: string; author: string; kind: Side; theme?: ThemeDocument }
export type Appearance = { mode: Mode; light: string; dark: string; accent: string; themes: Theme[] }
/** What can be changed of the appearance; what is left out stays. */
export type AppearanceChange = Partial<Pick<Appearance, 'mode' | 'accent' | Side>>

/** A day is written 2026-12-27, everywhere. */
export type Day = string
/** Someone, as they are beside something else. */
export type Who = { id: number; name: string; photo?: string; hue: Hue }
export type Person = Who & {
  given?: string
  family?: string
  nickname?: string
  pronouns?: string
  work?: string
  role?: string
  place?: string
  timezone?: string
  about?: string
  howMet?: string
  metOn?: Day
  interests: string[]
  starred?: boolean
  /** Kept from the AI and from every token. */
  private?: boolean
  archived?: boolean
  diedOn?: string
  /** Every how many days to be in touch, if it is their own; every is the one that counts, from a circle too, 0 none. */
  rhythm: number | null
  every: number
  restUntil?: Day
  circles: number[]
  last?: Day
  lastKind?: string
  created: string
  updated: string
}
/** The server keeps the name someone has in a messaging app as a handle, with the app as its label; here the app is the
 * kind. */
export type Way = { kind: string; label?: string; value: string }
const PLAIN = ['email', 'phone', 'address', 'link', 'handle']
const wayHere = (w: Way): Way => (w.kind === 'handle' && w.label ? { kind: w.label, value: w.value } : w)
const wayThere = (w: Way): Way => (PLAIN.includes(w.kind) ? w : { kind: 'handle', label: w.kind, value: w.value })
const there = (e: PersonEdit): PersonEdit => (e.ways ? { ...e, ways: e.ways.map(wayThere) } : e)

/** Someone in no circle and without a rhythm, with an appointment around these days. */
export type Loose = Person & { next?: Appointment; times: number }
/** Someone in the owner's calendar who is not here. */
export type Stranger = { email: string; name: string; times: number; day: Day; title: string }

export type ImportantDate = {
  id: number
  person: number
  kind: string
  label?: string
  month: number
  day: number
  year?: number
  before: number | null
}
/** A date that comes, with whose it is. */
export type Coming = ImportantDate & Omit<Who, 'id'> & { next: Day; turns?: number; died?: boolean }
export type NoteKind = 'remember' | 'next' | 'promise' | 'gift'
export type Note = {
  id: number
  person: number
  name: string
  kind: NoteKind
  text: string
  url?: string
  topic?: string
  /** Who promised. */
  who: 'me' | 'them'
  day?: Day
  done: string | null
  private?: boolean
  /** The task of OpenTodo it became. */
  task?: string
  created: string
}
export type Tie = { id: number; person: number; name: string; kind: string }
/** A tie seen from outside: b is a's kind. */
export type Knot = { a: number; b: number; kind: string }
/** Who may be something to someone, because of what another is to both. */
export type MaybeTie = Who & { kind: string; through: string }
/** An open task of the owner's OpenTodo, with whom of the people here it is about. */
export type OpenTask = {
  id: string
  title: string
  kind: 'waiting' | 'talk' | 'do'
  day?: Day
  url?: string
  done?: boolean
  with: Who[]
}
/** One thing open with someone: a note here or a task there. */
export type Matter = { note: Note; task?: undefined } | { task: OpenTask; note?: undefined }
export const OPEN = ['waiting', 'talk', 'mine'] as const
/** What is open with someone: what they owe the owner, what to talk about, what the owner has to do. */
export type Matters = { person: Who } & Record<(typeof OPEN)[number], Matter[]>
/** All that is written about someone. */
export type Dossier = Person & {
  ways: Way[]
  fields: Record<string, string>
  dates: ImportantDate[]
  notes: Note[]
  ties: Tie[]
}
export type Moment = {
  id: number
  kind: string
  day: Day
  time?: string
  text?: string
  place?: string
  private?: boolean
  origin?: string
  with: Who[]
  /** Something that changed in their life, and not a time they were in touch: its day may be only a year or a month. */
  life?: boolean
  photos?: Picture[]
}
/** A photo of a moment, whole and small. */
export type Picture = { id: number; photo: string; small: string; width: number; height: number }
export type MomentsAsked = {
  person?: number
  before?: string
  limit?: number
  from?: string
  to?: string
  life?: boolean
  photos?: boolean
}
export type Appointment = {
  id: number
  source: string
  day: Day
  time?: string
  title: string
  place?: string
  with: Who[]
}
export type PersonView = {
  person: Dossier
  moments: Moment[]
  /** What changed in their life, the last first. */
  life: Moment[]
  /** Where the older moments go on. */
  next?: string
  /** How many moments each month, as 2026-11. */
  months: Record<string, number>
  appointments: Appointment[]
  tasks: OpenTask[]
  maybe: MaybeTie[]
}
export type Hello = Person & {
  state: 'open' | 'done' | 'later'
  moment?: Moment
  next: Note[]
  life?: Moment
  task?: string
}
export type Today = {
  day: Day
  hellos: Hello[]
  more: boolean
  dates: Coming[]
  promises: Note[]
  appointments: Appointment[]
  /** What was in the calendar with someone, to keep as a moment. */
  suggested: Appointment[]
  /** What is open with those of the appointments. */
  matters: Matters[]
  /** Moments of these days in other years. */
  memories: Moment[]
}
export type Circle = { id: number; name: string; hue: Hue; rhythm: number; people: number }
export type FieldKind = 'text' | 'number' | 'date' | 'yesno' | 'choice' | 'link'
export type Field = { id: number; name: string; kind: FieldKind; options: string[] }

export type PersonEdit = Partial<{
  name: string
  given: string
  family: string
  nickname: string
  pronouns: string
  work: string
  role: string
  place: string
  timezone: string
  about: string
  howMet: string
  metOn: string
  interests: string[]
  hue: string
  starred: boolean
  private: boolean
  archived: boolean
  diedOn: string
  /** -1 goes back to the circles' rhythm, 0 is none. */
  rhythm: number
  circles: number[]
  ways: Way[]
  fields: Record<string, string>
  birthday: string
}>
export type MomentEdit = Partial<{
  kind: string
  day: Day
  time: string
  text: string
  place: string
  private: boolean
  people: number[]
}>
export type NoteEdit = Partial<{
  kind: NoteKind
  text: string
  url: string
  topic: string
  who: 'me' | 'them'
  day: Day
  done: boolean
  private: boolean
}>
export type DateEdit = Partial<{ kind: string; label: string; on: string; before: number }>
export type CircleEdit = Partial<{ name: string; hue: string; rhythm: number; position: number }>
export type FieldEdit = Partial<{ name: string; kind: FieldKind; options: string[]; position: number }>
export type Many = {
  people: number[]
  addCircle?: number
  removeCircle?: number
  archived?: boolean
  starred?: boolean
  delete?: boolean
}
/** What a change is known by, to undo it. */
export type Changed = { change: number; id?: number }

export type CapturedKind = 'moment' | NoteKind | 'birthday'
/** One thing understood in what was written. */
export type Captured = {
  kind: CapturedKind
  people: number[]
  /** Words that may be one of several people. */
  unsure: { word: string; ids: number[] }[]
  /** Names of nobody known. */
  new: string[]
  text: string
  day?: Day
  time?: string
  moment?: string
  who?: 'me' | 'them'
  on?: string
}

export type Sort = 'name' | 'family' | 'last' | 'added'
export type OwnKind = { id: string; name: string; silent?: boolean }
export type Choices = {
  today: Day
  hellos: number
  before: number
  memories: boolean
  timezone: string
  digest: string
  /** How many minutes before an appointment to say what is open with them; 0 never. */
  ahead: number
  language: 'en' | 'it'
  sort: Sort
  kinds: OwnKind[]
  /** The parts of a person's page, in order; those of sections left out are hidden. */
  page: string[]
  sections: string[]
  moments: string[]
  services: string[]
  ties: string[]
  hues: Hue[]
}
export type ChoicesEdit = Partial<
  Pick<Choices, 'hellos' | 'before' | 'memories' | 'timezone' | 'digest' | 'ahead' | 'language' | 'sort' | 'page'> & {
    kinds: (Omit<OwnKind, 'id'> & { id?: string })[]
  }
>

export type Found = { people: Person[]; moments: Moment[]; notes: Note[] }
export type Pair = { a: Person; b: Person; why: string }
export type HistoryLine = {
  id: number
  at: string
  by?: string
  what: string
  label?: string
  people: number[]
  undone?: boolean
}
/** An article kept in OpenTodo Read that one of someone's interests finds. */
export type Article = { title: string; url: string; source: string; keptAt: string; interest: string }

/** What a file holds before it is taken, and what was done with it after. */
export type Import = {
  kind: string
  people: number
  done?: { added: number; filled: number; same: number; skipped: string[]; change?: number }
  /** A table asks which column is what. */
  table?: { header: string[]; sample: string[][]; rows: number; columns: string[] }
  targets?: string[]
  /** Who is in it, to take only some. */
  names?: string[]
}

export type Provider = 'anthropic' | 'openai' | 'gemini' | 'ollama' | 'compatible' | 'demo'
/** The AI the person set up. The key is never sent back: hasKey says whether one is saved. */
export type AIConfig = { provider: Provider | ''; baseUrl: string; model: string; hasKey: boolean; ready: boolean }
/** The configuration the app sends: a key left out keeps the saved one, an empty key removes it. */
export type AIInput = { provider: Provider; model: string; baseUrl: string; key?: string }
export type AIWait = { minutes: number; choices: number[] }
export type Tried = { ok: boolean; model: string; answer?: string; problem?: string; why?: string }
export type Used = { month: string; model: string; requests: number; in: number; out: number }

export type Token = { id: string; name: string; created: string; used?: string; app?: boolean; readOnly?: boolean }
export type Device = {
  id: string
  name: string
  allowedAt: string
  sentAt?: string
  problem?: string
  here?: boolean
}

/** What happens between People and the person's OpenTodo. */
export type OTDChoices = {
  promises: boolean
  hellos: boolean
  dates: boolean
  datesAhead: number
  calendar: boolean
  tasks: boolean
  project: string
  projectName: string
  labels: string[]
  /** Whether the open tasks about someone are beside them. */
  beside: boolean
  waitingLabel: string
  talkLabel: string
}
export type OTDView = {
  linked: boolean
  url?: string
  account?: string
  choices: OTDChoices
  checkedAt?: string
  problem?: string
  /** How many tasks are open there. */
  open: number
}
export type OTDNamed = { id: string; name: string }
export type OTDWhy = 'unreachable' | 'token' | 'scope'
export type OTDTried = {
  ok: boolean
  account?: string
  projects?: OTDNamed[]
  labels?: OTDNamed[]
  problem?: string
  why?: string
}
export type OTDDone = { sent: number; doneHere: number; doneThere: number; events: number; problem?: string }
export type ReadLink = { linked: boolean; url: string }
/** A calendar it reads. One with a login is of an account (CalDAV), where an appointment can be put too. */
export type Calendar = { id: string; name: string; login?: string; checked?: string; problem?: string }
/** A calendar found in an account, to choose. */
export type Place = { url: string; name: string }
export type Plan = {
  people: number[]
  title: string
  day: string
  time: string
  minutes: number
  place: string
  calendar?: string
}
export type Book = {
  id: string
  name: string
  url: string
  login: string
  checked?: string
  problem?: string
  choose: boolean
  chosen: number
}
/** A card of an address book elsewhere: whether the owner chose it, and whether it is here already. */
export type Card = { id: string; name: string; detail?: string; chosen: boolean; here: boolean }
export type Hook = { id: string; url: string; created: string; told?: string; problem?: string }
export type Backup = { name: string; size: number; createdAt: string }

/** A refusal of the server: a code for the app and a sentence for the person. */
export class Refusal extends Error {
  readonly status: number
  readonly code: string
  /** The address it is about, when it may not be the one asked for. */
  readonly url?: string
  constructor(status: number, code: string, message: string, url?: string) {
    super(message)
    this.status = status
    this.code = code
    this.url = url
  }
}

async function call<T>(
  method: string,
  path: string,
  body?: unknown,
  raw?: string | Blob | FormData,
  more?: Record<string, string>,
  keepalive?: boolean,
): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json', ...more }
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  // The browser writes a form's own, with what parts it.
  if (raw !== undefined && !(raw instanceof FormData))
    headers['Content-Type'] = typeof raw === 'string' ? 'text/plain' : 'application/octet-stream'
  let r: Response
  try {
    r = await fetch(path, {
      method,
      headers,
      body: raw ?? (body === undefined ? undefined : JSON.stringify(body)),
      ...(keepalive && { keepalive }),
    })
  } catch {
    heard()
    throw new Refusal(0, 'offline', '')
  }
  heard(r)
  if (r.status === 204) return undefined as T
  const json = (await r.json().catch(() => ({}))) as { error?: { code: string; message: string; url?: string } }
  if (!r.ok) throw new Refusal(r.status, json.error?.code ?? 'internal', json.error?.message ?? '', json.error?.url)
  return json as T
}

const pause = (ms: number) => new Promise((done) => setTimeout(done, ms))

/**
 * Asks for something the AI makes, which on a slow model takes longer than browsers and proxies wait. The server answers
 * 202 while it works, and the same request again waits for the same work, also after the phone slept or the network went.
 */
async function patient<T>(method: string, path: string, body?: unknown): Promise<T> {
  for (let started = false, lost = 0; ;) {
    try {
      const r = await call<T & { waiting?: boolean }>(method, path, body, undefined, { Prefer: 'respond-async' })
      if (!r?.waiting) return r
      started = true
      lost = 0
    } catch (err) {
      const gone = err instanceof Refusal && (err.status === 0 || err.status === 502 || err.status === 504)
      if (!gone || err.code === 'ai_slow' || err.code === 'ai_failed' || !started || ++lost > 10) throw err
      await pause(3000)
    }
  }
}

const id = (x: number | string) => encodeURIComponent(x)
const people = (x: number) => `/api/v1/people/${x}`

/** Numbers in order as 0-4,8: the address of a request has room for everyone. */
export const ranges = (list: number[]) =>
  list
    .reduce<[number, number][]>((all, n) => {
      const last = all.at(-1)
      if (last && last[1] === n - 1) last[1] = n
      else all.push([n, n])
      return all
    }, [])
    .map(([a, b]) => (a === b ? `${a}` : `${a}-${b}`))
    .join(',')

/** Where a photo is; its address changes with the photo. */
export const photoOf = (hash: string) => `/api/v1/photos/${hash}`

export const api = {
  // Getting in
  status: () => call<Status>('GET', '/api/v1/status'),
  setup: (code: string, name: string, email: string, password: string) =>
    call<{ me: Me }>('POST', '/api/v1/setup', { code, name, email, password }),
  signIn: (email: string, password: string) => call<{ me: Me }>('POST', '/api/v1/signin', { email, password }),
  signOut: () => call<void>('POST', '/api/v1/signout'),
  connectSSO: (password: string) => call<{ url: string }>('POST', '/api/v1/oidc/connect', { password }),
  disconnectSSO: (password: string) => call<{ me: Me }>('POST', '/api/v1/oidc/disconnect', { password }),
  demo: () => call<{ me: Me }>('POST', '/api/v1/demo'),
  password: (old: string, next: string) => call<void>('POST', '/api/v1/password', { old, new: next }),
  rename: (name: string) => call<{ me: Me }>('PATCH', '/api/v1/me', { name }),
  changeEmail: (email: string, password: string) => call<{ me: Me }>('PUT', '/api/v1/me/email', { email, password }),
  setFace: (face: Drawn) => call<{ me: Me }>('PUT', '/api/v1/me/face', face),
  setPicture: (jpeg: Blob) => call<{ me: Me }>('PUT', '/api/v1/me/picture', undefined, jpeg),

  // How it looks
  appearance: () => call<Appearance>('GET', '/api/v1/appearance'),
  setAppearance: (change: AppearanceChange) => call<Appearance>('PATCH', '/api/v1/appearance', change),
  addTheme: (theme: ThemeDocument, use: boolean) =>
    call<Appearance & { id: string }>('POST', '/api/v1/appearance/themes', { theme, use }),
  removeTheme: (theme: string) => call<Appearance>('DELETE', `/api/v1/appearance/themes/${id(theme)}`),

  // People
  people: (q = '') => call<{ people: Person[] }>('GET', `/api/v1/people${q && `?q=${encodeURIComponent(q)}`}`),
  person: async (x: number): Promise<PersonView> => {
    const v = await call<PersonView>('GET', people(x))
    return { ...v, person: { ...v.person, ways: v.person.ways.map(wayHere) } }
  },
  addPerson: (e: PersonEdit) => call<Changed & { id: number; alike: Person[] }>('POST', '/api/v1/people', there(e)),
  editPerson: (x: number, e: PersonEdit) => call<Changed>('PATCH', people(x), there(e)),
  removePerson: (x: number) => call<Changed>('DELETE', people(x)),
  /** Also from the history: it cannot be undone. */
  erasePerson: (x: number) => call<void>('DELETE', `${people(x)}/forever`),
  loose: (limit: number) => call<{ people: Loose[]; all: number }>('GET', `/api/v1/people/loose?limit=${limit}`),
  strangers: () => call<{ strangers: Stranger[] }>('GET', '/api/v1/strangers'),
  passStranger: (email: string) => call<void>('POST', '/api/v1/strangers/pass', { email }),
  many: (m: Many) => call<Changed>('POST', '/api/v1/people/many', m),
  setPhoto: (x: number, photo: Blob) => call<Changed>('PUT', `${people(x)}/photo`, undefined, photo),
  removePhoto: (x: number) => call<Changed>('DELETE', `${people(x)}/photo`),
  merge: (x: number, from: number) => call<Changed>('POST', `${people(x)}/merge`, { from }),
  /** Out of today: for some days, until a day, or never again. */
  rest: (x: number, r: { days: number } | { until: Day } | { never: true }) =>
    call<Changed>('POST', `${people(x)}/rest`, r),
  addTie: (x: number, person: number, kind: string) => call<Changed>('POST', `${people(x)}/ties`, { person, kind }),
  ties: () => call<{ ties: Knot[] }>('GET', '/api/v1/ties'),
  removeTie: (x: number) => call<Changed>('DELETE', `/api/v1/ties/${x}`),
  addDate: (x: number, d: DateEdit) => call<Changed>('POST', `${people(x)}/dates`, d),
  editDate: (x: number, d: DateEdit) => call<Changed>('PATCH', `/api/v1/dates/${x}`, d),
  removeDate: (x: number) => call<Changed>('DELETE', `/api/v1/dates/${x}`),
  reading: (x: number) => call<{ articles: Article[]; problem?: string }>('GET', `${people(x)}/reading`),

  // What happens and what to keep in mind
  moments: (p: MomentsAsked) => {
    const q = new URLSearchParams(Object.entries(p).map(([k, v]) => [k, String(v)]))
    return call<{ moments: Moment[]; next?: string; first?: Day }>('GET', `/api/v1/moments?${q}`)
  },
  addMoment: (m: MomentEdit) => call<Changed>('POST', '/api/v1/moments', m),
  editMoment: (x: number, m: MomentEdit) => call<Changed>('PATCH', `/api/v1/moments/${x}`, m),
  removeMoment: (x: number) => call<Changed>('DELETE', `/api/v1/moments/${x}`),
  addMomentPhoto: (x: number, photo: Blob) => call<Changed>('POST', `/api/v1/moments/${x}/photos`, undefined, photo),
  removeMomentPhoto: (x: number) => call<Changed>('DELETE', `/api/v1/moments/photos/${x}`),
  notes: (p: { kind?: NoteKind; done?: boolean }) => {
    const q = new URLSearchParams(Object.entries(p).map(([k, v]) => [k, String(v)]))
    return call<{ notes: Note[] }>('GET', `/api/v1/notes?${q}`)
  },
  addNote: (x: number, n: NoteEdit) => call<Changed>('POST', `${people(x)}/notes`, n),
  editNote: (x: number, n: NoteEdit) => call<Changed>('PATCH', `/api/v1/notes/${x}`, n),
  removeNote: (x: number) => call<Changed>('DELETE', `/api/v1/notes/${x}`),
  /** What is open with everyone, or with one. */
  matters: (person?: number) =>
    call<{ people: Matters[] }>('GET', `/api/v1/matters${person ? `?person=${person}` : ''}`),
  tasks: (q = '') => call<{ tasks: OpenTask[] }>('GET', `/api/v1/tasks?q=${encodeURIComponent(q)}`),
  /** Done, or open again, where it is: in OpenTodo. */
  tickTask: (x: string, done: boolean) => call<{ task: OpenTask }>('POST', `/api/v1/tasks/${id(x)}/done`, { done }),
  /** That a task is about someone, or is not though it names them. */
  linkTask: (x: number, task: string, about: boolean) => call<Changed>('POST', `${people(x)}/tasks`, { task, about }),
  /** The day is the one it was written, when that is not today. */
  capture: (text: string, about: number[], lang: string, ai = false, day?: string) =>
    patient<{ items: Captured[] }>('POST', '/api/v1/capture', { text, with: about, lang, ai, ...(day && { day }) }),
  /** Sent twice with the same name, it is kept once. */
  saveCapture: (items: Captured[], once: string) =>
    call<{ changes: number[]; people: number[] }>('POST', '/api/v1/capture/save', { items, once }),

  // The day
  today: () => call<Today>('GET', '/api/v1/today'),
  oneMore: () => call<Today>('POST', '/api/v1/today/more'),
  coming: (within: number) => call<{ dates: Coming[] }>('GET', `/api/v1/dates?within=${within}`),
  keepAppointment: (x: number, text: string) => call<Changed>('POST', `/api/v1/appointments/${x}/keep`, { text }),
  dropAppointment: (x: number) => call<void>('DELETE', `/api/v1/appointments/${x}`),

  // How they are ordered
  circles: () => call<{ circles: Circle[] }>('GET', '/api/v1/circles'),
  addCircle: (c: CircleEdit) => call<Changed>('POST', '/api/v1/circles', c),
  editCircle: (x: number, c: CircleEdit) => call<Changed>('PATCH', `/api/v1/circles/${x}`, c),
  removeCircle: (x: number) => call<Changed>('DELETE', `/api/v1/circles/${x}`),
  fields: () => call<{ fields: Field[] }>('GET', '/api/v1/fields'),
  addField: (f: FieldEdit) => call<Changed>('POST', '/api/v1/fields', f),
  editField: (x: number, f: FieldEdit) => call<Changed>('PATCH', `/api/v1/fields/${x}`, f),
  removeField: (x: number) => call<Changed>('DELETE', `/api/v1/fields/${x}`),
  choices: () => call<Choices>('GET', '/api/v1/choices'),
  choose: (c: ChoicesEdit) => call<Choices>('PATCH', '/api/v1/choices', c),

  // Finding and tidying
  search: (q: string) => call<Found>('GET', `/api/v1/search?q=${encodeURIComponent(q)}`),
  tidy: () => call<{ pairs: Pair[] }>('GET', '/api/v1/tidy'),
  apart: (a: number, b: number) => call<void>('POST', '/api/v1/tidy/apart', { a, b }),
  history: (person?: number) =>
    call<{ history: HistoryLine[] }>('GET', `/api/v1/history${person ? `?person=${person}` : ''}`),
  undo: (change: number) => call<Changed>('POST', `/api/v1/history/${change}/undo`),

  // The person's AI
  ask: (question: string, lang: string) =>
    patient<{ answer: string; sources: { n: number; person: Who }[] }>('POST', '/api/v1/ask', { question, lang }),
  brief: (x: number, lang: string) => patient<{ brief: string }>('POST', `${people(x)}/brief`, { lang }),
  draft: (x: number, about: string, lang: string) =>
    patient<{ draft: string }>('POST', `${people(x)}/draft`, { about, lang }),
  ai: () => call<AIConfig>('GET', '/api/v1/ai'),
  setAI: (c: AIInput) => call<AIConfig>('PUT', '/api/v1/ai', c),
  /** Tries the configuration on screen without saving it; a key or a wait (minutes) left out is the saved one. */
  tryAI: (c: AIInput, wait?: number) => patient<Tried>('POST', '/api/v1/ai/try', { ...c, wait }),
  deleteAI: () => call<void>('DELETE', '/api/v1/ai'),
  aiUsed: () => call<{ used: Used[] }>('GET', '/api/v1/ai/used'),
  /** How many minutes the server waits for the AI, and the choices. */
  aiWait: () => call<AIWait>('GET', '/api/v1/ai/wait'),
  setAIWait: (minutes: number) => call<AIWait>('PUT', '/api/v1/ai/wait', { minutes }),

  // What is connected
  otd: () => call<OTDView>('GET', '/api/v1/opentodo'),
  otdTry: (url: string, token?: string) => call<OTDTried>('POST', '/api/v1/opentodo/try', { url, token }),
  otdLink: (url: string, token: string, choices: OTDChoices) =>
    call<OTDView>('PUT', '/api/v1/opentodo', { url, token, choices }),
  otdUnlink: () => call<void>('DELETE', '/api/v1/opentodo'),
  otdProjects: () => call<OTDTried>('GET', '/api/v1/opentodo/projects'),
  otdChoose: (choices: OTDChoices) => call<OTDChoices>('PUT', '/api/v1/opentodo/choices', choices),
  otdSync: () => call<OTDDone>('POST', '/api/v1/opentodo/sync'),
  readLink: () => call<ReadLink>('GET', '/api/v1/read'),
  linkRead: (url: string, token: string) => call<ReadLink>('PUT', '/api/v1/read', { url, token }),
  unlinkRead: () => call<void>('DELETE', '/api/v1/read'),
  calendars: () => call<{ calendars: Calendar[] }>('GET', '/api/v1/calendars'),
  addCalendar: (name: string, url: string) =>
    call<{ calendars: Calendar[] }>('POST', '/api/v1/calendars', { name, url }),
  findCalendars: (url: string, login: string, password: string) =>
    call<{ calendars: Place[] }>('POST', '/api/v1/calendars/find', { url, login, password }),
  addAccount: (login: string, password: string, calendars: Place[]) =>
    call<{ calendars: Calendar[] }>('POST', '/api/v1/calendars', { login, password, calendars }),
  plan: (plan: Plan) => call<{ uid: string; file: string; saved: boolean }>('POST', '/api/v1/plans', plan),
  unplan: (uid: string, calendar: string) =>
    call<void>('DELETE', `/api/v1/plans/${id(uid)}?calendar=${encodeURIComponent(calendar)}`),
  removeCalendar: (x: string) => call<void>('DELETE', `/api/v1/calendars/${id(x)}`),
  books: () => call<{ books: Book[] }>('GET', '/api/v1/books'),
  addBook: (url: string, login: string, password: string, choose: boolean) =>
    call<{ books: Book[] }>('POST', '/api/v1/books', { url, login, password, choose }),
  cards: (x: string) => call<{ cards: Card[]; choose: boolean }>('GET', `/api/v1/books/${id(x)}/cards`),
  chooseCards: (x: string, all: boolean, cards: string[]) =>
    call<{ books: Book[] }>('PUT', `/api/v1/books/${id(x)}/cards`, { all, cards }),
  removeBook: (x: string) => call<void>('DELETE', `/api/v1/books/${id(x)}`),
  readLinks: () => call<void>('POST', '/api/v1/links/read'),
  feed: () => call<{ url: string }>('GET', '/api/v1/feed'),
  makeFeed: () => call<{ url: string }>('POST', '/api/v1/feed'),
  removeFeed: () => call<void>('DELETE', '/api/v1/feed'),
  hooks: () => call<{ hooks: Hook[] }>('GET', '/api/v1/hooks'),
  addHook: (url: string) => call<{ id: string; key: string }>('POST', '/api/v1/hooks', { url }),
  removeHook: (x: string) => call<void>('DELETE', `/api/v1/hooks/${id(x)}`),
  testHook: (x: string) => call<{ ok: boolean; problem?: string }>('POST', `/api/v1/hooks/${id(x)}/test`),
  tokens: () => call<{ tokens: Token[] }>('GET', '/api/v1/tokens'),
  addToken: (name: string, more: { app?: boolean; readOnly?: boolean } = {}) =>
    call<{ token: Token; secret: string }>('POST', '/api/v1/tokens', { name, ...more }),
  deleteToken: (x: string) => call<void>('DELETE', `/api/v1/tokens/${id(x)}`),
  push: () => call<{ key: string; devices: Device[] }>('GET', '/api/v1/push'),
  allowDevice: (d: { endpoint: string; p256dh: string; auth: string }) =>
    call<{ device: Device }>('PUT', '/api/v1/push/device', d),
  removeDevice: (x: string) => call<void>('DELETE', `/api/v1/push/devices/${id(x)}`),
  testDevice: () => call<void>('POST', '/api/v1/push/test'),

  // In and out
  /** With preview, only what the file holds. Columns say what each one of a table is; only, whom to take. */
  import: (file: Blob, preview: boolean, columns?: string[], only?: number[]) => {
    const q = new URLSearchParams({ preview: String(preview) })
    if (columns) q.set('columns', columns.join(','))
    if (only) q.set('only', ranges(only))
    return call<Import>('POST', `/api/v1/import?${q}`, undefined, file)
  },
  backups: () => call<{ backups: Backup[]; keep: number; folder: string }>('GET', '/api/v1/backups'),
  makeBackup: () => call<{ backup: Backup }>('POST', '/api/v1/backups'),
}
