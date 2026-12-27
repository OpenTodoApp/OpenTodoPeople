import { useEffect } from 'react'
import { go } from '../app/route'

/** The notification of the day, touched, leads to the day: the service worker opens the app there, or says so to the
 * window already open. */
export function useNotificationTouched() {
  useEffect(() => {
    const on = (e: MessageEvent) => e.data === 'today' && go('/')
    navigator.serviceWorker?.addEventListener('message', on)
    return () => navigator.serviceWorker?.removeEventListener('message', on)
  }, [])
}
