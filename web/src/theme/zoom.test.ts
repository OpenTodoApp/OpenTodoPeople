import { afterEach, expect, it, vi } from 'vitest'

const viewport = () => document.querySelector('meta[name="viewport"]')!.getAttribute('content')
const stopped = () => document.documentElement.hasAttribute('data-no-zoom')

async function start() {
  vi.resetModules()
  document.head.innerHTML = '<meta name="viewport" content="width=device-width">'
  return import('./zoom')
}

afterEach(() => {
  localStorage.clear()
  vi.unstubAllGlobals()
})

it('zooms in a browser, as any page', async () => {
  await start()
  expect(stopped()).toBe(false)
  expect(viewport()).not.toContain('user-scalable')
})

it('does not zoom from the home screen', async () => {
  vi.stubGlobal('matchMedia', (q: string) => ({ matches: q.includes('standalone') }))
  await start()
  expect(stopped()).toBe(true)
  expect(viewport()).toContain('user-scalable=no')
})

it("keeps the person's choice over the usual", async () => {
  vi.stubGlobal('matchMedia', (q: string) => ({ matches: q.includes('standalone') }))
  const { setZoom } = await start()
  setZoom(true)
  expect(stopped()).toBe(false)
  expect(viewport()).not.toContain('user-scalable')
  await start()
  expect(stopped()).toBe(false)
})
