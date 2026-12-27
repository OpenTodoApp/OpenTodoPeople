import { LINKS } from '../links'

/** The pages of the guide, in its order: docs/guide/<page>.md and docs/guide/it/<page>.md. */
export const PAGES = [
  'start',
  'today',
  'capture',
  'people',
  'promises',
  'matters',
  'circles',
  'orbit',
  'places',
  'diary',
  'search',
  'tidy',
  'privacy',
  'customise',
  'notifications',
  'opentodo',
  'read',
  'calendars',
  'contacts',
  'integrations',
  'ai',
  'agents',
  'data',
  'themes',
  'phone',
  'account',
] as const
export type GuidePage = (typeof PAGES)[number]

/** The same page on the website, in English. */
export const onWebsite = (page?: GuidePage) => `${LINKS.guide}${page ? `${page}/` : ''}`
