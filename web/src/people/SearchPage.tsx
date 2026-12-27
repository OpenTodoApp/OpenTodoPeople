import { useEffect, useState } from 'react'
import { api, Refusal, type Who } from '../api'
import { lang } from '../app/day'
import { useLoad } from '../app/data'
import { Page, Part } from '../app/Page'
import { go, say } from '../app/route'
import { useApp } from '../app/useApp'
import { Button, Icon, Markdown, Problem } from '../ui'
import { Avatar } from './Avatar'
import { MomentRow } from './MomentRow'
import { NoteRow } from './NoteRow'

/** Everything written, by its words; and with an AI, a question answered from it, with whom it is about. */
export function SearchPage({ query, onMenu }: { query: URLSearchParams; onMenu: () => void }) {
  const { words, status } = useApp()
  const [q, setQ] = useState(query.get('q') ?? '')
  const [asked, setAsked] = useState(q)
  const [answer, setAnswer] = useState<{ to: string; text?: string; people?: Who[]; problem?: string } | null>(null)
  useEffect(() => {
    const t = setTimeout(() => {
      setAsked(q.trim())
      const path = `/search${q.trim() ? `?q=${encodeURIComponent(q.trim())}` : ''}`
      if (path !== location.pathname + location.search) say(path)
    }, 200)
    return () => clearTimeout(t)
  }, [q])
  const { data, failed } = useLoad(asked ? `search ${asked}` : '', () => api.search(asked))

  async function ask() {
    const to = q.trim()
    setAnswer({ to })
    try {
      const r = await api.ask(to, lang())
      const people = [...new Map(r.sources.map((s) => [s.person.id, s.person])).values()]
      setAnswer({ to, text: r.answer.replace(/\s?\[\d+(,\s*\d+)*\]/g, ''), people })
    } catch (e) {
      setAnswer({ to, problem: e instanceof Refusal && e.message ? e.message : words.offline })
    }
  }
  const nothing = data && !data.people.length && !data.moments.length && !data.notes.length
  return (
    <Page title={words.search} help="search" onMenu={onMenu}>
      <form
        className="flex gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          if (status.ai && q.trim()) void ask()
        }}
      >
        <label className="relative min-w-0 flex-1">
          <span className="sr-only">{words.searching.hint}</span>
          <Icon name="search" className="pointer-events-none absolute start-3 top-1/2 -translate-y-1/2 text-faint" />
          <input
            type="search"
            autoFocus
            value={q}
            onChange={(e) => setQ(e.target.value)}
            maxLength={500}
            placeholder={status.ai ? words.searching.hintAI : words.searching.hint}
            className="ui-input min-h-11 ps-9"
          />
        </label>
        {status.ai && (
          <Button size="lg" type="submit" disabled={!q.trim() || (!!answer && !answer.text && !answer.problem)}>
            <Icon name="sparkles" /> {words.searching.ask}
          </Button>
        )}
      </form>
      {answer && (
        <section
          aria-live="polite"
          aria-label={words.searching.answer}
          className="mt-4 rounded-card border border-soft bg-accent-soft/40 p-4 text-body text-default max-lg:rounded-phone-card"
        >
          <p className="mb-2 text-meta text-muted">{answer.to}</p>
          {answer.text ? (
            <Markdown source={answer.text} />
          ) : (
            !answer.problem && <p className="animate-pulse text-muted motion-reduce:animate-none">{words.byAI.busy}</p>
          )}
          <Problem>{answer.problem}</Problem>
          {!!answer.people?.length && (
            <div className="mt-3 flex flex-wrap gap-1.5">
              {answer.people.map((p) => (
                <button
                  key={p.id}
                  type="button"
                  onClick={() => go(`/people/${p.id}`)}
                  className="inline-flex min-h-8 cursor-pointer items-center gap-1.5 rounded-full border border-soft bg-surface py-0.5 ps-1 pe-3 text-meta hover:bg-hover"
                >
                  <Avatar of={p} size="xs" /> {p.name}
                </button>
              ))}
            </div>
          )}
        </section>
      )}
      <div className="mt-6">
        <Problem>{asked && failed ? words.offline : ''}</Problem>
        {asked && data && (
          <>
            {nothing && <p className="py-12 text-center text-body text-muted">{words.noResults}</p>}
            {data.people.length > 0 && (
              <Part title={words.nav.people} count={data.people.length}>
                <ul className="divide-y divide-soft">
                  {data.people.map((p) => (
                    <li key={p.id}>
                      <button
                        type="button"
                        onClick={() => go(`/people/${p.id}`)}
                        className="flex min-h-13 w-full cursor-pointer items-center gap-3 px-4 py-2 text-start hover:bg-hover"
                      >
                        <Avatar of={p} />
                        <span className="min-w-0">
                          <span className="block truncate text-body text-strong">{p.name}</span>
                          <span className="block truncate text-meta text-muted">
                            {[p.work, p.place].filter(Boolean).join(' · ')}
                          </span>
                        </span>
                      </button>
                    </li>
                  ))}
                </ul>
              </Part>
            )}
            {data.notes.length > 0 && (
              <Part title={words.searching.notes} count={data.notes.length}>
                <ul className="divide-y divide-soft">
                  {data.notes.map((n) => (
                    <NoteRow key={n.id} note={n} named />
                  ))}
                </ul>
              </Part>
            )}
            {data.moments.length > 0 && (
              <Part title={words.sections.moments} count={data.moments.length}>
                <ul className="divide-y divide-soft">
                  {data.moments.map((m) => (
                    <MomentRow key={m.id} moment={m} />
                  ))}
                </ul>
              </Part>
            )}
          </>
        )}
        {!asked && <p className="px-1 text-meta leading-relaxed text-muted">{words.searching.tips}</p>}
      </div>
    </Page>
  )
}
