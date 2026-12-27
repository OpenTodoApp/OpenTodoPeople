import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import * as copy from './copy'
import { heard } from './reach'
import { forgetWritten, sendWritten, writeLater } from './written'

const waits = () => JSON.parse(localStorage.getItem('otpe-written') ?? '[]') as { id: string; unclear?: boolean }[]
const calls: { url: string; body: Record<string, unknown> }[] = []
let down = false

beforeEach(() => {
  calls.length = 0
  down = false
  heard(new Response())
  vi.spyOn(copy, 'copyState').mockReturnValue({ on: true, can: true, working: false, people: 0 })
  vi.stubGlobal('fetch', async (url: string, init: RequestInit) => {
    if (down) throw new TypeError('no network')
    const body = JSON.parse(String(init.body)) as Record<string, unknown>
    calls.push({ url, body })
    const unsure = /Anna/.test(String(body.text)) ? [{ word: 'Anna', ids: [1, 2] }] : []
    return new Response(
      JSON.stringify(
        url.endsWith('/save')
          ? { changes: [1], people: [1] }
          : { items: [{ kind: 'moment', people: unsure.length ? [] : [1], new: [], unsure, text: body.text }] },
      ),
    )
  })
})
afterEach(() => {
  forgetWritten()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('what is written without a network', () => {
  it('is sent with its day and its name, and waits no more', async () => {
    writeLater({ id: 'a', text: 'Saw Marta yesterday', day: '2026-12-20' })
    expect(await sendWritten()).toBe(1)
    expect(calls[0].body).toMatchObject({ text: 'Saw Marta yesterday', day: '2026-12-20' })
    expect(calls[1].body).toMatchObject({ once: 'a' })
    expect(waits()).toEqual([])
  })

  it('stays when the server is gone again', async () => {
    writeLater({ id: 'a', text: 'Saw Marta' })
    down = true
    expect(await sendWritten()).toBe(0)
    expect(waits()).toMatchObject([{ id: 'a' }])
    expect(waits()[0].unclear).toBeUndefined()
  })

  it('is left to the owner when it could be about two people, and does not hold the others', async () => {
    writeLater({ id: 'a', text: 'Saw Anna' })
    writeLater({ id: 'b', text: 'Saw Marta' })
    expect(await sendWritten()).toBe(1)
    expect(waits()).toMatchObject([{ id: 'a', unclear: true }])
  })

  it('is refused where nothing may stay on the device', () => {
    vi.mocked(copy.copyState).mockReturnValue({ on: false, can: true, working: false, people: 0 })
    expect(writeLater({ id: 'a', text: 'Saw Marta' })).toBe(false)
    expect(waits()).toEqual([])
  })
})
