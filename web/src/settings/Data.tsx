import { useEffect, useRef, useState } from 'react'
import { api, Refusal, type Backup, type Import } from '../api'
import { lang } from '../app/day'
import { CopySection } from '../offline/CopySection'
import { useApp } from '../app/useApp'
import { Button, Icon, Notice, Problem, Select, SettingRow, SettingsSection } from '../ui'
import { ChooseDialog } from './ChooseDialog'
import { go } from '../app/route'
import { fromPhone, phoneHasContacts } from './phoneContacts'
import type { PageProps } from './page'

/** Settings › Your data: bringing people in, taking everything away, and the copies of the server. */
export function Data(props: PageProps) {
  const { words, demo } = props
  const t = words.set.data
  return (
    <>
      <Bring />
      <SettingsSection title={t.out} description={t.outLine}>
        {(['zip', 'json', 'vcf', 'csv'] as const).map((f) => (
          <SettingRow
            key={f}
            label={t.formats[f][0]}
            description={t.formats[f][1]}
            control={
              <a className="ui-btn ui-btn--secondary ui-btn--sm" href={`/api/v1/export?format=${f}`} download>
                <Icon name="download" size="xs" /> {t.download}
              </a>
            }
            inline
          />
        ))}
      </SettingsSection>
      <CopySection words={words} />
      {!demo && <Backups {...props} />}
    </>
  )
}

/** A file is first read, then shown, then taken: nothing is written before the owner says so, and it can be undone. */
function Bring() {
  const { words, act } = useApp()
  const t = words.set.data
  const picker = useRef<HTMLInputElement>(null)
  const [file, setFile] = useState<File>()
  const [seen, setSeen] = useState<Import>()
  const [columns, setColumns] = useState<string[]>([])
  const [problem, setProblem] = useState('')
  const [busy, setBusy] = useState(false)
  const [over, setOver] = useState(false)
  /** Whom to take, by their place in the file; all of them until the owner chooses. */
  const [only, setOnly] = useState<string[]>()
  const [choosing, setChoosing] = useState(false)

  async function look(f?: File) {
    if (!f) return
    setBusy(true)
    setProblem('')
    setSeen(undefined)
    setOnly(undefined)
    try {
      const { done: _, ...i } = await api.import(f, true) // what it would do is no news yet
      setFile(f)
      setSeen(i)
      setColumns(i.table?.columns ?? [])
    } catch (e) {
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    } finally {
      setBusy(false)
    }
  }
  /** Another meaning of a column may give other names, or other people. */
  async function say(next: string[]) {
    setColumns(next)
    setOnly(undefined)
    const i = file && (await api.import(file, true, next).catch(() => undefined))
    if (i) setSeen({ ...i, done: undefined })
  }
  async function take() {
    if (!file) return
    setBusy(true)
    const work = api.import(file, false, seen?.table && columns, only?.map(Number))
    const done = await act(
      work.then((i) => ({ ...i, change: i.done?.change })),
      t.taken,
    )
    if (done) setSeen(done)
    setBusy(false)
  }
  const table = !seen?.done && seen?.table
  const named = columns.some((c) => ['name', 'given', 'family'].includes(c))
  return (
    <SettingsSection title={t.in} description={t.inLine}>
      <div className="space-y-4 py-4">
        <button
          type="button"
          onClick={() => picker.current?.click()}
          onDragOver={(e) => {
            e.preventDefault()
            setOver(true)
          }}
          onDragLeave={() => setOver(false)}
          onDrop={(e) => {
            e.preventDefault()
            setOver(false)
            void look(e.dataTransfer.files[0])
          }}
          className={`flex w-full cursor-pointer flex-col items-center gap-1 rounded-card border border-dashed px-4 py-7 text-center ${over ? 'border-accent bg-accent-soft' : 'border-strong hover:bg-hover'}`}
        >
          <span className="text-accent">
            <Icon name="upload" size="md" />
          </span>
          <span className="text-body font-medium text-strong">{file ? file.name : t.choose}</span>
          <span className="text-meta text-muted">{t.kinds}</span>
        </button>
        <input
          ref={picker}
          type="file"
          hidden
          aria-label={t.choose}
          accept=".vcf,.csv,.tsv,.json,.zip,text/vcard,text/csv,application/json,application/zip"
          onChange={(e) => {
            const f = e.target.files?.[0]
            e.target.value = ''
            void look(f)
          }}
        />
        {phoneHasContacts() && (
          <Button
            onClick={() =>
              void fromPhone().then(
                (f) => f && look(f),
                () => setProblem(t.phoneNot),
              )
            }
          >
            <Icon name="smartphone" size="xs" /> {t.fromPhone}
          </Button>
        )}
        <Problem>{problem}</Problem>
        {table && (
          <div className="space-y-3">
            <p className="text-meta text-muted">{t.columns}</p>
            <ul className="divide-y divide-soft">
              {table.header.map((h, i) => (
                <li key={i} className="flex items-center gap-3 py-2">
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-body text-strong">{h || `#${i + 1}`}</span>
                    <span className="block truncate text-meta text-muted">
                      {table.sample
                        .map((r) => r[i])
                        .filter(Boolean)
                        .slice(0, 2)
                        .join(', ')}
                    </span>
                  </span>
                  <Select
                    aria-label={t.columnIs(h)}
                    className="w-44! shrink-0"
                    value={columns[i] ?? ''}
                    onChange={(e) => void say(columns.map((c, j) => (j === i ? e.target.value : c)))}
                  >
                    <option value="">{t.leave}</option>
                    {seen.targets?.filter(Boolean).map((x) => (
                      <option key={x} value={x}>
                        {t.targets[x] ?? x}
                      </option>
                    ))}
                  </Select>
                </li>
              ))}
            </ul>
          </div>
        )}
        {seen && !seen.done && (
          <div className="flex flex-wrap items-center gap-3">
            <Button
              variant="primary"
              disabled={busy || (!!table && !named) || only?.length === 0}
              onClick={() => void take()}
            >
              {only?.length === 0 ? t.nobody : t.take(only?.length ?? (table ? table.rows : seen.people))}
            </Button>
            {(seen.names?.length ?? 0) > 1 && <Button onClick={() => setChoosing(true)}>{t.pick}</Button>}
            <span className="text-meta text-muted">{table && !named ? t.needName : t.same}</span>
          </div>
        )}
        {choosing && seen?.names && (
          <ChooseDialog
            title={t.pick}
            all={seen.names.map((name, i) => ({ id: String(i), name }))}
            chosen={only ?? seen.names.map((_, i) => String(i))}
            onKeep={async (chosen) => {
              setOnly(chosen.length === seen.names?.length ? undefined : chosen)
              setChoosing(false)
            }}
            onClose={() => setChoosing(false)}
          />
        )}
        {seen?.done && (
          <Notice tone="success">
            {t.done(seen.done.added, seen.done.filled, seen.done.same)}
            {seen.done.skipped?.length > 0 && ` ${t.skipped(seen.done.skipped.length)}`}
            {seen.done.added > 0 && (
              <Button size="sm" className="ms-2" onClick={() => go('/close')}>
                {words.closeness.title}
              </Button>
            )}
          </Notice>
        )}
      </div>
    </SettingsSection>
  )
}

function Backups({ words, onNote, onFail }: PageProps) {
  const t = words.set.data
  const [kept, setKept] = useState<{ backups: Backup[]; keep: number } | null>(null)
  const [busy, setBusy] = useState(false)
  const load = () => api.backups().then(setKept, onFail)
  useEffect(() => {
    void load()
    // Once, when the page opens.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  const size = (n: number) => new Intl.NumberFormat(lang(), { maximumFractionDigits: 1 }).format(n / 1e6)
  return (
    <SettingsSection title={t.backups} description={t.backupsLine(kept?.keep ?? 7)}>
      <SettingRow
        label={t.backupNow}
        control={
          <Button
            size="sm"
            disabled={busy}
            onClick={() => {
              setBusy(true)
              void api
                .makeBackup()
                .then(() => onNote(t.backedUp), onFail)
                .then(load)
                .finally(() => setBusy(false))
            }}
          >
            {t.backupMake}
          </Button>
        }
        inline
      />
      {kept?.backups.map((b) => (
        <SettingRow
          key={b.name}
          label={new Date(b.createdAt).toLocaleString(lang(), { dateStyle: 'medium', timeStyle: 'short' })}
          description={`${size(b.size)} MB`}
          control={
            <a
              className="ui-btn ui-btn--ghost ui-btn--sm"
              href={`/api/v1/backups/${encodeURIComponent(b.name)}`}
              download
            >
              <Icon name="download" size="xs" /> {t.download}
            </a>
          }
          inline
        />
      ))}
    </SettingsSection>
  )
}
