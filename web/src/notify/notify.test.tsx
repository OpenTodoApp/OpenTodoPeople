import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Device } from '../api'
import { answer } from '../app/testServer'
import { App } from '../App'
import { en } from '../i18n/words'
import { hurdle } from './device'

const KEY = 'BAEC' // any bytes: the browser of the test does not look
let devices: Device[]
/** What the browser does when the server sends a test, and what its service answers. */
let delivered: () => void
let refused: number
const calls: { method: string; url: string; body?: unknown }[] = []

function server() {
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    const body = init.body ? JSON.parse(String(init.body)) : undefined
    if (method !== 'GET') calls.push({ method, url, ...(body ? { body } : {}) })
    const json = (v: unknown) => new Response(JSON.stringify(v), { status: 200 })
    if (url === '/api/v1/push') return json({ key: KEY, devices })
    if (url === '/api/v1/push/device') {
      const device: Device = { id: 'd1', name: 'Linux', allowedAt: '2026-12-23T09:00:00Z', here: true }
      devices = [...devices, device]
      return json({ device })
    }
    if (url === '/api/v1/push/test') {
      if (refused-- > 0) return new Response('{"error":{"code":"not_sent","message":"no"}}', { status: 502 })
      delivered()
    }
    if (method === 'DELETE' || method === 'PATCH' || url === '/api/v1/push/test')
      return new Response(null, { status: 204 })
    return answer(url, method) ?? json({})
  })
}

/** A browser with Web Push, where the person answers what the test says. */
function browser(answer: NotificationPermission) {
  let sub: object | null = null
  const unsubscribe = vi.fn(async () => {
    sub = null
    return true
  })
  const listening = new Set<(e: { data: unknown }) => void>()
  delivered = () => listening.forEach((on) => on({ data: 'tried' }))
  const registration = {
    update: async () => {},
    pushManager: {
      getSubscription: async () => sub,
      subscribe: async () =>
        (sub = {
          endpoint: 'https://push.test/1',
          options: {},
          toJSON: () => ({ keys: { p256dh: 'p', auth: 'a' } }),
          unsubscribe,
        }),
    },
  }
  const ask = vi.fn(async () => answer)
  vi.stubGlobal('PushManager', class {})
  vi.stubGlobal('Notification', { requestPermission: ask, permission: 'default' })
  Object.defineProperty(navigator, 'serviceWorker', {
    configurable: true,
    value: {
      ready: Promise.resolve(registration),
      getRegistration: async () => registration,
      addEventListener: (_: string, on: (e: { data: unknown }) => void) => listening.add(on),
      removeEventListener: (_: string, on: (e: { data: unknown }) => void) => listening.delete(on),
    },
  })
  return { ask, unsubscribe }
}

beforeEach(() => {
  devices = [{ id: 'd2', name: 'iPhone', allowedAt: '2026-12-20T09:00:00Z', problem: '429' }]
  calls.length = 0
  refused = 0
  server()
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  Reflect.deleteProperty(navigator, 'serviceWorker')
  localStorage.clear()
  history.replaceState(null, '', '/')
})

function settings() {
  history.replaceState(null, '', '/settings/notifications')
  render(
    <App
      words={en}
      load={async () => ({ version: '1', demo: false, setup: false, me: { email: 'a@b.c', name: 'Ada' } })}
    />,
  )
}

describe('the settings', () => {
  it('allows this device, tries it and turns it off', async () => {
    const { ask, unsubscribe } = browser('granted')
    settings()
    const here = await screen.findByRole('switch', { name: new RegExp(en.notifyHere) })
    await waitFor(() => expect(here).toHaveProperty('disabled', false))
    expect(here.getAttribute('aria-checked')).toBe('false')
    expect(screen.getByText(en.notifyCarried)).toBeTruthy()

    fireEvent.click(here)
    await waitFor(() => expect(here.getAttribute('aria-checked')).toBe('true'))
    expect(ask).toHaveBeenCalledOnce()
    expect(calls).toEqual([
      {
        method: 'PUT',
        url: '/api/v1/push/device',
        body: { endpoint: 'https://push.test/1', p256dh: 'p', auth: 'a' },
      },
    ])

    fireEvent.click(screen.getByRole('button', { name: en.notifySend }))
    expect(await screen.findByText(en.notifyTried.arrived)).toBeTruthy()

    fireEvent.click(here)
    await waitFor(() => expect(here.getAttribute('aria-checked')).toBe('false'))
    expect(calls.at(-1)).toEqual({ method: 'DELETE', url: '/api/v1/push/devices/d1' })
    expect(unsubscribe).toHaveBeenCalled()
  })

  const press = async () => {
    settings()
    const here = await screen.findByRole('switch', { name: new RegExp(en.notifyHere) })
    await waitFor(() => expect(here).toHaveProperty('disabled', false))
    fireEvent.click(here)
    fireEvent.click(await screen.findByRole('button', { name: en.notifySend }))
  }
  const sent = () => calls.map((c) => c.url)

  it('gives the browser a new address when a test does not arrive, and says so if that one is lost too', async () => {
    const { unsubscribe } = browser('granted')
    delivered = () => {}
    vi.useFakeTimers({ shouldAdvanceTime: true })
    try {
      await press()
      expect(await screen.findByText(en.notifyTried.sending)).toBeTruthy()
      for (let i = 0; i < 2; i++) await act(() => vi.advanceTimersByTimeAsync(10_500))
      expect(await screen.findByText(en.notifyTried.lost)).toBeTruthy()
    } finally {
      vi.useRealTimers()
    }
    expect(unsubscribe).toHaveBeenCalledOnce()
    const once = ['/api/v1/push/device', '/api/v1/push/test']
    expect(sent()).toEqual([...once, ...once])
  })

  it('tries a refused address once more with a new one', async () => {
    browser('granted')
    refused = 1
    await press()
    expect(await screen.findByText(en.notifyTried.arrived)).toBeTruthy()
  })

  it('never says a refused test was sent', async () => {
    browser('granted')
    refused = 2
    await press()
    expect((await screen.findByRole('alert')).textContent).toBe(en.notifyTried.refused)
  })

  it('says it when the person or the browser says no', async () => {
    browser('denied')
    settings()
    const here = await screen.findByRole('switch', { name: new RegExp(en.notifyHere) })
    await waitFor(() => expect(here).toHaveProperty('disabled', false))
    fireEvent.click(here)
    expect((await screen.findByRole('alert', { hidden: true })).textContent).toBe(en.notifyBlocked)
    expect(here.getAttribute('aria-checked')).toBe('false')
    expect(calls).toEqual([])
  })

  it('says the day at the time the person chose, or not at all', async () => {
    browser('granted')
    settings()
    const digest = await screen.findByRole('switch', { name: new RegExp(en.set.digest.on) })
    const at = screen.getByLabelText(en.set.digest.at)
    fireEvent.change(at, { target: { value: '07:15' } })
    fireEvent.blur(at)
    fireEvent.click(digest)
    await waitFor(() => expect(calls.map((c) => c.body)).toEqual([{ digest: '07:15' }, { digest: '' }]))
  })

  it('removes another device, and says when the last one did not arrive', async () => {
    browser('granted')
    settings()
    expect(await screen.findByText(new RegExp(en.notifyProblem))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.remove }))
    await waitFor(() => expect(screen.queryByText('iPhone')).toBeNull())
  })

  it('says why a browser cannot', async () => {
    settings()
    const here = await screen.findByRole('switch', { name: new RegExp(en.notifyHere) })
    expect(here).toHaveProperty('disabled', true)
    expect(screen.getByText(en.notifyHurdle(hurdle()!))).toBeTruthy()
  })
})
