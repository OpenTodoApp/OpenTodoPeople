import { useEffect, useRef, useState, type Ref } from 'react'
import { photoOf, type Moment, type Picture } from '../api'
import { said } from '../app/day'
import { useApp } from '../app/useApp'
import { Button, Icon } from '../ui'
import { useModal } from '../ui/useModal'
import { momentName } from './kinds'
import { shrink } from './shrink'

/** A photo with the moment it is of. */
export type Shot = { photo: Picture; of: Moment }
export const shotsOf = (moments: Moment[]): Shot[] =>
  moments.flatMap((of) => (of.photos ?? []).map((photo) => ({ photo, of })))

/** What a photo is of, for who does not see it: there are no words of its own. */
function useAlt() {
  const { words, choices, today } = useApp()
  return (m: Moment) =>
    words.photos.of(
      [momentName(m.kind, words, choices), m.with.map((w) => w.name).join(', '), said(m.day, today)]
        .filter(Boolean)
        .join(', '),
    )
}

/** The photos of a moment: one as it is, several side by side. */
export function MomentPhotos({ moment: m }: { moment: Moment }) {
  const [at, setAt] = useState<number>()
  const alt = useAlt()
  const all = m.photos ?? []
  if (!all.length) return null
  const alone = all.length === 1
  return (
    <>
      <div className="mt-2 flex flex-wrap gap-1.5">
        {all.map((p, i) => (
          <button
            key={p.id}
            type="button"
            onClick={() => setAt(i)}
            className={`cursor-zoom-in overflow-hidden rounded-surface bg-sunken ${alone ? '' : 'size-24'}`}
          >
            <img
              src={photoOf(p.small)}
              alt={alt(m)}
              width={p.width}
              height={p.height}
              loading="lazy"
              className={alone ? 'h-auto max-h-60 w-auto max-w-full' : 'size-full object-cover'}
            />
          </button>
        ))}
      </div>
      {at !== undefined && <PhotoView shots={shotsOf([m])} start={at} onClose={() => setAt(undefined)} />}
    </>
  )
}

/** Many photos, of many moments, as an album. */
export function Album({ shots }: { shots: Shot[] }) {
  const [at, setAt] = useState<number>()
  const alt = useAlt()
  return (
    <>
      <ul className="grid grid-cols-3 gap-1.5 sm:grid-cols-4">
        {shots.map((s, i) => (
          <li key={s.photo.id}>
            <button
              type="button"
              onClick={() => setAt(i)}
              className="block aspect-square w-full cursor-zoom-in overflow-hidden rounded-surface bg-sunken"
            >
              <img src={photoOf(s.photo.small)} alt={alt(s.of)} loading="lazy" className="size-full object-cover" />
            </button>
          </li>
        ))}
      </ul>
      {at !== undefined && <PhotoView shots={shots} start={at} onClose={() => setAt(undefined)} />}
    </>
  )
}

/** One photo on the whole screen, with what it is of; the arrows go to the others. */
function PhotoView({ shots, start, onClose }: { shots: Shot[]; start: number; onClose: () => void }) {
  const { words, today } = useApp()
  const ref = useModal()
  const alt = useAlt()
  const [i, setI] = useState(start)
  const from = useRef(0)
  const shot = shots[i]
  const move = (by: number) => setI((n) => Math.min(shots.length - 1, Math.max(0, n + by)))
  if (!shot) return null
  const { of, photo } = shot
  return (
    <dialog
      ref={ref}
      onClose={onClose}
      aria-label={alt(of)}
      onKeyDown={(e) => {
        if (e.key === 'ArrowRight') move(1)
        if (e.key === 'ArrowLeft') move(-1)
      }}
      className="m-0 h-dvh max-h-none w-screen max-w-none bg-canvas p-0 text-default"
    >
      <div className="flex h-full flex-col pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]">
        <div className="flex items-center justify-between gap-2 px-3 py-2">
          <span className="ps-2 text-meta text-muted tabular-nums">
            {shots.length > 1 && words.photos.count(i + 1, shots.length)}
          </span>
          <Button variant="ghost" className="ui-btn--icon" aria-label={words.close} onClick={onClose}>
            <Icon name="x" />
          </Button>
        </div>
        <div
          className="flex min-h-0 flex-1 touch-pinch-zoom items-center justify-center gap-2 px-3"
          onPointerDown={(e) => (from.current = e.clientX)}
          onPointerUp={(e) => {
            const by = e.clientX - from.current
            if (e.pointerType === 'touch' && Math.abs(by) > 60) move(by < 0 ? 1 : -1)
          }}
        >
          {shots.length > 1 && (
            <Button
              variant="ghost"
              className="ui-btn--icon max-lg:hidden"
              aria-label={words.photos.before}
              disabled={i === 0}
              onClick={() => move(-1)}
            >
              <Icon name="arrow-left" />
            </Button>
          )}
          <img
            key={photo.id}
            src={photoOf(photo.photo)}
            alt={alt(of)}
            className="mx-auto max-h-full max-w-full min-w-0 rounded-surface object-contain"
          />
          {shots.length > 1 && (
            <Button
              variant="ghost"
              className="ui-btn--icon max-lg:hidden"
              aria-label={words.photos.after}
              disabled={i === shots.length - 1}
              onClick={() => move(1)}
            >
              <Icon name="arrow-right" />
            </Button>
          )}
        </div>
        <div className="mx-auto w-full max-w-[44rem] px-5 py-4 text-center">
          <p className="text-meta text-muted">
            {[of.with.map((w) => w.name).join(', '), of.place, said(of.day, today)].filter(Boolean).join(' · ')}
          </p>
          {of.text && <p className="mt-1 line-clamp-3 text-body text-default">{of.text}</p>}
        </div>
      </div>
    </dialog>
  )
}

/** The photos of a moment being written: those it has, those just chosen, and the way to choose more. */
export function PhotoField({
  kept,
  chosen,
  onKept,
  onChosen,
}: {
  kept: Picture[]
  chosen: Blob[]
  onKept: (p: Picture[]) => void
  onChosen: (b: Blob[]) => void
}) {
  const { words, note } = useApp()
  const picker = useRef<HTMLInputElement>(null)
  const [reading, setReading] = useState(false)
  async function add(files: File[]) {
    setReading(true)
    const got: Blob[] = []
    for (const f of files) {
      try {
        got.push(await shrink(f))
      } catch {
        note(words.photoUnread)
      }
    }
    setReading(false)
    onChosen([...chosen, ...got])
  }
  return (
    <div className="flex flex-wrap items-center gap-2" role="group" aria-label={words.photos.title}>
      {kept.map((p) => (
        <Tile key={p.id} src={photoOf(p.small)} onRemove={() => onKept(kept.filter((x) => x !== p))} />
      ))}
      {chosen.map((b, i) => (
        <New key={i} photo={b} onRemove={() => onChosen(chosen.filter((x) => x !== b))} />
      ))}
      <Button disabled={reading} onClick={() => picker.current?.click()}>
        <Icon name="image-plus" size="xs" /> {words.photos.add}
      </Button>
      <input
        ref={picker}
        type="file"
        accept="image/*"
        multiple
        hidden
        aria-label={words.photos.add}
        onChange={(e) => {
          const files = [...(e.target.files ?? [])]
          e.target.value = ''
          if (files.length) void add(files)
        }}
      />
    </div>
  )
}

function New({ photo, onRemove }: { photo: Blob; onRemove: () => void }) {
  const img = useRef<HTMLImageElement>(null)
  useEffect(() => {
    const url = URL.createObjectURL(photo)
    if (img.current) img.current.src = url
    return () => URL.revokeObjectURL(url)
  }, [photo])
  return <Tile image={img} onRemove={onRemove} />
}

function Tile({ src, image, onRemove }: { src?: string; image?: Ref<HTMLImageElement>; onRemove: () => void }) {
  const { words } = useApp()
  return (
    <span className="relative">
      <img ref={image} src={src} alt="" className="size-18 rounded-surface bg-sunken object-cover" />
      <button
        type="button"
        aria-label={words.photos.remove}
        onClick={onRemove}
        className="absolute -end-1.5 -top-1.5 grid size-6 cursor-pointer place-items-center rounded-full border border-default bg-pop text-default shadow-2"
      >
        <Icon name="x" size="xs" />
      </button>
    </span>
  )
}
