import { describe, expect, it } from 'vitest'
import { allTags, buildSections, matches } from './sidebarModel'
import type { GroupView, ServerView } from '../types'

const srv = (id: string, name: string, extra: Partial<ServerView> = {}): ServerView => ({
  id, name, host: `${id}.example.com`, user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false, ...extra,
})
const groups: GroupView[] = [{ id: 'g1', name: 'Prod', route: '', color: '', production: false }, { id: 'g2', name: 'Stage', route: '', color: '', production: false }]

describe('sidebar model', () => {
  const list = [
    srv('a', 'Web', { group: 'g1', tags: ['nginx', 'web'], favorite: true }),
    srv('b', 'DB', { group: 'g1', tags: ['pg'] }),
    srv('c', 'CI', { group: 'g2' }),
    srv('d', 'Lone'),
    srv('e', 'Orphan', { group: 'deleted-group' }),
  ]

  it('orders favourites, groups, then ungrouped; a favourite also stays in its group', () => {
    const s = buildSections(list, groups, '', '')
    expect(s.map((x) => x.key)).toEqual(['favorites', 'group:g1', 'group:g2', 'ungrouped'])
    expect(s[1]!.servers.map((x) => x.id)).toEqual(['a', 'b'])
    expect(s[3]!.servers.map((x) => x.id)).toEqual(['d', 'e']) // a dangling group id counts as ungrouped
  })

  it('filters by words in any field, tag and group name', () => {
    expect(matches(list[0]!, 'web nginx')).toBe(true)
    expect(matches(list[0]!, 'pg')).toBe(false)
    expect(matches(list[2]!, 'stage', 'Stage')).toBe(true)
    const byTag = buildSections(list, groups, '', 'PG')
    expect(byTag.flatMap((x) => x.servers.map((y) => y.id))).toEqual(['b'])
    expect(buildSections(list, groups, 'zzz', '')).toEqual([])
  })

  it('collects tags once, ignoring case', () => {
    expect(allTags([srv('a', 'A', { tags: ['Web', 'db'] }), srv('b', 'B', { tags: ['web'] })])).toEqual(['db', 'Web'])
  })
})