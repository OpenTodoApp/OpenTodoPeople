import { useState } from 'react'
import { api } from '../api'
import { useLoad } from '../app/data'
import { Empty, Page, Part } from '../app/Page'
import { useApp } from '../app/useApp'
import { Button, Icon } from '../ui'
import { NoteRow } from './NoteRow'

/** What was promised, both ways: with a day first, then the rest. */
export function PromisesPage({ onMenu }: { onMenu: () => void }) {
  const { words, open } = useApp()
  const [all, setAll] = useState(false)
  const { data } = useLoad('promises', () => api.notes({ kind: 'promise' }))
  const { data: done } = useLoad(all ? 'promises done' : '', () => api.notes({ kind: 'promise', done: true }))
  const notes = [...(data?.notes ?? [])].sort((a, b) => (a.day || '9').localeCompare(b.day || '9'))
  const mine = notes.filter((n) => n.who !== 'them')
  const theirs = notes.filter((n) => n.who === 'them')
  const list = (title: string, of: typeof notes) =>
    of.length > 0 && (
      <Part title={title} count={of.length}>
        <ul className="divide-y divide-soft">
          {of.map((n) => (
            <NoteRow key={n.id} note={n} named />
          ))}
        </ul>
      </Part>
    )
  return (
    <Page
      title={words.nav.promises}
      help="promises"
      onMenu={onMenu}
      actions={
        <Button variant="primary" onClick={() => open({ kind: 'capture', text: words.promise.begin })}>
          <Icon name="plus" size="xs" /> {words.promise.add}
        </Button>
      }
    >
      {data && !notes.length && (
        <Empty icon={<Icon name="handshake" size="md" />} title={words.promise.none} line={words.promise.noneLine} />
      )}
      {list(words.promise.mine, mine)}
      {list(words.promise.theirs, theirs)}
      {all
        ? done &&
          list(
            words.promise.done,
            done.notes.filter((n) => n.done),
          )
        : data && (
            <div className="mt-6 text-center">
              <Button variant="link" onClick={() => setAll(true)}>
                {words.promise.showDone}
              </Button>
            </div>
          )}
    </Page>
  )
}
