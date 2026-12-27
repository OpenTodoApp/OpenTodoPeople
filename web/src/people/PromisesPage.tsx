import { useState } from 'react'
import { api, OPEN } from '../api'
import { useLoad } from '../app/data'
import { Empty, Page, Part } from '../app/Page'
import { go, say } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Icon, SegmentedControl } from '../ui'
import { Avatar } from './Avatar'
import { first, gather, MatterRows } from './Matters'

/** What is open with everyone: by day, what the owner has to do and what they wait for; or each person with all that
 * is open with them. */
export function PromisesPage({ query, onMenu }: { query: URLSearchParams; onMenu: () => void }) {
  const { words, open } = useApp()
  const [all, setAll] = useState(false)
  const { data } = useLoad('matters', () => api.matters())
  const { data: done } = useLoad(all ? 'promises done' : '', () => api.notes({ kind: 'promise', done: true }))
  const by = query.get('by') === 'person' ? 'person' : 'day'
  const people = data?.people ?? []
  return (
    <Page
      title={words.nav.promises}
      help="promises"
      onMenu={onMenu}
      actions={
        <>
          <SegmentedControl
            label={words.matters.by}
            value={by}
            options={[
              { id: 'day', label: words.matters.byDay },
              { id: 'person', label: words.matters.byPerson },
            ]}
            onChange={(v) => say(v === 'person' ? '/promises?by=person' : '/promises')}
          />
          <Button variant="primary" onClick={() => open({ kind: 'capture', text: words.promise.begin })}>
            <Icon name="plus" size="xs" /> {words.promise.add}
          </Button>
        </>
      }
    >
      {data && !people.length && (
        <Empty icon={<Icon name="handshake" size="md" />} title={words.promise.none} line={words.promise.noneLine} />
      )}
      {by === 'day'
        ? (['mine', 'waiting'] as const).map((kind) => {
            const list = gather(people, kind)
            return (
              list.length > 0 && (
                <Part key={kind} title={words.matters.all[kind]} count={list.length}>
                  <MatterRows list={list} />
                </Part>
              )
            )
          })
        : people.map((p) => (
            <section key={p.person.id} aria-label={p.person.name} className="mt-8 first:mt-0">
              <div className="mb-2 flex min-h-8 items-center gap-2.5 px-1">
                <Avatar of={p.person} size="sm" />
                <h2 className="min-w-0 flex-1 truncate text-body font-semibold text-strong">
                  <button
                    type="button"
                    className="max-w-full cursor-pointer truncate hover:underline"
                    onClick={() => go(`/people/${p.person.id}`)}
                  >
                    {p.person.name}
                  </button>
                </h2>
                <Button variant="ghost" size="sm" onClick={() => go(`/people/${p.person.id}/talk`)}>
                  <Icon name="messages-square" size="xs" /> {words.matters.talk}
                </Button>
              </div>
              <div className="divide-y divide-soft overflow-hidden rounded-card border border-soft bg-surface max-lg:rounded-phone-card max-lg:border-0">
                {OPEN.map(
                  (kind) =>
                    p[kind].length > 0 && (
                      <div key={kind} className="pt-2">
                        <h3 className="px-4 text-meta font-medium text-muted">
                          {words.matters.of[kind](first(p.person.name))}
                        </h3>
                        <MatterRows list={p[kind]} of={p.person} />
                      </div>
                    ),
                )}
              </div>
            </section>
          ))}
      {all
        ? !!done?.notes.length && (
            <Part title={words.promise.done} count={done.notes.length}>
              <MatterRows list={done.notes.filter((n) => n.done).map((note) => ({ note }))} />
            </Part>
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
