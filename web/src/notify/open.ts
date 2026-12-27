import { useEffect } from 'react'
import { go } from '../app/route'

/** A notification, touched, leads to the day or to whom it is about: the service worker opens the app there, or says so to the
 * window already open. */
export function useNotificationTouched() {
  useEffect(() => {
    const on = (e: MessageEvent<{ go?: string } | string>) => {
      if (typeof e.data === 'object' && e.data?.go) go(e.data.go)
    }
    navigator.serviceWorker?.addEventListener('message', on)
    return () => navigator.serviceWorker?.removeEventListener('message', on)
  }, [])
}
