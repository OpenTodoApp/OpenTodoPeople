import { useEffect, useState } from 'react'
import { api, type Person } from '../api'
import { useApp } from '../app/useApp'
import { CENTRE, toJpeg, type View } from '../settings/crop'
import { PhotoCrop } from '../settings/PhotoCrop'
import { Button, Dialog, Problem } from '../ui'

/** A photo of someone, cropped here: the file itself, and where it was taken, never leave the device. */
export function PhotoDialog({ person, file, onClose }: { person: Person; file: File; onClose: () => void }) {
  const { words, act } = useApp()
  const [photo, setPhoto] = useState<ImageBitmap>()
  const [view, setView] = useState<View>(CENTRE)
  const [problem, setProblem] = useState('')
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    let read: ImageBitmap | undefined
    let gone = false
    createImageBitmap(file).then(
      (b) => {
        if (gone) return b.close()
        setPhoto((read = b))
      },
      () => setProblem(words.photoUnread),
    )
    return () => {
      gone = true
      read?.close()
    }
  }, [file, words])
  async function save() {
    setBusy(true)
    const done = await act(
      toJpeg(photo!, view).then((b) => api.setPhoto(person.id, b)),
      words.saved,
    )
    setBusy(false)
    if (done) onClose()
  }
  return (
    <Dialog title={person.name} words={words} onClose={onClose}>
      <div className="flex justify-center">
        {photo && <PhotoCrop words={words} photo={photo} view={view} onView={setView} />}
      </div>
      <Problem>{problem}</Problem>
      <div className="flex justify-end gap-2">
        <Button onClick={onClose}>{words.cancel}</Button>
        <Button variant="primary" disabled={busy || !photo} onClick={() => void save()}>
          {words.save}
        </Button>
      </div>
    </Dialog>
  )
}
