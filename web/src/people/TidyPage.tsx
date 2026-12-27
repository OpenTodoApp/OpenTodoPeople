import { api, type HistoryLine } from '../api'
import { lang } from '../app/day'
import { changed, useLoad } from '../app/data'
import { Page, Part } from '../app/Page'
import { go } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Icon } from '../ui'
import { Avatar } from './Avatar'

/** Who may be here twice, and every change of late, each with a way back. */
export function TidyPage({ onMenu }: { onMenu: () => void }) {
  const { words, act, note, fail } = useApp()
  const { data: tidy } = useLoad('tidy', api.tidy)
  const { data: past } = useLoad('history', () => api.history())
  return (
    <Page title={words.nav.tidy} help="tidy" onMenu={onMenu}>
      <Part title={words.tidy.twice} plain={!tidy?.pairs.length}>
        {tidy?.pairs.length ? (
          <ul className="divide-y divide-soft">
            {tidy.pairs.map(({ a, b, why }) => (
              <li key={`${a.id}-${b.id}`} className="flex flex-wrap items-center gap-3 px-4 py-3">
                <span className="flex min-w-0 flex-1 basis-64 flex-wrap items-center gap-x-4 gap-y-2">
                  {[a, b].map((p) => (
                    <button
                      key={p.id}
                      type="button"
                      onClick={() => go(`/people/${p.id}`)}
                      className="flex min-w-0 cursor-pointer items-center gap-2 text-start hover:underline"
                    >
                      <Avatar of={p} size="sm" />
                      <span className="min-w-0 truncate text-body text-strong">{p.name}</span>
                    </button>
                  ))}
                  <span className="text-meta text-muted">{words.tidy.why[why as 'name']}</span>
                </span>
                <span className="flex gap-1">
                  <Button
                    size="sm"
                    className="max-lg:min-h-10"
                    onClick={() => void act(api.merge(a.id, b.id), words.tidy.merged)}
                  >
                    {words.person.mergeIt}
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="max-lg:min-h-10"
                    onClick={() => void api.apart(a.id, b.id).then(changed, fail)}
                  >
                    {words.tidy.apart}
                  </Button>
                </span>
              </li>
            ))}
          </ul>
        ) : (
          <p className="px-1 text-body text-muted">{tidy && words.tidy.none}</p>
        )}
      </Part>
      <Part title={words.tidy.history} plain={!past?.history.length}>
        {past?.history.length ? (
          <ul className="divide-y divide-soft">
            {past.history.map((h) => (
              <Line
                key={h.id}
                line={h}
                onUndo={() =>
                  api.undo(h.id).then(() => {
                    changed()
                    note(words.undone)
                  }, fail)
                }
              />
            ))}
          </ul>
        ) : (
          <p className="px-1 text-body text-muted">{past && words.tidy.noHistory}</p>
        )}
      </Part>
    </Page>
  )
}

function Line({ line: h, onUndo }: { line: HistoryLine; onUndo: () => void }) {
  const { words } = useApp()
  const what = (words.history as Record<string, string>)[h.what] ?? h.what
  return (
    <li className="flex items-center gap-3 px-4 py-2.5">
      <span className="min-w-0 flex-1">
        <span className={`block truncate text-body ${h.undone ? 'text-muted line-through' : 'text-default'}`}>
          {what}
          {h.label && <span className="text-muted"> · {h.label}</span>}
        </span>
        <span className="block text-meta text-muted">
          {new Date(h.at).toLocaleString(lang(), {
            day: 'numeric',
            month: 'short',
            hour: '2-digit',
            minute: '2-digit',
          })}
          {h.by && ` · ${h.by}`}
        </span>
      </span>
      {!h.undone && (
        <Button variant="ghost" size="sm" className="max-lg:min-h-10" onClick={onUndo}>
          <Icon name="undo-2" size="xs" /> {words.undo}
        </Button>
      )}
    </li>
  )
}
