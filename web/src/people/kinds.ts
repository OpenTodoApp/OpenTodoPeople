import type { Choices, Way } from '../api'
import type { Words } from '../i18n/words'
import type { IconName } from '../ui'

// The kinds of things: how each is drawn, said and reached.

export const momentIcons: Record<string, IconName> = {
  met: 'users',
  call: 'phone',
  video: 'video',
  message: 'message-square',
  email: 'mail',
  letter: 'send',
  gift: 'gift',
  other: 'circle-dot',
  home: 'house',
  job: 'briefcase',
  study: 'graduation-cap',
  love: 'heart',
  child: 'baby',
  loss: 'cloud',
  milestone: 'flag',
}
export const momentIcon = (kind: string): IconName => momentIcons[kind] ?? 'circle-dot'

/** What changes in someone's life: kept as a moment that is not having been in touch. */
export const LIFE = ['home', 'job', 'study', 'love', 'child', 'loss', 'milestone'] as const

/** A kind of moment by its name: one the app knows, or one of the person's own. */
export function momentName(kind: string, words: Words, choices?: Choices): string {
  const known = { ...words.moments, ...words.life.kinds } as Record<string, string>
  return known[kind] ?? choices?.kinds.find((k) => k.id === kind)?.name ?? words.moments.other
}

export const wayIcon = (kind: string): IconName =>
  (({ email: 'mail', phone: 'phone', address: 'map-pin', link: 'link' })[kind] as IconName) ?? 'message-square'

/** A way to reach someone by its name, the person's label for it first. */
export const wayName = (w: Way, words: Words) => w.label || wayKind(w.kind, words)
export const wayKind = (kind: string, words: Words) =>
  (words.ways as Record<string, string>)[kind] ?? kind.charAt(0).toUpperCase() + kind.slice(1)

/** A tie by its name; any other word is said as the person wrote it. */
export const tieName = (kind: string, words: Words) => (words.ties as Record<string, string>)[kind] ?? kind

const digits = (s: string) => s.replace(/[^\d]/g, '')
const handle = (s: string) => encodeURIComponent(s.trim().replace(/^@/, ''))

/** The address that opens a way to reach someone, in the app of the device that does it; undefined when there is none.
 * They are links the person follows: nothing is asked of them before. */
export function reach(w: Way): string | undefined {
  const v = w.value.trim()
  if (/^https?:\/\//i.test(v)) return v
  switch (w.kind) {
    case 'email':
      return `mailto:${encodeURIComponent(v).replaceAll('%40', '@')}`
    case 'phone':
      return `tel:${v.replace(/[^\d+]/g, '')}`
    case 'address':
      return `https://www.openstreetmap.org/search?query=${encodeURIComponent(v)}`
    case 'link':
      return /^[\w-]+(\.[\w-]+)+(\/|$)/.test(v) ? `https://${v}` : undefined
    case 'whatsapp':
      return digits(v) ? `https://wa.me/${digits(v)}` : undefined
    case 'signal':
      return digits(v).length > 6 ? `https://signal.me/#p/+${digits(v)}` : undefined
    case 'telegram':
      return `https://t.me/${/^\+?\d+$/.test(v) ? `+${digits(v)}` : handle(v)}`
    case 'threema':
      return `https://threema.id/${handle(v)}`
    case 'matrix':
      return `https://matrix.to/#/${encodeURIComponent(v)}`
    case 'messenger':
      return `https://m.me/${handle(v)}`
    case 'instagram':
      return `https://www.instagram.com/${handle(v)}`
    case 'linkedin':
      return `https://www.linkedin.com/in/${handle(v)}`
    case 'bluesky':
      return `https://bsky.app/profile/${handle(v)}`
    case 'mastodon': {
      const [, user, host] = /^@?([^@]+)@([\w.-]+)$/.exec(v) ?? []
      return host ? `https://${host}/@${encodeURIComponent(user)}` : undefined
    }
  }
}

/** The ways that start a conversation, the quickest first; each says which kind of moment it makes. */
export function talk(ways: Way[]): { way: Way; href: string; moment: string }[] {
  const order = ['phone', 'signal', 'whatsapp', 'telegram', 'threema', 'matrix', 'messenger', 'email']
  return ways
    .filter((w) => order.includes(w.kind))
    .sort((a, b) => order.indexOf(a.kind) - order.indexOf(b.kind))
    .flatMap((way) => {
      const href = reach(way)
      const moment = way.kind === 'phone' ? 'call' : way.kind === 'email' ? 'email' : 'message'
      return href ? [{ way, href, moment }] : []
    })
}

/** A link out of the app: a page opens beside it, a phone number in the app that calls. */
export const out = (href: string) =>
  href.startsWith('http') ? { href, target: '_blank', rel: 'noopener noreferrer' } : { href }
