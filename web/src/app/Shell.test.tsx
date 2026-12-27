import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { App } from '../App'
import { en } from '../i18n/words'
import { forgetAnswers } from './data'
import { answer, marta, status } from './testServer'

const calls: { method: string; url: string; body?: unknown }[] = []
let refused: string

beforeEach(() => {
  calls.length = 0
  refused = ''
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    const read = answer(url, method)
    if (read) return read
    const body = init.body ? JSON.parse(String(init.body)) : undefined
    calls.push({ method, url, body })
    const json = (v: unknown, status = 200) => new Response(JSON.stringify(v), { status })
    if (refused && url.endsWith(refused)) return json({ error: { code: 'invalid', message: 'Not that day.' } }, 400)
    if (url === '/api/v1/capture')
      return json({
        items: /marta/i.test(body.text)
          ? [{ kind: 'moment', people: [1], unsure: [], new: [], text: body.text, day: '2026-12-27', moment: 'met' }]
          : [{ kind: 'moment', people: [], unsure: [], new: [], text: body.text }],
      })
    if (url === '/api/v1/people/1')
      return json({
        person: { ...marta, ways: [{ kind: 'phone', value: '+39 1' }], fields: {}, dates: [], notes: [], ties: [] },
        moments: [],
        months: {},
        appointments: [],
        tasks: [],
        maybe: [],
      })
    return json({ change: 41 })
  })
})

afterEach(() => {
  cleanup()
  forgetAnswers()
  vi.unstubAllGlobals()
  history.replaceState(null, '', '/')
  localStorage.clear()
})

const open = (at = '/') => {
  history.replaceState(null, '', at)
  render(<App words={en} load={async () => status} />)
}
const written = () => calls.filter((c) => c.method !== 'GET' && c.url !== '/api/v1/capture')

describe('the app', () => {
  it('keeps what was written about someone, says so and undoes it', async () => {
    open()
    const field = await screen.findByRole('textbox', { name: en.capture.title })
    fireEvent.change(field, { target: { value: 'Saw Marta' } })
    fireEvent.keyDown(field, { key: 'Enter' })
    await waitFor(() => expect(written()).toHaveLength(1))
    expect(written()[0]).toMatchObject({ method: 'POST', url: '/api/v1/capture/save' })
    expect((field as HTMLTextAreaElement).value).toBe('')
    fireEvent.click(await screen.findByRole('button', { name: en.undo, hidden: true }))
    await waitFor(() => expect(written()[1]?.url).toBe('/api/v1/history/41/undo'))
  })

  it('keeps nothing until it knows whom it is about', async () => {
    open()
    const field = await screen.findByRole('textbox', { name: en.capture.title })
    fireEvent.change(field, { target: { value: 'A long walk' } })
    fireEvent.keyDown(field, { key: 'Enter' })
    expect((await screen.findByRole('alert')).textContent).toBe(en.capture.who)
    expect((field as HTMLTextAreaElement).value).toBe('A long walk')
    expect(written()).toEqual([])
  })

  it('says what the server refused, in its words', async () => {
    refused = '/capture/save'
    open()
    const field = await screen.findByRole('textbox', { name: en.capture.title })
    fireEvent.change(field, { target: { value: 'Saw Marta' } })
    fireEvent.keyDown(field, { key: 'Enter' })
    // A popover, which the browser of the test does not open.
    expect((await screen.findByRole('alert', { hidden: true })).textContent).toBe('Not that day.')
    expect((field as HTMLTextAreaElement).value).toBe('Saw Marta')
  })

  it('goes to someone from the command bar', async () => {
    open()
    await screen.findByRole('textbox', { name: en.capture.title })
    fireEvent.keyDown(document.body, { key: 'k', ctrlKey: true })
    const bar = await screen.findByRole('combobox')
    fireEvent.change(bar, { target: { value: 'marta' } })
    fireEvent.keyDown(bar, { key: 'Enter' })
    expect(await screen.findByRole('heading', { name: /Marta Ferri/, level: 1 })).toBeTruthy()
    expect(location.pathname).toBe('/people/1')
  })

  it('opens what another app shared as something to write, once', async () => {
    open('/share?title=Jazz%20night&url=https://jazz.example')
    const dialog = await screen.findByRole('dialog')
    const field = within(dialog).getByRole('textbox', { name: en.capture.title }) as HTMLTextAreaElement
    expect(field.value).toBe('Jazz night https://jazz.example')
    expect(location.pathname).toBe('/')
    expect(written()).toEqual([])
  })

  it('counts nobody as late: no page says overdue', async () => {
    for (const at of ['/', '/people', '/orbit', '/promises', '/circles', '/places', '/people/1']) {
      open(at)
      await screen.findAllByText(/Marta|Tom|OpenTodo People/)
      expect(document.body.textContent).not.toMatch(/overdue|streak/i)
      cleanup()
      forgetAnswers()
    }
  })
})
