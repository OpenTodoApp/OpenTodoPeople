import { useEffect, useState } from 'react'
import { api, type Book } from '../api'
import { changed } from '../app/data'
import { go } from '../app/route'
import { Button, SettingRow, SettingsSection } from '../ui'
import { Linked, LinkForm } from './Linked'
import type { PageProps } from './page'

/** Settings › Contacts: People as the address book of a phone, and the address books it reads from elsewhere. */
export function Contacts({ words, onNote, onFail }: PageProps) {
  const [books, setBooks] = useState<Book[] | null>(null)
  const [busy, setBusy] = useState(false)
  const t = words.set.contacts
  const load = () => api.books().then((r) => setBooks(r.books), onFail)
  useEffect(() => {
    void load()
    // Once, when the page opens.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  async function readNow() {
    setBusy(true)
    await api.readLinks().catch(onFail)
    await load()
    changed()
    setBusy(false)
  }
  return (
    <>
      <SettingsSection title={t.phone} description={t.phoneLine}>
        <SettingRow
          label={t.phoneHow}
          description={t.phoneHowLine}
          control={
            <Button size="sm" onClick={() => go('/settings/tokens')}>
              {words.set.sections.tokens.label}
            </Button>
          }
          inline
        />
      </SettingsSection>
      <SettingsSection title={t.books} description={t.booksLine}>
        {books?.map((b) => (
          <Linked
            key={b.id}
            words={words}
            name={b.name}
            line={[b.login, new URL(b.url).host].join(' · ')}
            checked={b.checked}
            problem={b.problem}
            onRemove={() =>
              void api.removeBook(b.id).then(() => setBooks((l) => (l ?? []).filter((x) => x.id !== b.id)), onFail)
            }
          />
        ))}
        {!!books?.length && (
          <SettingRow
            label={t.now}
            control={
              <Button size="sm" disabled={busy} onClick={() => void readNow()}>
                {busy ? words.trying : t.nowDo}
              </Button>
            }
            inline
          />
        )}
        <LinkForm
          words={words}
          action={t.add}
          onLink={async ({ url, login, password }) => {
            setBooks((await api.addBook(url, login, password)).books)
            changed()
            onNote(t.added)
          }}
          fields={[
            {
              name: 'url',
              label: words.set.address,
              type: 'url',
              hint: t.addressHint,
              placeholder: 'https://cloud.example.com/remote.php/dav',
            },
            { name: 'login', label: words.set.app.user },
            { name: 'password', label: words.set.app.password, type: 'password', hint: t.passwordHint },
          ]}
        />
      </SettingsSection>
    </>
  )
}
