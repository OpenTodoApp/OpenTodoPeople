import { useEffect, useState } from 'react'
import { api, type Hook } from '../api'
import type { Words } from '../i18n/words'
import { AddressField, Button, SettingsSection } from '../ui'
import { Linked, LinkForm } from './Linked'

/** Addresses told of every change, signed with a key that is shown once. */
export function Hooks({
  words,
  onNote,
  onFail,
}: {
  words: Words
  onNote: (note: string) => void
  onFail: (e: unknown) => void
}) {
  const [hooks, setHooks] = useState<Hook[]>([])
  const [key, setKey] = useState('')
  const t = words.set.hooks
  const load = () => api.hooks().then((r) => setHooks(r.hooks), onFail)
  useEffect(() => {
    void load()
    // Once, when the page opens.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  return (
    <SettingsSection title={t.title} description={t.line}>
      {hooks.map((h) => (
        <Linked
          key={h.id}
          words={words}
          name={h.url}
          checked={h.told}
          problem={h.problem}
          onRemove={() => void api.removeHook(h.id).then(load, onFail)}
        >
          <Button
            size="sm"
            onClick={() =>
              void api.testHook(h.id).then((r) => {
                onNote(r.ok ? t.arrived : (r.problem ?? words.offline))
                void load()
              }, onFail)
            }
          >
            {words.testAI}
          </Button>
        </Linked>
      ))}
      {key && (
        <div className="space-y-2 py-4" data-holds-notice>
          <p className="text-meta text-default">{t.key}</p>
          <AddressField words={words} label={t.keyLabel} url={key} />
        </div>
      )}
      <LinkForm
        words={words}
        action={t.add}
        onLink={async ({ url }) => {
          setKey((await api.addHook(url)).key)
          await load()
        }}
        fields={[{ name: 'url', label: words.set.address, type: 'url', placeholder: 'https://…' }]}
      />
    </SettingsSection>
  )
}
