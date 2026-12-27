import { useEffect, useState } from 'react'
import { api, Refusal, type Dossier } from '../api'
import { lang } from '../app/day'
import { useApp } from '../app/useApp'
import { Button, CopyButton, Dialog, Markdown, Problem } from '../ui'

/** What the owner's AI writes about someone: what to know before seeing them, or a first draft of a message. It is
 * only shown: the owner copies it, and sends it themselves. */
export function Written({
  kind,
  person: p,
  onClose,
}: {
  kind: 'brief' | 'draft'
  person: Dossier
  onClose: () => void
}) {
  const { words } = useApp()
  const [about, setAbout] = useState('')
  const [text, setText] = useState('')
  const [busy, setBusy] = useState(kind === 'brief')
  const [problem, setProblem] = useState('')

  const settle = (work: Promise<string>, gone: () => boolean = () => false) =>
    work
      .then(
        (t) => !gone() && setText(t),
        (e: unknown) => !gone() && setProblem(e instanceof Refusal && e.message ? e.message : words.offline),
      )
      .finally(() => !gone() && setBusy(false))

  useEffect(() => {
    if (kind !== 'brief') return
    let gone = false
    void settle(
      api.brief(p.id, lang()).then((r) => r.brief),
      () => gone,
    )
    return () => {
      gone = true
    }
    // Once, for the person it was opened for.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [kind, p.id])

  return (
    <Dialog
      title={kind === 'brief' ? words.byAI.briefOf(p.name) : words.byAI.draftFor(p.name)}
      words={words}
      onClose={onClose}
    >
      {kind === 'draft' && (
        <form
          className="flex flex-col gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            setBusy(true)
            setProblem('')
            void settle(api.draft(p.id, about, lang()).then((r) => r.draft))
          }}
        >
          <label className="flex flex-col gap-1.5">
            <span className="text-meta font-medium">{words.byAI.about}</span>
            <input
              className="ui-input"
              value={about}
              onChange={(e) => setAbout(e.target.value)}
              maxLength={500}
              placeholder={words.byAI.aboutHint}
              data-focus
              autoComplete="off"
            />
          </label>
          <div className="flex justify-end">
            <Button variant={text ? 'secondary' : 'primary'} type="submit" disabled={busy}>
              {text ? words.byAI.again : words.byAI.write}
            </Button>
          </div>
        </form>
      )}
      <Problem>{problem}</Problem>
      <div aria-live="polite" className="empty:hidden">
        {busy ? (
          <p className="animate-pulse py-4 text-body text-muted motion-reduce:animate-none">{words.byAI.busy}</p>
        ) : kind === 'draft' && text ? (
          <textarea
            aria-label={words.byAI.draftFor(p.name)}
            className="ui-input [field-sizing:content] min-h-32 resize-y"
            value={text}
            onChange={(e) => setText(e.target.value)}
          />
        ) : text ? (
          <Markdown source={text} />
        ) : null}
      </div>
      {text && !busy && (
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p className="text-meta text-muted">{words.byAI.check}</p>
          <CopyButton words={words} label={words.copy} text={() => text} />
        </div>
      )}
    </Dialog>
  )
}
