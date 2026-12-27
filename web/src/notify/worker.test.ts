import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, it, vi } from 'vitest'

// The part of the service worker (public/sw.js) that shows, opens and renews, run on a worker of the test's own.
type Handler = (e: unknown) => void

type Page = { postMessage: (m: unknown) => void; focus: () => Promise<unknown> }

function worker(open: Page[] = []) {
  const on: Record<string, Handler> = {}
  const shown: [string, NotificationOptions][] = []
  const opened: string[] = []
  const subscribed = { toJSON: () => ({ endpoint: 'https://push.test/new', keys: { p256dh: 'p', auth: 'a' } }) }
  const self = {
    addEventListener: (type: string, handler: Handler) => (on[type] = handler),
    registration: {
      showNotification: async (title: string, options: NotificationOptions) => void shown.push([title, options]),
      pushManager: { subscribe: async () => subscribed },
    },
    clients: { matchAll: async () => open, openWindow: async (at: string) => void opened.push(at) },
  }
  const fetched = vi.fn(async () => new Response())
  const code = readFileSync(join(import.meta.dirname, '../../public/sw.js'), 'utf8')
  new Function('self', 'navigator', 'fetch', code)(self, { languages: ['de', 'it-IT', 'en'] }, fetched)
  const say = async (type: string, event: object) => {
    let work: unknown
    on[type]({ ...event, waitUntil: (w: unknown) => (work = w) })
    await work
  }
  return { say, shown, opened, fetched }
}

it('shows the day in place of the one before', async () => {
  const { say, shown } = worker()
  await say('push', { data: { json: () => ({ title: 'Today', body: 'Say hello to Marta' }) } })
  expect(shown).toEqual([
    ['Today', expect.objectContaining({ body: 'Say hello to Marta', tag: 'day', renotify: true })],
  ])
})

it('tells the open pages that a test came', async () => {
  const page = { postMessage: vi.fn(), focus: vi.fn() }
  const { say } = worker([page])
  await say('push', { data: { json: () => ({}) } })
  expect(page.postMessage).toHaveBeenCalledWith('tried')
})

it('shows a test, and what it cannot read, in the person’s language', async () => {
  const { say, shown } = worker()
  await say('push', { data: { json: () => ({}) } })
  await say('push', { data: null })
  for (const [title, options] of shown) {
    expect(title).toBe('OpenTodo People')
    expect(options.body).toBe('Le notifiche arrivano su questo dispositivo.')
  }
  expect(shown).toHaveLength(2)
})

it('opens the day, in the window already open if there is one', async () => {
  const notification = { close: vi.fn() }
  const closed = worker()
  await closed.say('notificationclick', { notification })
  expect(closed.opened).toEqual(['/'])
  expect(notification.close).toHaveBeenCalled()

  const page = { postMessage: vi.fn(), focus: vi.fn(async () => undefined) }
  const open = worker([page])
  await open.say('notificationclick', { notification })
  expect(page.postMessage).toHaveBeenCalledWith({ go: '/' })
  expect(page.focus).toHaveBeenCalled()
  expect(open.opened).toEqual([])
})

it('tells the server when the browser changes where it is notified', async () => {
  const { say, fetched } = worker()
  await say('pushsubscriptionchange', { oldSubscription: { options: {} } })
  expect(fetched).toHaveBeenCalledWith(
    '/api/v1/push/device',
    expect.objectContaining({
      method: 'PUT',
      body: JSON.stringify({ endpoint: 'https://push.test/new', p256dh: 'p', auth: 'a' }),
    }),
  )
})
