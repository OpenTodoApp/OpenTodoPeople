import { afterEach, describe, expect, it, vi } from 'vitest'
import { keyPresses, type Handlers } from './press'
import { MOD, shortcuts } from './shortcuts'

afterEach(() => document.body.replaceChildren())

/** Presses keys one after the other, `apart` milliseconds from each other, and says what ran. */
function press(keys: (string | KeyboardEventInit)[], on: Element = document.body, apart = 100) {
  const ran: string[] = []
  const handlers: Handlers = Object.fromEntries(shortcuts.map((s) => [s.id, () => void ran.push(s.id)]))
  const listen = keyPresses()
  const taken = keys.map((k, i) => {
    const e = new KeyboardEvent('keydown', {
      bubbles: true,
      cancelable: true,
      ...(typeof k === 'string' ? { key: k } : k),
    })
    Object.defineProperty(e, 'timeStamp', { value: 1000 + i * apart })
    const hear = (x: Event) => listen(x as KeyboardEvent, handlers)
    addEventListener('keydown', hear)
    on.dispatchEvent(e)
    removeEventListener('keydown', hear)
    return e.defaultPrevented
  })
  return { ran, taken }
}

function add(html: string) {
  document.body.innerHTML = html
  return document.body.firstElementChild!
}

describe('the table of keys', () => {
  it('no two shortcuts want the same key', () => {
    const keys = shortcuts.flatMap((s) => [...s.keys] as string[])
    expect(new Set(keys).size).toBe(keys.length)
    // g waits for a letter: alone it can do nothing.
    expect(keys).not.toContain('g')
    expect(new Set(shortcuts.map((s) => s.id)).size).toBe(shortcuts.length)
  })
})

describe('a key', () => {
  it('does what it says', () => {
    expect(press(['n', 'p', '/', '?']).ran).toEqual(['capture', 'addPerson', 'search', 'help'])
  })

  it('keeps its use in the browser when there is nothing to do', () => {
    const e = new KeyboardEvent('keydown', { key: '/', cancelable: true })
    keyPresses()(e, { search: () => false })
    expect(e.defaultPrevented).toBe(false)
  })

  it('goes to a place after g, in a moment', () => {
    expect(press(['g', 't', 'n']).ran).toEqual(['goToday', 'capture'])
    expect(press(['g', 'p']).ran).toEqual(['goPeople'])
    expect(press(['g', 'p'], document.body, 900).ran).toEqual(['addPerson'])
    // A letter that leads nowhere is spent.
    expect(press(['g', 'n', 'n']).ran).toEqual(['capture'])
  })

  it('is not taken from the browser or the system', () => {
    const held = [{ metaKey: true }, { ctrlKey: true }, { altKey: true }].map((m) => ({ key: 'n', ...m }))
    expect(press([...held, { key: '/', metaKey: true }]).ran).toEqual([])
    // ? and / may need Shift.
    expect(
      press([
        { key: '?', shiftKey: true },
        { key: '/', shiftKey: true },
      ]).ran,
    ).toEqual(['help', 'search'])
  })

  it('is a letter in a field, and belongs to an open dialog', () => {
    for (const field of ['<input>', '<textarea></textarea>'])
      expect(press(['n', '?', 'g', 't'], add(field)).ran).toEqual([])
    add('<dialog open></dialog>')
    expect(press(['n', '?']).ran).toEqual([])
  })

  it('opens the command bar also from a field, not over a dialog', () => {
    const k = { key: 'k', [MOD.held]: true }
    expect(press([k], add('<input>'))).toEqual({ ran: ['commands'], taken: [true] })
    expect(
      press([
        { ...k, shiftKey: true },
        { ...k, altKey: true },
      ]).ran,
    ).toEqual([])
    add('<dialog open></dialog>')
    expect(press([k])).toEqual({ ran: [], taken: [false] })
  })

  it('stands back for a control that uses it', () => {
    const own = add('<div></div>')
    own.addEventListener(
      'keydown',
      vi.fn((e: Event) => e.preventDefault()),
    )
    expect(press(['n'], own).ran).toEqual([])
  })
})
