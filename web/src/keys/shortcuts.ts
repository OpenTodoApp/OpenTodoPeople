// Every key of the app, once: what runs it (press.ts), the list that ? opens (KeySheet) and the command bar read this
// table, so they never disagree. What each does is in the words, by its id. As OpenTodo's registry, only as large as
// People needs.

/** Where a key works. */
export type Scope = 'everywhere'
/** Under which title it is shown: the keys that go to a place have a title of their own. */
export type Section = Scope | 'go'

interface Declared {
  id: string
  /** As a person reads them; any of them does it. "g t" is one key after the other. */
  keys: readonly string[]
  section: Section
}

export const shortcuts = [
  // Mod is ⌘ on a Mac and Ctrl elsewhere. The only one that works while the person writes.
  { id: 'commands', keys: ['Mod+K'], section: 'everywhere' },
  { id: 'capture', keys: ['n'], section: 'everywhere' },
  { id: 'addPerson', keys: ['p'], section: 'everywhere' },
  { id: 'search', keys: ['/'], section: 'everywhere' },
  { id: 'help', keys: ['?'], section: 'everywhere' },

  { id: 'goToday', keys: ['g t'], section: 'go' },
  { id: 'goPeople', keys: ['g p'], section: 'go' },
  { id: 'goPromises', keys: ['g m'], section: 'go' },
  { id: 'goDiary', keys: ['g d'], section: 'go' },
  { id: 'goOrbit', keys: ['g o'], section: 'go' },
  { id: 'goCircles', keys: ['g c'], section: 'go' },
  { id: 'goPlaces', keys: ['g l'], section: 'go' },
  { id: 'goSettings', keys: ['g s'], section: 'go' },
] as const satisfies readonly Declared[]

export type Shortcut = (typeof shortcuts)[number]
export type ShortcutId = Shortcut['id']

/** The key held for a command of the app. */
export const MOD: { label: string; held: 'metaKey' | 'ctrlKey' } = /Mac|iPhone|iPad/.test(navigator.platform)
  ? { label: '⌘', held: 'metaKey' }
  : { label: 'Ctrl', held: 'ctrlKey' }

export const SECTIONS: Section[] = ['everywhere', 'go']
