import { useId, useState } from 'react'
import { api, Refusal, type Device } from '../api'
import type { Words } from '../i18n/words'
import { Blocked, tryHere, useDevices, type Hurdle, type Tried } from '../notify/device'
import { Button, Notice, Select, SettingRow, SettingsSection, Switch } from '../ui'
import { useApp } from '../app/useApp'
import type { PageProps } from './page'

/** Settings › Notifications: this device, when the day is told, and the other devices (OpenSpec: notifications). */
export function Notifications({ words, onNote, onFail }: PageProps) {
  const { devices, here, hurdle, allow, remove, reload } = useDevices()
  const [tried, setTried] = useState<Tried | 'sending' | null>(null)
  const { choices, act } = useApp()

  const say = (work: Promise<unknown>) =>
    work.then(
      () => onNote(''),
      (e) => onFail(e),
    )

  // A browser that says no is not the server's failure: its own words.
  const sayNo = (e: unknown) => new Refusal(0, 'push', e instanceof Blocked ? words.notifyBlocked : words.notifyFailed)
  const allowThis = () =>
    allow().catch((e) => {
      throw sayNo(e)
    })

  return (
    <NotificationsView
      words={words}
      devices={devices}
      here={here}
      hurdle={hurdle}
      tried={tried}
      onTurn={(on) => {
        setTried(null)
        void say(on ? allowThis() : here ? remove(here) : Promise.resolve())
      }}
      onTry={() => {
        setTried('sending')
        void say(
          tryHere()
            .then(setTried, (e) => {
              setTried(null)
              throw sayNo(e)
            })
            .finally(() => void reload().catch(() => {})),
        )
      }}
      onRemove={(d) => void say(remove(d))}
      digest={choices?.digest ?? ''}
      ahead={choices?.ahead ?? 0}
      onAhead={(ahead) => void act(api.choose({ ahead }), words.saved)}
      onDigest={(digest) => void act(api.choose({ digest }), words.saved)}
    />
  )
}

const TONES = { sending: 'info', arrived: 'success', lost: 'warning', refused: 'danger' } as const

export function NotificationsView({
  words,
  devices,
  here,
  hurdle,
  tried = null,
  onTurn,
  onTry,
  onRemove,
  digest,
  onDigest,
  ahead,
  onAhead,
}: {
  words: Words
  devices: Device[] | null
  here?: Device
  hurdle: Hurdle | null
  tried?: Tried | 'sending' | null
  onTurn: (on: boolean) => void
  onTry: () => void
  onRemove: (d: Device) => void
  /** At what time, as 08:30; empty is never. */
  digest: string
  onDigest: (at: string) => void
  /** How many minutes before an appointment; 0 never. */
  ahead: number
  onAhead: (minutes: number) => void
}) {
  const id = useId()
  const lang = document.documentElement.lang || 'en'
  const day = (iso: string) => new Date(iso).toLocaleDateString(lang, { day: 'numeric', month: 'short' })
  const others = (devices ?? []).filter((d) => !d.here)
  return (
    <>
      <SettingsSection title={words.thisDevice}>
        <SettingRow
          label={words.notifyHere}
          description={hurdle ? words.notifyHurdle(hurdle) : words.notifyCarried}
          htmlFor={`${id}-here`}
          control={
            <Switch
              id={`${id}-here`}
              checked={!!here}
              disabled={!!hurdle || !devices}
              onChange={onTurn}
              label={words.notifyHere}
              hideLabel
            />
          }
          inline
        />
        {here && (
          <SettingRow
            label={words.notifyTry}
            description={!tried && here.problem && words.notifyProblem}
            control={
              <Button size="sm" onClick={onTry} disabled={tried === 'sending'}>
                {words.notifySend}
              </Button>
            }
            inline
          />
        )}
        {tried && (
          <div className="py-3">
            <Notice tone={TONES[tried]}>{words.notifyTried[tried]}</Notice>
          </div>
        )}
      </SettingsSection>
      <SettingsSection title={words.set.digest.title} description={words.set.digest.line}>
        <SettingRow
          label={words.set.digest.on}
          htmlFor={`${id}-digest`}
          control={
            <Switch
              id={`${id}-digest`}
              checked={!!digest}
              onChange={(on) => onDigest(on ? '08:30' : '')}
              label={words.set.digest.on}
              hideLabel
            />
          }
          inline
        />
        {digest && (
          <SettingRow
            label={words.set.digest.at}
            htmlFor={`${id}-at`}
            control={
              <input
                id={`${id}-at`}
                type="time"
                className="ui-input w-32!"
                defaultValue={digest}
                required
                onBlur={(e) => e.target.value && e.target.value !== digest && onDigest(e.target.value)}
              />
            }
            inline
          />
        )}
      </SettingsSection>
      <SettingsSection title={words.set.digest.before} description={words.set.digest.beforeLine}>
        <SettingRow
          label={words.set.digest.ahead}
          htmlFor={`${id}-ahead`}
          control={
            <Select id={`${id}-ahead`} value={ahead} onChange={(e) => onAhead(Number(e.target.value))}>
              {[...new Set([0, 15, 30, 60, 120, ahead])]
                .sort((a, b) => a - b)
                .map((n) => (
                  <option key={n} value={n}>
                    {words.set.digest.minutes(n)}
                  </option>
                ))}
            </Select>
          }
        />
      </SettingsSection>
      {others.length > 0 && (
        <SettingsSection title={words.otherDevices}>
          {others.map((d) => (
            <SettingRow
              key={d.id}
              label={d.name}
              description={
                (d.sentAt ? words.notifyLast(day(d.sentAt)) : words.notifySince(day(d.allowedAt))) +
                (d.problem ? ` ${words.notifyProblem}` : '')
              }
              control={
                <Button size="sm" onClick={() => onRemove(d)}>
                  {words.remove}
                </Button>
              }
              inline
            />
          ))}
        </SettingsSection>
      )}
    </>
  )
}
