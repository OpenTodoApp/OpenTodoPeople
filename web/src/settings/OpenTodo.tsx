import { useEffect, useState } from 'react'
import { api, Refusal, type OTDChoices, type OTDNamed, type OTDView } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon, Logo, Select, SettingRow, SettingsSection, Switch, type IconName } from '../ui'
import { Linked, LinkForm } from './Linked'
import type { PageProps } from './page'

/** Settings › OpenTodo: before the link, what it does in three lines and the address and token, tried before they are
 * kept; after it, what goes to OpenTodo and what comes back, each a switch. */
export function OpenTodo({ words, onNote, onFail }: PageProps) {
  const [view, setView] = useState<OTDView | null>(null)
  const [projects, setProjects] = useState<OTDNamed[]>([])
  const [labels, setLabels] = useState<OTDNamed[]>([])
  const [busy, setBusy] = useState(false)
  const t = words.set.otd
  useEffect(() => {
    api.otd().then(setView, onFail)
    // Once, when the page opens: onFail is a new function on every render of the settings.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  const linked = view?.linked
  useEffect(() => {
    if (linked)
      api.otdProjects().then(
        (r) => {
          setProjects(r.projects ?? [])
          setLabels(r.labels ?? [])
        },
        () => {},
      ) // the one chosen is shown by its name
  }, [linked])
  if (!view) return null

  if (!view.linked)
    return (
      <Connect
        words={words}
        onLink={async ({ url, token }) => {
          const tried = await api.otdTry(url, token)
          if (!tried.ok) {
            const why = t.why[(tried.why ?? '') as keyof typeof t.why]
            throw new Refusal(400, 'opentodo', why ?? tried.problem ?? '')
          }
          setView(await api.otdLink(url, token, view.choices))
          onNote(t.linked)
        }}
      />
    )

  const set = (change: Partial<OTDChoices>) => {
    const was = view
    const choices = { ...view.choices, ...change }
    setView({ ...view, choices })
    api.otdChoose(choices).then(
      () => onNote(words.saved),
      (e) => {
        setView(was)
        onFail(e)
      },
    )
  }
  async function sync() {
    setBusy(true)
    try {
      const d = await api.otdSync()
      setView(await api.otd())
      onNote(d.problem || t.synced(d.sent, d.doneHere + d.doneThere))
    } catch (e) {
      onFail(e)
    } finally {
      setBusy(false)
    }
  }
  return (
    <OpenTodoView
      words={words}
      view={view}
      projects={projects}
      labels={labels}
      busy={busy}
      onChoose={set}
      onSync={() => void sync()}
      onUnlink={() =>
        void api
          .otdUnlink()
          .then(api.otd)
          .then((v) => {
            setView(v)
            onNote(t.unlinked)
          }, onFail)
      }
    />
  )
}

export function OpenTodoView({
  words,
  view,
  projects,
  labels,
  busy,
  onChoose,
  onSync,
  onUnlink,
}: {
  words: Words
  view: OTDView
  projects: OTDNamed[]
  labels: OTDNamed[]
  busy: boolean
  onChoose: (c: Partial<OTDChoices>) => void
  onSync: () => void
  onUnlink: () => void
}) {
  const t = words.set.otd
  const c = view.choices
  const turn = (key: 'promises' | 'hellos' | 'dates' | 'calendar' | 'tasks' | 'beside', icon: IconName) => (
    <SettingRow
      icon={icon}
      label={t.does[key][0]}
      description={t.does[key][1]}
      htmlFor={`otd-${key}`}
      control={
        <Switch
          id={`otd-${key}`}
          checked={c[key]}
          onChange={(on) => onChoose({ [key]: on })}
          label={t.does[key][0]}
          hideLabel
        />
      }
      inline
    />
  )
  const label = (key: 'waitingLabel' | 'talkLabel', name: string, none: string) => (
    <SettingRow
      label={name}
      htmlFor={`otd-${key}`}
      control={
        <Select id={`otd-${key}`} value={c[key]} onChange={(e) => onChoose({ [key]: e.target.value })}>
          <option value="">{none}</option>
          {labels.map((l) => (
            <option key={l.id} value={l.id}>
              {l.name}
            </option>
          ))}
        </Select>
      }
    />
  )
  const known = projects.some((p) => p.id === c.project)
  return (
    <>
      <SettingsSection title={words.connected}>
        <Linked
          words={words}
          name={view.account || t.name}
          line={[view.url && new URL(view.url).host, t.open(view.open)].filter(Boolean).join(' · ')}
          checked={view.checkedAt}
          problem={view.problem}
          onRemove={onUnlink}
        >
          <Button size="sm" disabled={busy} onClick={onSync}>
            <Icon name="refresh-cw" size="xs" className={busy ? 'animate-spin motion-reduce:animate-none' : ''} />
            {t.now}
          </Button>
        </Linked>
      </SettingsSection>
      <SettingsSection title={t.there} description={t.thereLine}>
        {turn('promises', 'handshake')}
        {turn('hellos', 'message-square')}
        {turn('dates', 'cake')}
        {c.dates && (
          <SettingRow
            label={t.ahead}
            htmlFor="otd-ahead"
            control={
              <Select
                id="otd-ahead"
                value={c.datesAhead}
                onChange={(e) => onChoose({ datesAhead: Number(e.target.value) })}
              >
                {[...new Set([0, 1, 3, 7, 14, 21, 30, c.datesAhead])]
                  .sort((a, b) => a - b)
                  .map((n) => (
                    <option key={n} value={n}>
                      {words.dates.daysBefore(n)}
                    </option>
                  ))}
              </Select>
            }
          />
        )}
        <SettingRow
          label={t.project}
          htmlFor="otd-project"
          control={
            <Select
              id="otd-project"
              value={c.project}
              onChange={(e) =>
                onChoose({
                  project: e.target.value,
                  projectName: projects.find((p) => p.id === e.target.value)?.name ?? '',
                })
              }
            >
              <option value="">{t.inbox}</option>
              {c.project && !known && <option value={c.project}>{c.projectName || c.project}</option>}
              {projects.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </Select>
          }
        />
      </SettingsSection>
      <SettingsSection title={t.here} description={t.hereLine}>
        {turn('beside', 'users-round')}
        {c.beside && label('waitingLabel', t.waiting, t.byName)}
        {c.beside && label('talkLabel', t.talk, t.talkByName)}
        {turn('calendar', 'calendar')}
        {turn('tasks', 'check')}
      </SettingsSection>
      <p className="flex items-start gap-2 px-1 text-meta text-muted">
        <Icon name="lock" size="xs" className="mt-0.5" /> {t.private}
      </p>
    </>
  )
}

/** Before the link: what will happen, then the address and the token. */
export function Connect({
  words,
  onLink,
}: {
  words: Words
  onLink: (values: Record<string, string>) => Promise<unknown>
}) {
  const t = words.set.otd
  const icons: IconName[] = ['handshake', 'calendar', 'rotate-ccw']
  return (
    <>
      <ul className="grid gap-3 sm:grid-cols-3">
        {t.steps.map(([title, line], i) => (
          <li
            key={title}
            className="rounded-card border border-soft bg-surface p-4 max-lg:rounded-phone-card max-lg:border-0"
          >
            <span className="flex items-center gap-1.5 text-accent" aria-hidden="true">
              <Logo size={18} />
              <Icon name={icons[i]} />
            </span>
            <p className="mt-2 text-body font-medium text-strong">{title}</p>
            <p className="mt-0.5 text-meta text-muted">{line}</p>
          </li>
        ))}
      </ul>
      <SettingsSection title={t.connect} description={t.connectLine}>
        <LinkForm
          words={words}
          action={words.connectIt}
          onLink={onLink}
          fields={[
            { name: 'url', label: words.set.address, type: 'url', placeholder: 'https://todo.example.com' },
            { name: 'token', label: words.tokenValue, type: 'password', hint: t.tokenHint },
          ]}
        />
      </SettingsSection>
    </>
  )
}
