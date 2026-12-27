import { expect, test } from 'vitest'
import { cards } from './phoneContacts'

test('the contacts chosen on a phone become cards, and nothing in a name can add a line', () => {
  const text = cards([
    { name: ['Marta Ferri'], tel: ['+39 1', '+39 1'], email: ['marta@example.org'] },
    { name: ['A;B,\nTEL:1'] },
    { name: [], tel: ['1'] },
  ])
  expect(text.match(/BEGIN:VCARD/g)).toHaveLength(2)
  expect(text.match(/^TEL:/gm)).toHaveLength(1)
  expect(text).toContain('FN:A\\;B\\,\\nTEL:1')
})
