import { useState, type FormEvent } from 'react'
import { api, type ImportantDate } from '../api'
import { useApp } from '../app/useApp'
import { Button, Dialog, Field, Select } from '../ui'

/** A date to remember: a birthday, an anniversary or any other day of the year, with its year when it is known. */
export function DateDialog({ person, date, onClose }: { person: number; date?: ImportantDate; onClose: () => void }) {
  const { words, act } = useApp()
  const [kind, setKind] = useState(date?.kind ?? 'birthday')
  const [busy, setBusy] = useState(false)
  const months = Array.from({ length: 12 }, (_, m) =>
    new Date(2024, m, 1).toLocaleDateString(document.documentElement.lang || 'en', { month: 'long' }),
  )
  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    const text = (n: string) => String(f.get(n) ?? '').trim()
    const two = (n: string) => text(n).padStart(2, '0')
    const edit = {
      kind,
      label: text('label'),
      on: `${text('year') ? text('year').padStart(4, '0') : '-'}-${two('month')}-${two('day')}`,
      before: Number(text('before')),
    }
    setBusy(true)
    const done = await act(date ? api.editDate(date.id, edit) : api.addDate(person, edit), words.saved)
    setBusy(false)
    if (done) onClose()
  }
  return (
    <Dialog title={date ? words.dates.change : words.dates.add} words={words} onClose={onClose}>
      <form className="flex flex-col gap-4" onSubmit={(e) => void save(e)}>
        <div className="flex flex-col gap-1.5">
          <label htmlFor="date-kind" className="text-meta font-medium">
            {words.capture.kind}
          </label>
          <Select id="date-kind" value={kind} onChange={(e) => setKind(e.target.value)}>
            {(['birthday', 'anniversary', 'other'] as const).map((k) => (
              <option key={k} value={k}>
                {words.dates[k]}
              </option>
            ))}
          </Select>
        </div>
        {kind !== 'birthday' && (
          <Field
            label={words.dates.label}
            name="label"
            defaultValue={date?.label}
            maxLength={60}
            autoComplete="off"
            required={kind === 'other'}
          />
        )}
        <fieldset>
          <legend className="mb-1.5 text-meta font-medium">{words.day.label}</legend>
          <div className="flex gap-2">
            <input
              name="day"
              aria-label={words.dates.day}
              placeholder={words.dates.day}
              inputMode="numeric"
              pattern="[0-9]{1,2}"
              required
              className="ui-input w-16!"
              defaultValue={date?.day}
              data-focus={date ? undefined : ''}
            />
            <Select name="month" aria-label={words.dates.month} defaultValue={date?.month ?? 1}>
              {months.map((m, i) => (
                <option key={m} value={i + 1}>
                  {m}
                </option>
              ))}
            </Select>
            <input
              name="year"
              aria-label={words.dates.year}
              placeholder={words.dates.year}
              inputMode="numeric"
              pattern="[0-9]{4}"
              className="ui-input w-20!"
              defaultValue={date?.year || ''}
            />
          </div>
        </fieldset>
        <div className="flex flex-col gap-1.5">
          <label htmlFor="date-before" className="text-meta font-medium">
            {words.dates.before}
          </label>
          <Select id="date-before" name="before" defaultValue={date?.before ?? -2}>
            <option value={-2}>{words.dates.asUsual}</option>
            <option value={-1}>{words.dates.never}</option>
            {[...new Set([0, 1, 3, 7, 14, 30, ...(date?.before && date.before > 0 ? [date.before] : [])])]
              .sort((a, b) => a - b)
              .map((n) => (
                <option key={n} value={n}>
                  {words.dates.daysBefore(n)}
                </option>
              ))}
          </Select>
        </div>
        <div className="flex items-center justify-between gap-2">
          {date ? (
            <Button
              variant="danger"
              onClick={() => void act(api.removeDate(date.id), words.dates.removed).then((d) => d && onClose())}
            >
              {words.remove}
            </Button>
          ) : (
            <span />
          )}
          <Button variant="primary" type="submit" disabled={busy}>
            {words.save}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
