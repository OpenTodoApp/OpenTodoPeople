import { useEffect, useState } from 'react'
import { api, type Book, type Card } from '../api'
import { changed } from '../app/data'
import { go } from '../app/route'
import { Button, SegmentedControl, SettingRow, SettingsSection } from '../ui'
import { ChooseDialog } from './ChooseDialog'
import { Linked, LinkForm } from './Linked'
import type { PageProps } from './page'

/** Settings › Contacts: People as the address book of a phone, and the address books it reads from elsewhere. */
export function Contacts({ words, onNote, onFail }: PageProps) {
  const [books, setBooks] = useState<Book[] | null>(null)
  const [busy, setBusy] = useState(false)
  const [who, setWho] = useState<'only' | 'everyone'>('only')
  const [choosing, setChoosing] = useState<{ book: Book; cards: Card[]; all: boolean } | null>(null)
  const t = words.set.contacts
  const load = () => api.books().then((r) => setBooks(r.books), onFail)
  useEffect(() => {
    void load()
    // Once, when the page opens.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  const choose = (book: Book) =>
    api.cards(book.id).then((r) => setChoosing({ book, cards: r.cards, all: !r.choose }), onFail)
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
            line={[b.login, new URL(b.url).host, b.choose ? t.chosen(b.chosen) : t.wholeBook].join(' · ')}
            checked={b.checked}
            problem={b.problem}
            onRemove={() =>
              void api.removeBook(b.id).then(() => setBooks((l) => (l ?? []).filter((x) => x.id !== b.id)), onFail)
            }
          >
            <Button size="sm" onClick={() => void choose(b)}>
              {t.choose}
            </Button>
          </Linked>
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
            const now = (await api.addBook(url, login, password, who === 'only')).books
            const added = now.find((b) => !books?.some((x) => x.id === b.id))
            setBooks(now)
            changed()
            onNote(t.added)
            if (who === 'only' && added) await choose(added)
          }}
          fields={[
            {
              name: 'url',
              label: words.set.address,
              type: 'url',
              hint: t.addressHint,
              placeholder: 'https://cloud.example.com/remote.php/dav',
              known: [
                ['iCloud', 'https://contacts.icloud.com'],
                ['Fastmail', 'https://carddav.fastmail.com'],
              ],
            },
            { name: 'login', label: words.set.app.user },
            { name: 'password', label: words.set.app.password, type: 'password', hint: t.passwordHint },
          ]}
        >
          <div className="flex flex-col items-start gap-1.5">
            <span className="text-meta font-medium">{t.who}</span>
            <SegmentedControl
              label={t.who}
              value={who}
              options={[
                { id: 'only', label: t.only },
                { id: 'everyone', label: t.everyone },
              ]}
              onChange={setWho}
            />
          </div>
        </LinkForm>
      </SettingsSection>
      {choosing && (
        <ChooseDialog
          title={t.chooseTitle}
          line={t.chooseLine}
          all={choosing.cards}
          chosen={choosing.cards.filter((c) => choosing.all || c.chosen).map((c) => c.id)}
          onKeep={(chosen) =>
            api
              .chooseCards(choosing.book.id, chosen.length === choosing.cards.length && choosing.all, chosen)
              .then((r) => {
                setBooks(r.books)
                setChoosing(null)
                changed()
                onNote(t.kept)
              }, onFail)
          }
          onClose={() => setChoosing(null)}
        />
      )}
    </>
  )
}
