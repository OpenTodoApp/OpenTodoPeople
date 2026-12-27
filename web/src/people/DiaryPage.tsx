import type { ReactNode } from 'react'
import { api, type Moment } from '../api'
import { useLoad } from '../app/data'
import { monthOf } from '../app/day'
import { Empty, Page, Part } from '../app/Page'
import { say } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Icon, SegmentedControl, Select } from '../ui'
import { MomentRow } from './MomentRow'
import { Album, shotsOf } from './Photos'
import { useOlder } from './useOlder'

const ONLY = ['all', 'photos', 'life'] as const
type Only = (typeof ONLY)[number]

/** Everything that happened, with everyone, by month and the last first: the moments, only the photos as an album, or
 * only what changed in people's lives. */
export function DiaryPage({ query, onMenu }: { query: URLSearchParams; onMenu: () => void }) {
  const { words, today, open } = useApp()
  const only = ONLY.find((o) => o === query.get('only')) ?? 'all'
  const year = /^\d{4}$/.test(query.get('year') ?? '') ? query.get('year')! : ''
  const which = {
    limit: 60,
    ...(only === 'photos' && { photos: true }),
    ...(only === 'life' && { life: true }),
    ...(year && { from: year, to: `${year}-12-31` }),
  }
  const { data } = useLoad(`diary ${only} ${year}`, () => api.moments(which))
  const { all, more } = useOlder(data, which)
  const to = (o: Only, y: string) => {
    const q = new URLSearchParams({ ...(o !== 'all' && { only: o }), ...(y && { year: y }) }).toString()
    say(q ? `/diary?${q}` : '/diary')
  }
  const now = Number(today.slice(0, 4))
  const years = data?.first ? Array.from({ length: now - Number(data.first.slice(0, 4)) + 1 }, (_, i) => now - i) : []
  const months = new Map<string, Moment[]>()
  for (const m of all) months.set(m.day.slice(0, 7), [...(months.get(m.day.slice(0, 7)) ?? []), m])
  const whole = (list: Moment[]): ReactNode =>
    only === 'photos' ? (
      <Album shots={shotsOf(list)} />
    ) : (
      <ul className="divide-y divide-soft">
        {list.map((m) => (
          <MomentRow key={m.id} moment={m} />
        ))}
      </ul>
    )
  return (
    <Page
      title={words.nav.diary}
      help="diary"
      onMenu={onMenu}
      actions={
        <Button variant="primary" onClick={() => open({ kind: 'moment', with: [] })}>
          <Icon name="plus" size="xs" /> {words.moment.add}
        </Button>
      }
    >
      {(all.length > 0 || only !== 'all' || year) && (
        <div className="mb-6 flex flex-wrap items-center gap-2">
          <SegmentedControl
            label={words.diary.only}
            value={only}
            options={ONLY.map((id) => ({ id, label: words.diary[id] }))}
            onChange={(o) => to(o, year)}
          />
          {years.length > 1 && (
            <Select
              aria-label={words.diary.year}
              className="w-auto!"
              value={year}
              onChange={(e) => to(only, e.target.value)}
            >
              <option value="">{words.diary.always}</option>
              {years.map((y) => (
                <option key={y} value={y}>
                  {y}
                </option>
              ))}
            </Select>
          )}
        </div>
      )}
      {data && !all.length && (
        <Empty
          icon={<Icon name={only === 'photos' ? 'image' : 'notebook-pen'} size="md" />}
          title={words.diary.none[only]}
          line={words.diary.noneLine[only]}
        />
      )}
      {[...months].map(([month, list]) => (
        <Part key={month} title={monthOf(month)} plain={only === 'photos'}>
          {whole(list)}
        </Part>
      ))}
      {more && (
        <Button size="lg" className="mt-6 w-full" onClick={more}>
          {words.person.older}
        </Button>
      )}
    </Page>
  )
}
