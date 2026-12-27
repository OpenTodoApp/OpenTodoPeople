import { useId, useState } from 'react'
import { api, type Dossier, type Who } from '../api'
import { useApp } from '../app/useApp'
import { Button, Dialog } from '../ui'
import { tieName } from './kinds'
import { PeoplePicker } from './PeoplePicker'

/** Who someone is to someone else: their sister, their colleague. The other's page says it from their side. */
export function TieDialog({ person: p, onClose }: { person: Dossier; onClose: () => void }) {
  const { words, choices, act } = useApp()
  const [who, setWho] = useState<Who[]>([])
  const [kind, setKind] = useState('')
  const id = useId()
  const kinds = choices?.ties ?? []
  // What is shown is a word; what is kept is the kind it is of, or the word itself.
  const kept = kinds.find((k) => tieName(k, words).toLowerCase() === kind.trim().toLowerCase()) ?? kind.trim()
  return (
    <Dialog title={words.person.addTie} words={words} onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          void act(api.addTie(p.id, who[0].id, kept), words.saved).then((d) => d && onClose())
        }}
      >
        <PeoplePicker label={words.person.tieWho} value={who} onChange={setWho} one not={[p.id]} />
        <div className="flex flex-col gap-1.5">
          <label htmlFor={id} className="text-meta font-medium">
            {words.person.tieKind(p.name)}
          </label>
          <input
            id={id}
            list={`${id}-kinds`}
            className="ui-input"
            value={kind}
            onChange={(e) => setKind(e.target.value)}
            maxLength={60}
            placeholder={words.person.tieHint}
            autoComplete="off"
            required
          />
          <datalist id={`${id}-kinds`}>
            {kinds.map((k) => (
              <option key={k} value={tieName(k, words)} />
            ))}
          </datalist>
        </div>
        <div className="flex justify-end">
          <Button variant="primary" type="submit" disabled={!who.length || !kind.trim()}>
            {words.save}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

/** Two who are one: what the other has comes here, and the other goes. */
export function MergeDialog({ person: p, onClose }: { person: Dossier; onClose: () => void }) {
  const { words, act } = useApp()
  const [who, setWho] = useState<Who[]>([])
  return (
    <Dialog title={words.person.merge} words={words} onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          void act(api.merge(p.id, who[0].id), words.tidy.merged).then((d) => d && onClose())
        }}
      >
        <p className="text-body text-muted">{words.person.mergeLine(p.name)}</p>
        <PeoplePicker label={words.person.mergeWho} value={who} onChange={setWho} one not={[p.id]} />
        <div className="flex justify-end">
          <Button variant="primary" type="submit" disabled={!who.length}>
            {words.person.mergeIt}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
