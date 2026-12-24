import { describe, expect, it } from 'vitest'
import type { GroupView, ServerView } from '../types'
import { moveRow, PICKER_LIMIT, pickerRows } from './splitPicker'

const srv = (id: string, extra: Partial<ServerView> = {}): ServerView => ({
  id, name: id, host: `${id}.example.com`, user: 'ops', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false, ...extra,
})
const groups: GroupView[] = [{ id: 'g1', name: 'Production', route: '', color: '', production: false }]
const list = [srv('web', { group: 'g1' }), srv('db', { tags: ['pg'] }), srv('lab')]

describe('pickerRows', () => {
  const ids = (r: ReturnType<typeof pickerRows>) => r.rows.map((x) => `${x.kind}:${x.server.id}`)

  it('offers the server of the focused pane first, then the others in the saved order', () => {
    expect(ids(pickerRows(list, groups, '', list[1]!))).toEqual(['same:db', 'server:web', 'server:lab'])
  })

  it('searches the name, the address, the tags and the group, like the sidebar', () => {
    expect(ids(pickerRows(list, groups, 'pg', list[2]!))).toEqual(['server:db'])
    expect(ids(pickerRows(list, groups, 'production', list[2]!))).toEqual(['server:web'])
    expect(ids(pickerRows(list, groups, 'LAB', list[2]!))).toEqual(['same:lab'])
    expect(ids(pickerRows(list, groups, 'nothing', list[2]!))).toEqual([])
  })

  it('offers a quick server (not in the saved list) as the same server', () => {
    const quick = srv('quick:1', { name: 'root@10.0.0.9' })
    expect(ids(pickerRows(list, groups, '', quick))).toEqual(['same:quick:1', 'server:web', 'server:db', 'server:lab'])
    expect(ids(pickerRows(list, groups, '', null))).toEqual(['server:web', 'server:db', 'server:lab'])
  })

  it('shows a bounded list and says how many more match', () => {
    const many = Array.from({ length: PICKER_LIMIT + 7 }, (_, i) => srv(`s${i}`))
    const r = pickerRows(many, [], '', many[0]!)
    expect(r.rows).toHaveLength(PICKER_LIMIT + 1) // the same server and a full page of the others
    expect(r.hidden).toBe(6)
    expect(pickerRows(many, [], 's10', null).hidden).toBe(0)
  })
})

describe('moveRow', () => {
  it('moves by one and stops at the ends', () => {
    expect(moveRow(0, 3, 'ArrowDown')).toBe(1)
    expect(moveRow(2, 3, 'ArrowDown')).toBe(2)
    expect(moveRow(0, 3, 'ArrowUp')).toBe(0)
    expect(moveRow(1, 3, 'End')).toBe(2)
    expect(moveRow(2, 3, 'Home')).toBe(0)
    expect(moveRow(0, 0, 'ArrowDown')).toBe(-1)
  })
})