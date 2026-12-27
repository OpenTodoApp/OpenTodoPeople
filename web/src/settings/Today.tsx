import { api, type ChoicesEdit } from '../api'
import { useApp } from '../app/useApp'
import { Select, SettingRow, SettingsSection, Switch } from '../ui'

const DAYS = [0, 1, 3, 7, 14, 21, 30]

/** Settings › Your day: how many hellos, how long before a date, and whose day it is. */
export function Today() {
  const { words, choices, act } = useApp()
  if (!choices) return null
  const t = words.set.day
  const choose = (c: ChoicesEdit) => void act(api.choose(c), words.saved)
  const zones = Intl.supportedValuesOf('timeZone')
  const here = Intl.DateTimeFormat().resolvedOptions().timeZone
  return (
    <>
      <SettingsSection title={words.nav.today}>
        <SettingRow
          label={t.hellos}
          description={t.hellosLine}
          htmlFor="day-hellos"
          control={
            <Select id="day-hellos" value={choices.hellos} onChange={(e) => choose({ hellos: Number(e.target.value) })}>
              {Array.from({ length: 11 }, (_, n) => (
                <option key={n} value={n}>
                  {t.many(n)}
                </option>
              ))}
            </Select>
          }
        />
        <SettingRow
          label={t.before}
          description={t.beforeLine}
          htmlFor="day-before"
          control={
            <Select id="day-before" value={choices.before} onChange={(e) => choose({ before: Number(e.target.value) })}>
              {[...new Set([...DAYS, choices.before])]
                .sort((a, b) => a - b)
                .map((n) => (
                  <option key={n} value={n}>
                    {words.dates.daysBefore(n)}
                  </option>
                ))}
            </Select>
          }
        />
        <SettingRow
          label={words.day.memories}
          description={t.memoriesLine}
          control={
            <Switch
              checked={choices.memories}
              onChange={(memories) => choose({ memories })}
              label={words.day.memories}
              hideLabel
            />
          }
          inline
        />
      </SettingsSection>
      <SettingsSection title={t.whose}>
        <SettingRow
          label={words.person.timezone}
          description={choices.timezone === here ? undefined : t.zoneHere(here)}
          htmlFor="day-zone"
          control={
            <Select id="day-zone" value={choices.timezone} onChange={(e) => choose({ timezone: e.target.value })}>
              {!choices.timezone && <option value="">UTC</option>}
              {[...new Set([choices.timezone || here, here, ...zones])].map((z) => (
                <option key={z} value={z}>
                  {z.replaceAll('_', ' ')}
                </option>
              ))}
            </Select>
          }
        />
        <SettingRow
          label={t.language}
          description={t.languageLine}
          htmlFor="day-language"
          control={
            <Select
              id="day-language"
              value={choices.language}
              onChange={(e) => choose({ language: e.target.value as 'en' | 'it' })}
            >
              <option value="en">English</option>
              <option value="it">Italiano</option>
            </Select>
          }
        />
      </SettingsSection>
    </>
  )
}
