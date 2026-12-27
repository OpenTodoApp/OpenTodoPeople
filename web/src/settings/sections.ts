import type { GuidePage } from '../help/pages'
import type { Words } from '../i18n/words'
import type { IconName } from '../ui'

export type SectionId =
  | 'account'
  | 'appearance'
  | 'today'
  | 'page'
  | 'notifications'
  | 'opentodo'
  | 'read'
  | 'calendars'
  | 'contacts'
  | 'ai'
  | 'tokens'
  | 'data'
  | 'about'

/** A section of the settings: its address, icon, words, and the group it is listed under (as OpenTodo's
 * settingsSections). line is said in the list; lead, when there is one, opens the section's page instead; help is its
 * page of the guide. */
export type Section = { id: SectionId; icon: IconName; label: string; line: string; lead?: string; help?: GuidePage }
export type Group = { id: string; label: string; sections: Section[] }

/** The groups of sections: nothing that the demo refuses. */
export function groups(words: Words, demo: boolean): Group[] {
  const { sections: s } = words.set
  const one = (id: Exclude<SectionId, 'about'>, icon: IconName, help: GuidePage): Section => ({
    id,
    icon,
    help,
    ...s[id],
  })
  return [
    {
      id: 'you',
      label: words.set.you,
      sections: [one('account', 'user-round', 'account'), one('appearance', 'palette', 'themes')],
    },
    {
      id: 'people',
      label: words.nav.people,
      sections: [
        one('today', 'sun', 'today'),
        one('page', 'contact', 'customise'),
        ...(demo ? [] : [one('notifications', 'bell', 'notifications')]),
        one('data', 'hard-drive', 'data'),
      ],
    },
    {
      id: 'links',
      label: words.set.links,
      sections: [
        ...(demo ? [] : [one('opentodo', 'check', 'opentodo'), one('read', 'book-open', 'read')]),
        one('calendars', 'calendar', 'calendars'),
        ...(demo ? [] : [one('contacts', 'smartphone', 'contacts')]),
        one('ai', 'sparkles', 'ai'),
        ...(demo ? [] : [one('tokens', 'plug', 'agents')]),
      ],
    },
  ]
}

/** About is set apart, at the end of the list, as in OpenTodo. */
export function about(words: Words): Section {
  return { id: 'about', icon: 'heart', ...words.set.sections.about }
}

export function find(words: Words, demo: boolean, id?: string): Section | undefined {
  if (id === 'about') return about(words)
  return groups(words, demo)
    .flatMap((g) => g.sections)
    .find((s) => s.id === id)
}
