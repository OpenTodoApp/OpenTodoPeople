import { useState, type FormEvent, type ReactNode } from 'react'
import { api, type Field as Own, type FieldKind } from '../api'
import { useApp } from '../app/useApp'
import { Button, Dialog, Field, Icon, Select, SettingsSection, Switch } from '../ui'

const KINDS: FieldKind[] = ['text', 'number', 'date', 'yesno', 'choice', 'link']

/** Settings › Someone's page: which parts it has and in which order, the owner's own details, and their own kinds of
 * moment. */
export function PersonPageSettings() {
  const { words, choices, fields, act } = useApp()
  const [open, setOpen] = useState<{ field?: Own } | { kind: string } | null>(null)
  if (!choices) return null
  const t = words.set.page
  const { page, sections, kinds } = choices
  const all = [...page, ...sections.filter((s) => !page.includes(s))]
  const choose = (next: string[]) => void act(api.choose({ page: next }), words.saved)
  const move = (s: string, by: number) => {
    const next = page.filter((x) => x !== s)
    next.splice(page.indexOf(s) + by, 0, s)
    choose(next)
  }
  const kindsNow = kinds.map(({ id, name, silent }) => ({ id, name, silent }))
  const arrows = (label: string, at: number, of: number, onMove: (by: number) => void) => (
    <span className="flex">
      {([-1, 1] as const).map((by) => (
        <Button
          key={by}
          variant="ghost"
          size="sm"
          className="ui-btn--icon"
          disabled={at < 0 || at + by < 0 || at + by >= of}
          aria-label={by < 0 ? t.up(label) : t.down(label)}
          onClick={() => onMove(by)}
        >
          <Icon name={by < 0 ? 'arrow-up' : 'arrow-down'} size="xs" />
        </Button>
      ))}
    </span>
  )
  return (
    <>
      <SettingsSection title={t.parts} description={t.partsLine}>
        {all.map((s) => (
          <Line key={s}>
            <Switch
              checked={page.includes(s)}
              disabled={page.length === 1 && page.includes(s)}
              onChange={(on) => choose(on ? [...page, s] : page.filter((x) => x !== s))}
              label={words.sections[s] ?? s}
              hideLabel
            />
            <span className={`min-w-0 flex-1 text-body ${page.includes(s) ? 'text-strong' : 'text-muted'}`}>
              {words.sections[s] ?? s}
            </span>
            {page.includes(s) && arrows(words.sections[s] ?? s, page.indexOf(s), page.length, (by) => move(s, by))}
          </Line>
        ))}
      </SettingsSection>

      <SettingsSection title={t.fields} description={t.fieldsLine}>
        {fields.map((f, i) => (
          <Line key={f.id}>
            <span className="min-w-0 flex-1">
              <span className="block truncate text-body text-strong">{f.name}</span>
              <span className="block truncate text-meta text-muted">
                {f.kind === 'choice' ? f.options.join(', ') : t.kinds[f.kind]}
              </span>
            </span>
            {arrows(f.name, i, fields.length, (by) => void act(api.editField(f.id, { position: i + by })))}
            <Button
              variant="ghost"
              size="sm"
              className="ui-btn--icon"
              aria-label={t.edit(f.name)}
              onClick={() => setOpen({ field: f })}
            >
              <Icon name="pencil" size="xs" />
            </Button>
          </Line>
        ))}
        <div className="py-3">
          <Button size="sm" onClick={() => setOpen({})}>
            <Icon name="plus" size="xs" /> {t.addField}
          </Button>
        </div>
      </SettingsSection>

      <SettingsSection title={t.moments} description={t.momentsLine}>
        {kinds.map((k) => (
          <Line key={k.id}>
            <span className="min-w-0 flex-1">
              <span className="block truncate text-body text-strong">{k.name}</span>
              {k.silent && <span className="block text-meta text-muted">{t.silent}</span>}
            </span>
            <Button
              variant="ghost"
              size="sm"
              className="ui-btn--icon"
              aria-label={t.edit(k.name)}
              onClick={() => setOpen({ kind: k.id })}
            >
              <Icon name="pencil" size="xs" />
            </Button>
          </Line>
        ))}
        <div className="py-3">
          <Button size="sm" onClick={() => setOpen({ kind: '' })}>
            <Icon name="plus" size="xs" /> {t.addKind}
          </Button>
        </div>
      </SettingsSection>

      {open && 'kind' in open && (
        <KindDialog
          kind={kinds.find((k) => k.id === open.kind)}
          onClose={() => setOpen(null)}
          onSave={(k) =>
            act(
              api.choose({
                kinds: open.kind ? kindsNow.map((x) => (x.id === open.kind ? { ...x, ...k } : x)) : [...kindsNow, k],
              }),
              words.saved,
            )
          }
          onRemove={() => act(api.choose({ kinds: kindsNow.filter((x) => x.id !== open.kind) }), t.removed)}
        />
      )}
      {open && !('kind' in open) && <FieldDialog field={open.field} onClose={() => setOpen(null)} />}
    </>
  )
}

const Line = ({ children }: { children: ReactNode }) => (
  <div className="flex min-h-13 items-center gap-3 py-1.5">{children}</div>
)

function Foot({ onRemove, onClose }: { onRemove?: () => void; onClose: () => void }) {
  const { words } = useApp()
  return (
    <div className="flex items-center gap-2">
      {onRemove && (
        <Button variant="ghost" className="me-auto text-danger!" onClick={onRemove}>
          {words.remove}
        </Button>
      )}
      <span className="flex-1" />
      <Button onClick={onClose}>{words.cancel}</Button>
      <Button variant="primary" type="submit">
        {words.save}
      </Button>
    </div>
  )
}

function KindDialog({
  kind,
  onSave,
  onRemove,
  onClose,
}: {
  kind?: { name: string; silent?: boolean }
  onSave: (k: { name: string; silent: boolean }) => Promise<unknown>
  onRemove: () => Promise<unknown>
  onClose: () => void
}) {
  const { words } = useApp()
  const t = words.set.page
  const [silent, setSilent] = useState(!!kind?.silent)
  const done = (work: Promise<unknown>) => void work.then((d) => d && onClose())
  return (
    <Dialog title={kind ? t.edit(kind.name) : t.addKind} words={words} onClose={onClose}>
      <form
        className="flex flex-col gap-5"
        onSubmit={(e) => {
          e.preventDefault()
          done(onSave({ name: String(new FormData(e.currentTarget).get('name')).trim(), silent }))
        }}
      >
        <Field
          label={words.nameLabel}
          name="name"
          defaultValue={kind?.name}
          placeholder={t.kindHint}
          maxLength={40}
          required
          data-focus
        />
        <Switch checked={silent} onChange={setSilent} label={t.silent} description={t.silentLine} />
        <Foot onRemove={kind && (() => done(onRemove()))} onClose={onClose} />
      </form>
    </Dialog>
  )
}

/** One of the owner's own details: what it is called and what it holds. The kind stays what it was once it has one, as
 * what is written in it would no longer fit. */
function FieldDialog({ field, onClose }: { field?: Own; onClose: () => void }) {
  const { words, act } = useApp()
  const t = words.set.page
  const [kind, setKind] = useState<FieldKind>(field?.kind ?? 'text')
  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    const name = String(f.get('name')).trim()
    const options = String(f.get('options') ?? '')
      .split(/[\n,]/)
      .map((o) => o.trim())
      .filter(Boolean)
    const edit = { name, ...(kind === 'choice' && { options }), ...(!field && { kind }) }
    if (await act(field ? api.editField(field.id, edit) : api.addField(edit), words.saved)) onClose()
  }
  return (
    <Dialog title={field ? t.edit(field.name) : t.addField} words={words} onClose={onClose}>
      <form className="flex flex-col gap-5" onSubmit={(e) => void save(e)}>
        <Field
          label={words.nameLabel}
          name="name"
          defaultValue={field?.name}
          placeholder={t.fieldHint}
          maxLength={60}
          required
          data-focus
        />
        {!field && (
          <div className="flex flex-col gap-1.5">
            <label htmlFor="field-kind" className="text-meta font-medium">
              {words.capture.kind}
            </label>
            <Select id="field-kind" value={kind} onChange={(e) => setKind(e.target.value as FieldKind)}>
              {KINDS.map((k) => (
                <option key={k} value={k}>
                  {t.kinds[k]}
                </option>
              ))}
            </Select>
          </div>
        )}
        {kind === 'choice' && (
          <Field
            label={t.options}
            hint={t.optionsHint}
            name="options"
            defaultValue={field?.options.join(', ')}
            maxLength={1000}
            required
          />
        )}
        <Foot
          onRemove={field && (() => void act(api.removeField(field.id), t.removed).then((d) => d && onClose()))}
          onClose={onClose}
        />
      </form>
    </Dialog>
  )
}
