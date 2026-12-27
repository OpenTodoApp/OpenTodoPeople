import { useId } from 'react'
import type { Words } from '../i18n/words'
import { SettingRow, SettingsSection, Switch } from '../ui'
import { turnCopy, useCopyState, type CopyState } from './copy'

/** What is on this device to read without a network, and the switch that keeps it there. */
export function CopySection({ words }: { words: Words }) {
  return <CopyView words={words} copy={useCopyState()} onTurn={(on) => void turnCopy(on)} />
}

export function CopyView({ words, copy, onTurn }: { words: Words; copy: CopyState; onTurn: (on: boolean) => void }) {
  const has = copy.people > 0 ? words.people.count(copy.people) : ''
  const status = copy.can && copy.on ? [has, copy.working && words.copyTaking].filter(Boolean).join(' · ') : ''
  const id = useId()
  return (
    <SettingsSection title={words.thisDevice}>
      <SettingRow
        label={words.copyRow}
        description={copy.can ? words.copyLine : words.copyNeeds}
        status={status}
        htmlFor={id}
        control={
          <Switch
            id={id}
            checked={copy.can && copy.on}
            disabled={!copy.can}
            onChange={onTurn}
            label={words.copyRow}
            hideLabel
          />
        }
        inline
      />
    </SettingsSection>
  )
}
