/** What the browser's own picker gives of a contact (Contact Picker API: Chrome on Android). */
type Picked = { name?: string[]; email?: string[]; tel?: string[] }
type Contacts = { select: (what: string[], how: { multiple: boolean }) => Promise<Picked[]> }

const picker = () => (navigator as Navigator & { contacts?: Contacts }).contacts

/** Whether this phone lets a person choose some of its contacts for a page. */
export const phoneHasContacts = () => typeof picker()?.select === 'function'

const clean = (s: string) => s.replace(/[\\,;]/g, '\\$&').replace(/\r?\n/g, '\\n')

/** Those chosen, as the vCards that an import reads. */
export function cards(list: Picked[]): string {
  return list
    .filter((c) => c.name?.[0])
    .map((c) =>
      [
        'BEGIN:VCARD',
        'VERSION:3.0',
        `FN:${clean(c.name![0]!)}`,
        ...[...new Set(c.tel)].map((v) => `TEL:${clean(v)}`),
        ...[...new Set(c.email)].map((v) => `EMAIL:${clean(v)}`),
        'END:VCARD',
        '',
      ].join('\r\n'),
    )
    .join('')
}

/** Asks the phone for some contacts, which the person ticks in its own list; undefined when they chose nobody. */
export async function fromPhone(): Promise<File | undefined> {
  const text = cards((await picker()?.select(['name', 'tel', 'email'], { multiple: true })) ?? [])
  return text ? new File([text], 'contacts.vcf', { type: 'text/vcard' }) : undefined
}
