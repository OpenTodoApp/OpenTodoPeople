import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { pretend } from '../app/testServer'
import { AppContext } from '../app/useApp'
import { en } from '../i18n/words'
import { Data } from './Data'

const t = en.set.data
const asked: string[] = []

beforeEach(() => {
  asked.length = 0
  HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
    this.open = true
  }
  vi.stubGlobal('fetch', async (url: string) => {
    if (!url.includes('/import')) return new Response(JSON.stringify({ backups: [], keep: 7, folder: '' }))
    asked.push(url)
    // The server says with the preview what it would do.
    const done = { added: 3, filled: 0, same: 0, skipped: [], change: url.includes('preview=false') ? 9 : 0 }
    return new Response(JSON.stringify({ kind: 'vcard', people: 3, done, names: ['Una', 'Bo', 'Cy'] }))
  })
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

it('shows what a file holds, lets the owner choose whom, and writes only then', async () => {
  render(
    <AppContext value={pretend(en)}>
      <Data
        words={en}
        me={{ email: 'ada@example.com', name: 'Ada' }}
        demo
        onNote={() => {}}
        onFail={() => {}}
      />
    </AppContext>,
  )
  fireEvent.change(document.querySelector('input[type=file]')!, { target: { files: [new File(['x'], 'a.vcf')] } })
  await screen.findByRole('button', { name: t.take(3) })
  expect(asked).toEqual(['/api/v1/import?preview=true'])
  fireEvent.click(screen.getByRole('button', { name: t.pick }))
  const dialog = within(await screen.findByRole('dialog', { hidden: true }))
  fireEvent.click(dialog.getByRole('checkbox', { name: 'Bo', hidden: true }))
  fireEvent.click(dialog.getByRole('button', { name: en.save, hidden: true }))
  fireEvent.click(await screen.findByRole('button', { name: t.take(2) }))
  await waitFor(() => expect(asked[1]).toBe('/api/v1/import?preview=false&only=0%2C2'))
  expect(await screen.findByText(t.done(3, 0, 0))).toBeTruthy()
})
