import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { Note, OpenTask } from '../api'
import { App } from '../App'
import { forgetAnswers } from '../app/data'
import { answer, marta, status, TODAY } from '../app/testServer'
import { en } from '../i18n/words'

const note = (id: number, kind: Note['kind'], text: string, more: Partial<Note> = {}): Note => ({
  id,
  person: 1,
  name: marta.name,
  kind,
  text,
  who: 'me',
  done: null,
  created: TODAY,
  ...more,
})
const who = { id: 1, name: marta.name, hue: marta.hue }
const task = (id: string, kind: OpenTask['kind'], title: string): OpenTask => ({ id, kind, title, with: [who] })
let tasks: OpenTask[]
const calls: { method: string; url: string; body: Record<string, unknown> }[] = []

beforeEach(() => {
  calls.length = 0
  tasks = [task('w', 'waiting', 'The address'), task('d', 'do', 'The photos')]
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    if (method !== 'GET') {
      const body = init.body ? JSON.parse(String(init.body)) : {}
      calls.push({ method, url, body })
      if (url.endsWith('/done')) {
        tasks = body.done ? tasks.filter((t) => !url.includes(`/${t.id}/`)) : tasks
        return new Response(JSON.stringify({ task: {} }))
      }
      return new Response(JSON.stringify({ change: 5 }))
    }
    if (url === '/api/v1/people/1')
      return new Response(
        JSON.stringify({
          person: {
            ...marta,
            ways: [],
            fields: {},
            dates: [],
            ties: [],
            notes: [note(1, 'next', 'The kiln'), note(2, 'promise', 'A mug', { who: 'them' })],
          },
          moments: [],
          months: {},
          appointments: [],
          tasks,
          maybe: [],
        }),
      )
    return answer(url, method) ?? new Response('{}')
  })
})
afterEach(() => {
  cleanup()
  forgetAnswers()
  vi.unstubAllGlobals()
  history.replaceState(null, '', '/')
})

const part = (name: string) => within(screen.getByRole('region', { name }))

it('puts what is open with someone in three parts, notes and tasks together, and keeps what was said', async () => {
  history.replaceState(null, '', '/people/1/talk')
  render(<App words={en} load={async () => status} />)
  await screen.findByText('The kiln')
  expect(part(en.matters.of.talk('Marta')).getAllByRole('checkbox')).toHaveLength(1)
  expect(part(en.matters.of.waiting('Marta')).getAllByRole('checkbox')).toHaveLength(2)
  expect(part(en.matters.of.mine('Marta')).getAllByRole('checkbox')).toHaveLength(1)

  // A task is completed where it is, and stays in sight until the end.
  fireEvent.click(screen.getByRole('checkbox', { name: /The address/ }))
  await waitFor(() =>
    expect(screen.getByRole('checkbox', { name: /The address/ }).getAttribute('aria-checked')).toBe('true'),
  )
  expect(calls[0]).toMatchObject({ url: '/api/v1/tasks/w/done', body: { done: true } })

  fireEvent.change(screen.getByRole('textbox', { name: en.matters.add }), { target: { value: 'The trip' } })
  fireEvent.submit(screen.getByRole('textbox', { name: en.matters.add }).closest('form')!)
  await waitFor(() => expect(calls[1]).toMatchObject({ body: { kind: 'next', text: 'The trip' } }))

  fireEvent.click(screen.getByRole('button', { name: en.matters.end }))
  expect(await screen.findByDisplayValue('The address')).toBeTruthy()

  // Undone, it is open there again.
  fireEvent.click(screen.getByRole('checkbox', { name: /The address/, hidden: true }))
  await waitFor(() => expect(calls.at(-1)).toMatchObject({ url: '/api/v1/tasks/w/done', body: { done: false } }))
})
