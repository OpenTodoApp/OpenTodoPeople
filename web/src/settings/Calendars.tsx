import { useEffect, useState } from 'react'
import { api, type Calendar } from '../api'
import { changed } from '../app/data'
import { AddressField, Button, SettingRow, SettingsSection } from '../ui'
import { Linked, LinkForm } from './Linked'
import type { PageProps } from './page'

/** Settings › Calendars: those it reads to know whom the owner meets, and the one it makes, with everybody's dates. */
export function Calendars({ words, demo, onNote, onFail }: PageProps) {
  const [list, setList] = useState<Calendar[] | null>(null)
  const [feed, setFeed] = useState<string | null>(null)
  const t = words.set.calendars
  useEffect(() => {
    api.calendars().then((r) => setList(r.calendars), onFail)
    api.feed().then((r) => setFeed(r.url), onFail)
    // Once, when the page opens.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  return (
    <>
      <SettingsSection title={t.read} description={t.readLine}>
        {list?.map((c) => (
          <Linked
            key={c.id}
            words={words}
            name={c.name}
            checked={c.checked}
            problem={c.problem}
            onRemove={() =>
              void api.removeCalendar(c.id).then(() => {
                setList((l) => (l ?? []).filter((x) => x.id !== c.id))
                changed()
              }, onFail)
            }
          />
        ))}
        {demo ? (
          <p className="py-4 text-meta text-muted">{words.set.notInDemo}</p>
        ) : (
          <LinkForm
            words={words}
            action={t.add}
            onLink={async ({ name, url }) => {
              setList((await api.addCalendar(name, url)).calendars)
              changed()
              onNote(t.added)
            }}
            fields={[
              {
                name: 'url',
                label: words.set.address,
                type: 'url',
                hint: t.addressHint,
                placeholder: 'https://…/basic.ics',
              },
              { name: 'name', label: words.nameLabel, placeholder: t.nameHint },
            ]}
          />
        )}
      </SettingsSection>
      {!demo && (
        <SettingsSection title={t.feed} description={t.feedLine}>
          {feed ? (
            <>
              <div className="py-4">
                <AddressField words={words} label={t.feed} url={feed} />
              </div>
              <SettingRow
                label={t.stop}
                description={t.stopLine}
                control={
                  <Button size="sm" onClick={() => void api.removeFeed().then(() => setFeed(''), onFail)}>
                    {words.turnOff}
                  </Button>
                }
                inline
              />
            </>
          ) : (
            <div className="py-4">
              <Button onClick={() => void api.makeFeed().then((r) => setFeed(r.url), onFail)}>{t.make}</Button>
            </div>
          )}
        </SettingsSection>
      )}
    </>
  )
}
