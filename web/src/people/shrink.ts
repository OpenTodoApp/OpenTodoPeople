/** The longest side of a photo the server keeps, in pixels. */
const LONGEST = 1600

/** A photo as large as a screen shows it. It is drawn again here: what else was in the file, such as where it was
 * taken, never leaves the device, and neither do its megabytes. */
export async function shrink(file: File): Promise<Blob> {
  const photo = await createImageBitmap(file)
  const by = Math.min(1, LONGEST / Math.max(photo.width, photo.height))
  const canvas = document.createElement('canvas')
  canvas.width = Math.max(1, Math.round(photo.width * by))
  canvas.height = Math.max(1, Math.round(photo.height * by))
  const c = canvas.getContext('2d')
  if (!c) throw new Error('no canvas')
  c.imageSmoothingQuality = 'high'
  c.fillStyle = 'white'
  c.fillRect(0, 0, canvas.width, canvas.height)
  c.drawImage(photo, 0, 0, canvas.width, canvas.height)
  photo.close()
  return new Promise((done, fail) =>
    canvas.toBlob((b) => (b ? done(b) : fail(new Error('no image'))), 'image/jpeg', 0.88),
  )
}
