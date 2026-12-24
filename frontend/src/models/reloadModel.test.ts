import { describe, expect, it } from 'vitest'
import { describeReload, diffLists, firstNames, isUnchanged, type ListSnapshot } from './reloadModel'
import type { ServerView } from '../types'

const srv = (id: string, extra: Partial<ServerView> = {}): ServerView => ({
  id, name: id, host: `${id}.example.com`, user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false, ...extra,
})
const snap = (servers: ServerView[], extra: Partial<ListSnapshot> = {}): ListSnapshot => ({ servers, groups: [], routes: [], ...extra })

describe('diffLists', () => {
  it('sees no change in identical lists', () => {
    const d = diffLists(snap([srv('a'), srv('b')]), snap([srv('a'), srv('b')]))
    expect(isUnchanged(d)).toBe(true)
  })
  it('does not care about the order', () => {
    expect(isUnchanged(diffLists(snap([srv('a'), srv('b')]), snap([srv('b'), srv('a')])))).toBe(true)
  })
  it('reports added, removed and changed servers by name', () => {
    const d = diffLists(
      snap([srv('a'), srv('b'), srv('c')]),
      snap([srv('a', { host: 'new.example.com' }), srv('c', { tags: ['x'] }), srv('d')]),
    )
    expect(d.added).toEqual(['d'])
    expect(d.removed).toEqual(['b'])
    expect(d.changed).toEqual(['a', 'c'])
    expect(isUnchanged(d)).toBe(false)
  })
  it('notices favorites, groups and routes', () => {
    expect(diffLists(snap([srv('a')]), snap([srv('a', { favorite: true })])).changed).toEqual(['a'])
    expect(diffLists(snap([srv('a')]), snap([srv('a', { color: 'red' })])).changed).toEqual(['a'])
    expect(diffLists(snap([srv('a')]), snap([srv('a', { production: true })])).changed).toEqual(['a'])
    const g = diffLists(snap([]), snap([], { groups: [{ id: 'g', name: 'G', route: '', color: '', production: false }] }))
    expect(g.groups).toBe(true)
    expect(isUnchanged(g)).toBe(false)
    const r = diffLists(snap([]), snap([], { routes: [{ id: 'r', name: 'R', hops: [] }] }))
    expect(r.routes).toBe(true)
  })
})

describe('firstNames', () => {
  it('shows the first names and counts the rest', () => {
    expect(firstNames(['a', 'b'])).toEqual({ shown: 'a, b', more: 0 })
    expect(firstNames(['a', 'b', 'c', 'd', 'e'])).toEqual({ shown: 'a, b, c', more: 2 })
  })
})

describe('describeReload', () => {
  // The fake translator prints the key and the parameters, so the test sees exactly what is passed.
  const t = (key: string, p: Record<string, unknown> = {}) => `${key}:${Object.values(p).join('|')}`

  it('says nothing changed, with the number of servers', () => {
    const d = diffLists(snap([srv('a')]), snap([srv('a')]))
    expect(describeReload(d, 1, t)).toBe('extra.reload.fresh:1')
  })
  it('lists what changed and shortens long lists', () => {
    const before = snap([srv('x')])
    const after = snap([srv('a'), srv('b'), srv('c'), srv('d'), srv('e')], { groups: [{ id: 'g', name: 'G', route: '', color: '', production: false }] })
    const msg = describeReload(diffLists(before, after), 5, t)
    expect(msg).toBe('extra.reload.updated:extra.reload.added:a, b, c +2; extra.reload.removed:x; extra.reload.groups:')
  })
})