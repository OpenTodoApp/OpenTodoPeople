import { afterEach, expect, it } from 'vitest'
import { go, parse, say } from './route'

afterEach(() => history.replaceState(null, '', '/'))

it('reads a page from its address, and shows today for one it does not know', () => {
  expect(parse('/')).toMatchObject({ page: 'today' })
  expect(parse('/people/12')).toMatchObject({ page: 'people', person: 12 })
  expect(parse('/people/twelve').person).toBeUndefined()
  expect(parse('/settings/ai')).toMatchObject({ page: 'settings', section: 'ai' })
  expect(parse('/orbit', '?circle=2').query.get('circle')).toBe('2')
  expect(parse('/nowhere')).toMatchObject({ page: 'today' })
})

it('goes once to the same address, and a filter leaves nothing to go back through', () => {
  const before = history.length
  go('/people')
  go('/people')
  say('/people?circle=1')
  expect(history.length).toBe(before + 1)
  expect(location.search).toBe('?circle=1')
})
