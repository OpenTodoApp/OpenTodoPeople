import { useEffect, useState } from 'react'
import { api, type Calendar, type Place } from '../api'
import { changed } from '../app/data'
import { AddressField, Button, SegmentedControl, SettingRow, SettingsSection } from '../ui'
import { ChooseDialog } from './ChooseDialog'
import { Linked, LinkForm } from './Linked'
import type { PageProps } from './page'

/** Settings › Calendars: those it reads to know whom the owner meets, and the one it makes, with everybody's dates. */
export function Calendars({ words, demo, onNote, onFail }: PageProps) {
  const [list, setList] = useState<Calendar[] | null>(null)
  const [feed, setFeed] = useState<string | null>(null)
  const [way, setWay] = useState<'account' | 'address'>('account')
  const [found, setFound] = useState<{ login: string; password: string; all: Place[] } | null>(null)
  const t = words.set.calendars
  const added = (r: { calendars: Calendar[] }) => {
    setList(r.calendars)
    changed()
    onNote(t.added)
  }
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
            line={c.login ? `${c.login} · ${t.writes}` : t.reads}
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
          <div>
            <div className="flex flex-col items-start gap-1.5 pt-4">
              <SegmentedControl
                label={t.way}
                value={way}
                options={[
                  { id: 'account', label: t.account },
                  { id: 'address', label: t.secret },
                ]}
                onChange={setWay}
              />
              <p className="text-meta text-muted">{way === 'account' ? t.accountLine : t.secretLine}</p>
            </div>
            {way === 'account' ? (
              <LinkForm
                key="account"
                words={words}
                action={t.find}
                onLink={async ({ url, login, password }) =>
                  setFound({ login, password, all: (await api.findCalendars(url, login, password)).calendars })
                }
                fields={[
                  {
                    name: 'url',
                    label: words.set.address,
                    type: 'url',
                    hint: t.accountHint,
                    placeholder: 'https://cloud.example.com/remote.php/dav',
                    known: [
                      ['iCloud', 'https://caldav.icloud.com'],
                      ['Fastmail', 'https://caldav.fastmail.com'],
                    ],
                  },
                  { name: 'login', label: words.set.app.user },
                  {
                    name: 'password',
                    label: words.set.app.password,
                    type: 'password',
                    hint: words.set.contacts.passwordHint,
                  },
                ]}
              />
            ) : (
              <LinkForm
                key="address"
                words={words}
                action={t.add}
                onLink={async ({ name, url }) => added(await api.addCalendar(name, url))}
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
          </div>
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
      {found && (
        <ChooseDialog
          title={t.which}
          line={t.whichLine}
          all={found.all.map((c) => ({ id: c.url, name: c.name }))}
          chosen={found.all.map((c) => c.url)}
          onKeep={(chosen) =>
            api
              .addAccount(
                found.login,
                found.password,
                found.all.filter((c) => chosen.includes(c.url)),
              )
              .then((r) => {
                setFound(null)
                added(r)
              }, onFail)
          }
          onClose={() => setFound(null)}
        />
      )}
    </>
  )
}
