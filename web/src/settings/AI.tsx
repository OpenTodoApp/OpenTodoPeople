import { useEffect, useId, useMemo, useState } from 'react'
import { api, Refusal, type AIConfig, type AIInput, type AIWait, type Provider, type Tried, type Used } from '../api'
import { Button, Notice, SaveBar, Select, SettingRow, SettingsSection, useDraft } from '../ui'
import { lang } from '../app/day'
import type { PageProps } from './page'
import { Failure, KeyRow, TryRow } from './rows'

const providers: { id: Provider; name: string; model: string }[] = [
  { id: 'anthropic', name: 'Anthropic', model: 'claude-opus-5-6' },
  { id: 'openai', name: 'OpenAI', model: '' },
  { id: 'gemini', name: 'Google Gemini', model: '' },
  { id: 'ollama', name: 'Ollama', model: 'llama3.2' },
  { id: 'compatible', name: 'OpenAI-compatible', model: '' },
]
const off: AIConfig = {
  provider: '',
  baseUrl: '',
  model: '',
  hasKey: false,
  ready: false,
}

/** What the page edits, as OpenTodo's assistant settings: a key left undefined keeps the saved one, '' removes it. */
type Draft = {
  provider: Provider
  model: string
  baseUrl: string
  key?: string
}

function draftOf(c: AIConfig | null): Draft {
  if (!c?.provider || c.provider === 'demo') return { provider: 'anthropic', model: providers[0].model, baseUrl: '' }
  return { provider: c.provider, model: c.model, baseUrl: c.baseUrl }
}

const input = (d: Draft): AIInput => ({ ...d, model: d.model.trim(), baseUrl: d.baseUrl.trim() })

export function AI({ words, demo, onNote, onFail }: PageProps) {
  const [config, setConfig] = useState<AIConfig | null>(null)
  const saved = useMemo(() => draftOf(config), [config])
  const { draft: d, set, dirty, reset } = useDraft<Draft>(saved)
  // How long to wait for the model has a setting of its own: it stays when the AI changes.
  const [wait, setWait] = useState<AIWait | null>(null)
  const savedWait = useMemo(() => ({ minutes: wait?.minutes ?? 0 }), [wait])
  const { draft: t, set: setMinutes, dirty: waitDirty, reset: resetWait } = useDraft(savedWait)
  const [used, setUsed] = useState<Used[]>([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  // The last try, and the values it tried: a result is shown only while the values on screen are the same.
  const [tried, setTried] = useState<{ with: string; chat?: Tried; problem?: string } | null>(null)
  const [trying, setTrying] = useState(false)
  const id = {
    provider: useId(),
    model: useId(),
    url: useId(),
    key: useId(),
    wait: useId(),
  }

  useEffect(() => {
    api.ai().then(setConfig, () => setConfig(off))
    api.aiUsed().then((r) => setUsed(r.used), onFail)
    api.aiWait().then(setWait, onFail)
    // Once, when the page opens: onFail is a new function on every render of the settings.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  if (demo)
    return (
      <SettingsSection title={words.modelSection}>
        <SettingRow label={words.ai} description={words.aiDemo} />
      </SettingsSection>
    )

  const now = config ?? off
  const signed = (values: Draft) => JSON.stringify([input(values), t.minutes])
  const signature = signed(d)
  const result = tried?.with === signature ? tried : null

  async function tryIt(values = d) {
    setTrying(true)
    const sig = signed(values)
    try {
      setTried({ with: sig, chat: await api.tryAI(input(values), t.minutes || undefined) })
    } catch (err) {
      setTried({ with: sig, problem: err instanceof Refusal && err.message ? err.message : words.offline })
    } finally {
      setTrying(false)
    }
  }

  async function save() {
    setBusy(true)
    setError('')
    try {
      if (waitDirty) setWait(await api.setAIWait(t.minutes))
      if (dirty) {
        const c = await api.setAI(input(d))
        setConfig(c)
        // What was saved is tried at once, where it is shown: no need to reload to know it works.
        void tryIt(draftOf(c))
      }
      onNote(words.aiSaved)
    } catch (err) {
      setError(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setBusy(false)
    }
  }

  const needsAddress = d.provider === 'compatible' || d.provider === 'ollama'
  const keySaved = config?.provider === d.provider && config.hasKey
  const unsaved = dirty ? ` ${words.saveToUse}` : ''

  return (
    <div className="space-y-8">
      <SettingsSection title={words.modelSection} description={words.aiBody}>
        {now.ready && (
          <SettingRow
            label={words.aiOn}
            description={words.aiOnLine}
            control={
              <Button
                size="sm"
                onClick={() =>
                  api.deleteAI().then(() => {
                    setConfig(off)
                    setTried(null)
                  }, onFail)
                }
              >
                {words.turnOff}
              </Button>
            }
            inline
          />
        )}
        <SettingRow
          label={words.provider}
          htmlFor={id.provider}
          control={
            <Select
              id={id.provider}
              value={d.provider}
              onChange={(e) => {
                const p = e.target.value as Provider
                const same = p === saved.provider
                set({
                  provider: p,
                  model: same ? saved.model : (providers.find((x) => x.id === p)?.model ?? ''),
                  baseUrl: same ? saved.baseUrl : '',
                  key: undefined,
                })
              }}
            >
              {providers.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </Select>
          }
        />
        <SettingRow
          label={words.model}
          htmlFor={id.model}
          control={
            <input
              id={id.model}
              className="ui-input"
              value={d.model}
              onChange={(e) => set({ model: e.target.value })}
              spellCheck={false}
              maxLength={200}
            />
          }
        />
        {needsAddress && (
          <SettingRow
            label={words.baseUrl}
            description={words.baseUrlHint}
            htmlFor={id.url}
            control={
              <input
                id={id.url}
                className="ui-input"
                value={d.baseUrl}
                onChange={(e) => set({ baseUrl: e.target.value })}
                placeholder={d.provider === 'ollama' ? 'http://localhost:11434/v1' : 'https://…/v1'}
                inputMode="url"
                spellCheck={false}
              />
            }
          />
        )}
        {d.provider !== 'ollama' && (
          <KeyRow words={words} id={id.key} value={d.key} stored={keySaved} onChange={(key) => set({ key })} />
        )}
        {wait && (needsAddress || wait.minutes !== wait.choices[0]) && (
          <SettingRow
            label={words.aiWait}
            htmlFor={id.wait}
            control={
              <Select id={id.wait} value={t.minutes} onChange={(e) => setMinutes({ minutes: Number(e.target.value) })}>
                {wait.choices.map((m) => (
                  <option key={m} value={m}>
                    {words.aiWaits(m)}
                  </option>
                ))}
              </Select>
            }
          />
        )}
        <TryRow
          words={words}
          disabled={!d.model.trim()}
          trying={trying}
          onTry={() => void tryIt()}
          result={
            result?.problem ? (
              <Notice tone="danger">{result.problem}</Notice>
            ) : result?.chat ? (
              <Notice tone={result.chat.ok ? 'success' : 'danger'}>
                {result.chat.ok ? (
                  words.aiWorks(result.chat.model) + unsaved
                ) : (
                  <Failure words={words} t={result.chat} />
                )}
              </Notice>
            ) : null
          }
        />
      </SettingsSection>

      <SettingsSection title={words.set.ai.does}>
        <ul className="list-disc space-y-1.5 py-4 ps-5 text-meta text-muted">
          {words.set.ai.lines.map((l) => (
            <li key={l}>{l}</li>
          ))}
        </ul>
      </SettingsSection>

      {used.length > 0 && (
        <SettingsSection title={words.set.ai.used}>
          {used.map((u) => (
            <SettingRow
              key={u.month + u.model}
              label={u.model}
              description={words.set.ai.usedLine(u.requests, u.in, u.out)}
              control={
                <span className="text-meta text-muted">
                  {new Date(`${u.month}-02`).toLocaleDateString(lang(), { month: 'long', year: 'numeric' })}
                </span>
              }
              inline
            />
          ))}
        </SettingsSection>
      )}

      <SaveBar
        dirty={dirty || waitDirty}
        busy={busy}
        error={error}
        words={{ unsaved: words.unsaved, discard: words.discard, save: words.saveAI }}
        onSave={() => void save()}
        onDiscard={() => {
          reset()
          resetWait()
          setError('')
        }}
      />
    </div>
  )
}
