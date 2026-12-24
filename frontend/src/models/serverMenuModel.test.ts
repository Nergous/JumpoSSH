import { describe, expect, it, vi } from 'vitest'
import type { MenuEntry } from './menuModel'
import { addressOf, buildAddMenu, buildServerMenu, hasTag, toggledTags, type ServerMenuCtx } from './serverMenuModel'
import type { ServerView } from '../types'

const srv = (extra: Partial<ServerView> = {}): ServerView => ({
  id: 's1', name: 'web-01', host: 'web.example.com', user: 'deploy', port: 22, hasPassword: false, group: '', tags: ['web'], favorite: false, routeName: '', ...extra,
})

function setup(s = srv()) {
  const calls: string[] = []
  let shown: MenuEntry[] | null = null
  const ctx: ServerMenuCtx = {
    t: (k) => k,
    groups: [{ id: 'g1', name: 'Prod', route: '' }, { id: 'g2', name: 'Stage', route: '' }],
    allTags: ['db', 'web'],
    connect: () => calls.push('connect'),
    openInPane: () => calls.push('pane'),
    toggleFavorite: () => calls.push('favorite'),
    setGroup: (_s, g) => calls.push(`group:${g}`),
    toggleTag: (_s, tag) => calls.push(`tag:${tag}`),
    newTag: () => calls.push('newTag'),
    copyAddress: () => calls.push('copy'),
    edit: () => calls.push('edit'),
    remove: () => calls.push('remove'),
    drill: (e) => { shown = e },
  }
  const main = buildServerMenu(s, ctx)
  const find = (list: MenuEntry[], id: string) => list.find((x) => x.id === id)!
  return { ctx, main, calls, find, shown: () => shown! }
}

describe('server menu', () => {
  it('offers the actions in order and marks delete as dangerous', () => {
    const { main } = setup()
    expect(main.filter((e) => !e.separator).map((e) => e.id)).toEqual(['connect', 'pane', 'favorite', 'group', 'tags', 'copy', 'edit', 'delete'])
    expect(main.find((e) => e.id === 'delete')?.danger).toBe(true)
    expect(main[main.length - 1]!.id).toBe('delete') // the dangerous entry is last, apart from the others
  })

  it('runs the simple actions', () => {
    const { main, find, calls } = setup()
    for (const id of ['connect', 'pane', 'favorite', 'copy', 'edit', 'delete']) find(main, id).run!()
    expect(calls).toEqual(['connect', 'pane', 'favorite', 'copy', 'edit', 'remove'])
  })

  it('says "remove from favorites" for a favorite', () => {
    const { main, find } = setup(srv({ favorite: true }))
    expect(find(main, 'favorite').label).toBe('sidebar.unfavorite')
  })

  it('the group entry opens a list with the current group checked, "no group" first', () => {
    const { main, find, shown, calls } = setup(srv({ group: 'g2' }))
    expect(find(main, 'group').keepOpen).toBe(true)
    find(main, 'group').run!()
    const list = shown()
    expect(list[0]!.id).toBe('back')
    expect(list.filter((e) => e.checked).map((e) => e.id)).toEqual(['group-g2'])
    find(list, 'group-g1').run!()
    find(list, 'group-none').run!()
    expect(calls).toEqual(['group:g1', 'group:'])
  })

  it('says so when there are no groups yet', () => {
    const { ctx, find } = setup()
    let list: MenuEntry[] = []
    const menu = buildServerMenu(srv(), { ...ctx, groups: [], drill: (e) => { list = e } })
    find(menu, 'group').run!()
    expect(list.map((e) => e.id)).toEqual(['back', 's-back', 'group-none', 'group-hint'])
    expect(find(list, 'group-hint').disabled).toBe(true)
  })

  it('the tag entry lists every tag (the server\'s ones checked) and offers a new one', () => {
    const { main, find, shown, calls } = setup(srv({ tags: ['Web'] }))
    find(main, 'tags').run!()
    const list = shown()
    expect(list.filter((e) => e.checked).map((e) => e.id)).toEqual(['tag-web']) // case-insensitive match
    find(list, 'tag-db').run!()
    find(list, 'tag-new').run!()
    expect(calls).toEqual(['tag:db', 'newTag'])
  })

  it('"back" returns to the main list', () => {
    const { main, find, shown } = setup()
    find(main, 'tags').run!()
    find(shown(), 'back').run!()
    expect(shown().map((e) => e.id)).toEqual(main.map((e) => e.id))
  })
})

describe('tag helpers', () => {
  it('toggledTags adds and removes ignoring case', () => {
    expect(toggledTags(srv({ tags: ['web'] }), 'db')).toEqual(['web', 'db'])
    expect(toggledTags(srv({ tags: ['Web', 'db'] }), 'web')).toEqual(['db'])
    expect(hasTag(srv({ tags: ['Web'] }), 'WEB')).toBe(true)
    expect(hasTag(srv({ tags: [] }), 'web')).toBe(false)
  })
  it('addressOf', () => {
    expect(addressOf(srv({ port: 2222 }))).toBe('deploy@web.example.com:2222')
  })
})

describe('add menu', () => {
  it('has a server and a route entry', () => {
    const server = vi.fn()
    const route = vi.fn()
    const m = buildAddMenu((k) => k, { server, route })
    expect(m.map((e) => e.id)).toEqual(['add-server', 'add-route'])
    m[0]!.run!()
    m[1]!.run!()
    expect(server).toHaveBeenCalledOnce()
    expect(route).toHaveBeenCalledOnce()
  })
})
