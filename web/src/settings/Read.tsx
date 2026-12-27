import { useEffect, useState } from 'react'
import { api, type ReadLink } from '../api'
import { SettingsSection } from '../ui'
import { Linked, LinkForm } from './Linked'
import type { PageProps } from './page'

/** Settings › OpenTodo Read: what is kept there that someone may like, on their page. */
export function Read({ words, onNote, onFail }: PageProps) {
  const [link, setLink] = useState<ReadLink | null>(null)
  const t = words.set.read
  useEffect(() => {
    api.readLink().then(setLink, onFail)
    // Once, when the page opens.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  if (!link) return null
  return (
    <SettingsSection title={link.linked ? words.connected : t.connect} description={link.linked ? t.on : t.off}>
      {link.linked ? (
        <Linked
          words={words}
          name={new URL(link.url).host}
          onRemove={() =>
            void api.unlinkRead().then(() => {
              setLink({ linked: false, url: '' })
              onNote(t.unlinked)
            }, onFail)
          }
        />
      ) : (
        <LinkForm
          words={words}
          action={words.connectIt}
          onLink={async ({ url, token }) => {
            setLink(await api.linkRead(url, token))
            onNote(t.linked)
          }}
          fields={[
            { name: 'url', label: words.set.address, type: 'url', placeholder: 'https://read.example.com' },
            { name: 'token', label: words.tokenValue, type: 'password', hint: t.tokenHint },
          ]}
        />
      )}
    </SettingsSection>
  )
}
