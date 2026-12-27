// The service worker of OpenTodo People: the app opens and reads without a network (OpenSpec: shell, "Offline").
// The app's files: the page and the icons from the network first, then the last copy; the hashed assets from the copy,
// as they never change. What the app reads of people: from the network first, and the last answer when there is none,
// marked as a copy for the page to say so (web/src/offline/reach.ts). Writes always go to the network. Signing out, or
// any answer that says the session is over, deletes what was read from the device.
const SHELL = 'otpe-shell-1'
const DATA = 'otpe-data-1'
const OFF = '/offline/off' // in SHELL while the owner keeps nothing here (web/src/offline/copy.ts)
const READS = /^\/api\/v1\/(status|today|people|moments|notes|dates|circles|fields|choices|matters|ties|memories)(\/|$)/

self.addEventListener('install', (e) => {
  e.waitUntil(caches.open(SHELL).then((c) => c.addAll(['/', '/appearance.js', '/manifest.json', '/icon.svg'])))
  self.skipWaiting()
})

self.addEventListener('activate', (e) => {
  e.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((k) => ![SHELL, DATA].includes(k)).map((k) => caches.delete(k))))
      .then(() => self.clients.claim()),
  )
})

self.addEventListener('message', (e) => {
  if (e.data === 'forget') e.waitUntil(caches.delete(DATA))
})

self.addEventListener('fetch', (e) => {
  const req = e.request
  const url = new URL(req.url)
  if (req.method !== 'GET' || url.origin !== self.location.origin) return
  // Asked past every copy: what the server has now (web/src/update/useNewer.ts).
  if (req.cache === 'no-store') return
  // A feed opened in a tab, or a download, is not the app's page.
  if (req.mode === 'navigate' && /^\/(feeds|api|dav)\//.test(url.pathname)) return
  if (req.mode === 'navigate') e.respondWith(networkFirst(req, SHELL, '/'))
  else if (url.pathname.startsWith('/assets/')) e.respondWith(cacheFirst(req, SHELL))
  // A photo's address changes with it.
  else if (url.pathname.startsWith('/api/v1/photos/')) e.respondWith(cacheFirst(req, DATA))
  else if (READS.test(url.pathname)) e.respondWith(networkFirst(req, DATA))
  else if (!url.pathname.startsWith('/api/') && url.pathname !== '/mcp') e.respondWith(networkFirst(req, SHELL))
})

// The notification of a day, or of an appointment, from a server that this browser was allowed by (OpenSpec: notifications). What comes is
// encrypted by that server for this browser. Browsers ask that every message is shown, so this one always is, and today's
// takes the place of yesterday's.
self.addEventListener('push', (e) => {
  let m = {}
  try {
    m = e.data.json()
  } catch {
    // Shown as a test: better than the browser's own "updated in the background".
  }
  e.waitUntil(m.title ? show(m.title, m.body, m.path ?? 'day', m.path) : tried())
})

const show = (title, body, tag, path) =>
  self.registration.showNotification(title, {
    body,
    tag,
    data: path,
    renotify: !!tag,
    icon: '/icon-192.png',
    badge: '/badge-96.png',
  })

// A test is always a new notification, and the settings are told that it came (web/src/notify/device.ts).
async function tried() {
  const italian = (navigator.languages ?? [navigator.language]).find((l) => /^(it|en)/.test(l))?.startsWith('it')
  await show(
    'OpenTodo People',
    italian ? 'Le notifiche arrivano su questo dispositivo.' : 'Notifications arrive on this device.',
  )
  for (const w of await self.clients.matchAll({ type: 'window', includeUncontrolled: true })) w.postMessage('tried')
}

// Touched, it opens the day, or the page it is about: in the window already open, or in a new one.
self.addEventListener('notificationclick', (e) => {
  e.notification.close()
  const path = /^\/people\/\d+\/talk$/.test(e.notification.data) ? e.notification.data : '/'
  e.waitUntil(
    self.clients.matchAll({ type: 'window' }).then((open) => {
      if (!open.length) return self.clients.openWindow(path)
      open[0].postMessage({ go: path })
      return open[0].focus()
    }),
  )
})

// The browser changed where it is notified: the server is told at once, or notifications would stop until the app is
// opened.
self.addEventListener('pushsubscriptionchange', (e) => {
  const again = async () => {
    const sub = e.newSubscription ?? (await self.registration.pushManager.subscribe(e.oldSubscription.options))
    const { endpoint, keys } = sub.toJSON()
    await fetch('/api/v1/push/device', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ endpoint, p256dh: keys.p256dh, auth: keys.auth }),
    })
  }
  e.waitUntil(again())
})

const keeps = async (name) => name !== DATA || !(await (await caches.open(SHELL)).match(OFF))

async function networkFirst(req, name, fallback) {
  try {
    const res = await fetch(req)
    if (res.status === 401) await caches.delete(DATA)
    else if (res.ok && (await keeps(name)))
      await (await caches.open(name)).put(fallback ?? req, res.clone()).catch(() => {}) // no room: read it all the same
    return res
  } catch (err) {
    const copy = await (await caches.open(name)).match(fallback ?? req)
    if (!copy) throw err
    if (name !== DATA) return copy
    const headers = new Headers(copy.headers)
    headers.set('Otpe-Copy', '1')
    return new Response(copy.body, { status: copy.status, headers })
  }
}

async function cacheFirst(req, name) {
  const cache = await caches.open(name)
  const copy = await cache.match(req)
  if (copy) return copy
  const res = await fetch(req)
  if (res.ok && (await keeps(name))) await cache.put(req, res.clone()).catch(() => {})
  return res
}
