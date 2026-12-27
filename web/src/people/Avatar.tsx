import { useState } from 'react'
import { photoOf, type Who } from '../api'
import { initials } from '../ui/Face'

const SIZES = {
  xs: 'size-5 text-[0.5625rem]',
  sm: 'size-7 text-hint',
  md: 'size-9 text-meta',
  lg: 'size-12 text-h3',
  xl: 'size-20 text-h1 lg:size-24 lg:text-display',
}

/** Someone, round: their photo, or their initials in their colour. Decorative, beside their name. */
export function Avatar({
  of,
  size = 'md',
  className = '',
}: {
  of: Who
  size?: keyof typeof SIZES
  className?: string
}) {
  const [failed, setFailed] = useState<string>()
  return (
    <span
      aria-hidden="true"
      data-hue={of.hue}
      className={`relative grid shrink-0 place-items-center overflow-hidden rounded-full bg-hue-soft font-semibold text-hue select-none ${SIZES[size]} ${className}`}
    >
      {initials(of.name)}
      {of.photo && failed !== of.photo && (
        <img
          src={photoOf(of.photo)}
          alt=""
          draggable={false}
          loading="lazy"
          className="absolute inset-0 size-full object-cover"
          onError={() => setFailed(of.photo)}
        />
      )}
    </span>
  )
}

/** Several, one over the edge of the other, and how many more. */
export function Avatars({ of, most = 4, size = 'sm' }: { of: Who[]; most?: number; size?: keyof typeof SIZES }) {
  const more = of.length - most
  return (
    <span className="flex shrink-0 items-center -space-x-1" aria-hidden="true">
      {of.slice(0, most).map((w) => (
        <Avatar key={w.id} of={w} size={size} className="ring-2 ring-(--ot-surface)" />
      ))}
      {more > 0 && <span className="ps-3 text-meta text-muted tabular-nums">+{more}</span>}
    </span>
  )
}
