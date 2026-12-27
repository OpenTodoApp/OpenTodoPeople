import { useState, type FormEvent } from 'react'
import { api, type Who } from '../api'
import { useLoad } from '../app/data'
import { saveFile } from '../app/saveFile'
import { useApp } from '../app/useApp'
import { Button, Dialog, Field, Select } from '../ui'

const LENGTHS = [30, 60, 90, 120, 180]

/** A meeting to come with someone: in a calendar of an account, or as a file for whatever calendar the owner has. Their
 * name is in its title, so that it is found again beside them. */
export function PlanDialog({ person, onClose }: { person: Who; onClose: () => void }) {
  const { words, today, act } = useApp()
  const { data, failed } = useLoad('calendars', api.calendars)
  const [busy, setBusy] = useState(false)
  const [picked, setPicked] = useState<string>()
  const t = words.plan
  const open = data?.calendars.filter((c) => c.login) ?? []
  const calendar = picked ?? open[0]?.id ?? ''

  async function make(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    const text = (name: string) => String(f.get(name) ?? '').trim()
    setBusy(true)
    let uid = ''
    const made = await act(
      api
        .plan({
          people: [person.id],
          title: text('title'),
          day: text('day'),
          time: text('time'),
          minutes: Number(text('minutes')),
          place: text('place'),
          ...(calendar && { calendar }),
        })
        .then((r) => {
          uid = r.uid
          return r
        }),
      calendar ? t.done(open.find((c) => c.id === calendar)?.name ?? '') : undefined,
      calendar ? () => api.unplan(uid, calendar) : undefined,
    )
    setBusy(false)
    if (!made) return
    if (!made.saved) saveFile(`${text('day')}.ics`, 'text/calendar', made.file)
    onClose()
  }

  return (
    <Dialog title={t.title} words={words} onClose={onClose}>
      <form className="flex flex-col gap-4" onSubmit={(e) => void make(e)}>
        <Field label={t.what} name="title" defaultValue={t.first(person.name)} maxLength={300} required data-focus />
        <div className="grid grid-cols-2 gap-3">
          <Field label={words.day.label} name="day" type="date" min={today} defaultValue={today} required />
          <Field label={words.moment.time} name="time" type="time" />
        </div>
        <label className="flex flex-col gap-1.5">
          <span className="text-meta font-medium text-default">{t.long}</span>
          <Select name="minutes" defaultValue={60}>
            {LENGTHS.map((m) => (
              <option key={m} value={m}>
                {t.lasts(m)}
              </option>
            ))}
          </Select>
        </label>
        <Field label={words.moment.place} name="place" maxLength={200} autoComplete="off" />
        {open.length > 0 && (
          <label className="flex flex-col gap-1.5">
            <span className="text-meta font-medium text-default">{t.where}</span>
            <Select value={calendar} onChange={(e) => setPicked(e.target.value)}>
              {open.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
              <option value="">{t.file}</option>
            </Select>
          </label>
        )}
        <div className="flex items-center justify-between gap-3">
          <p className="text-meta text-muted">{t.alone}</p>
          <Button variant="primary" type="submit" disabled={busy || (!data && !failed)}>
            {calendar ? t.put : t.make}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
