import { useLayoutEffect, useState } from 'react'
import { keyPresses, type Handlers } from './press'

/** Listens to the keys. They follow what is on the screen at once. */
export function useKeys(handlers: Handlers) {
  const [press] = useState(keyPresses)
  useLayoutEffect(() => {
    const onKey = (e: KeyboardEvent) => press(e, handlers)
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  })
}
