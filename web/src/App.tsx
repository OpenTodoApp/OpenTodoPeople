import { useCallback, useEffect, useState } from 'react'
import { api, type Me, type Status } from './api'
import { forgetAnswers } from './app/data'
import { Shell } from './app/Shell'
import { Gate } from './Gate'
import type { Words } from './i18n/words'
import { forgetHere, keepAllowed } from './notify/device'
import { useNotificationTouched } from './notify/open'
import { forgetCopy, useCopy } from './offline/copy'
import { forgetAppearance, refreshAppearance } from './theme/appearance'
import { UpdateNotice } from './update/UpdateNotice'

export function App({ words, load = api.status }: { words: Words; load?: () => Promise<Status> }) {
  const [status, setStatus] = useState<Status | null>(null)
  const [failed, setFailed] = useState(false)

  const refresh = useCallback(() => {
    load().then(
      (s) => {
        setStatus(s)
        setFailed(false)
      },
      () => setFailed(true),
    )
  }, [load])
  useEffect(refresh, [refresh])

  useCopy(!!status?.me)
  useNotificationTouched()

  const signedIn = useCallback((me: Me) => {
    setStatus((s) => (s ? { ...s, setup: false, me } : s))
  }, [])
  const signedOut = useCallback(() => {
    // What the device kept goes with the session: it is about other people.
    forgetCopy()
    forgetAnswers()
    forgetHere().catch(() => {}) // the server already stopped notifying this device
    setStatus((s) => (s ? { ...s, me: undefined } : s))
    load().then(setStatus, () => {}) // how to sign in again, which the status of someone signed in does not say
  }, [load])

  // The browser may have changed where it is notified while the app was closed.
  const notified = !!status?.me && !status.demo
  useEffect(() => {
    if (notified) keepAllowed().catch(() => {}) // tried again the next time
  }, [notified])

  // The owner's theme: read at sign-in and when they come back to the app, gone with the session.
  const signed = status && Boolean(status.me)
  useEffect(() => {
    if (signed === null) return
    if (!signed) return forgetAppearance()
    const again = () => {
      if (document.visibilityState === 'visible') refreshAppearance().catch(() => {}) // the look of last time stays
    }
    again()
    document.addEventListener('visibilitychange', again)
    return () => document.removeEventListener('visibilitychange', again)
  }, [signed])

  if (failed)
    return (
      <main className="mx-auto max-w-md px-5 py-20">
        <p role="alert">{words.offline}</p>
      </main>
    )
  if (!status) return null
  if (!status.me) return <Gate words={words} status={status} onIn={signedIn} />
  return (
    <div className="group/app">
      <UpdateNotice words={words} />
      <Shell words={words} status={status} me={status.me} onMe={signedIn} onOut={signedOut} />
    </div>
  )
}
