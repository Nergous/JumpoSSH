import { describe, expect, it } from 'vitest'
import {
  applyRevealed,
  canReveal,
  clearPassword,
  editPassword,
  effectiveColor,
  fromDTO,
  groupHasIssues,
  issueCounts,
  moveItem,
  newGroup,
  newHop,
  newRoute,
  newServer,
  parsePort,
  parseTags,
  passwordView,
  removeGroup,
  removeItem,
  removeRoute,
  routeHasIssues,
  routeUsage,
  serverIssues,
  setTagColor,
  snapshot,
  tagsInUse,
  toConfig,
  undoClearPassword,
} from './editorModel'
import type { EditableConfig, EndpointDTO, ServerDTO } from '../types'

const endpoint = (over: Partial<EndpointDTO> = {}): EndpointDTO => ({
  id: 'e1',
  host: 'h',
  user: 'u',
  port: 22,
  auth: '',
  keyPath: '',
  hasPassword: false,
  password: '',
  passwordAction: 'keep',
  ...over,
})

const server = (over: Partial<ServerDTO> = {}): ServerDTO => ({
  ...endpoint({ id: 's1', host: 'web.example.com', user: 'admin' }),
  name: 'Web',
  group: '',
  tags: [],
  favorite: false,
  route: '',
  color: '',
  production: false,
  noMonitor: false, tunnels: [],
  ...over,
})

const config = (): EditableConfig => ({
  servers: [
    server({ id: 's1', route: 'r1', group: 'g1', hasPassword: true }),
    server({ id: 's2', name: 'DB', route: 'direct', group: 'g1' }),
    server({ id: 's3', name: 'Cache', route: 'r2' }),
  ],
  groups: [
    { id: 'g1', name: 'Prod', route: 'r1', color: '', production: false },
    { id: 'g2', name: 'Dev', route: '', color: '', production: false },
  ],
  routes: [
    { id: 'r1', name: 'Bastion', hops: [endpoint({ id: 'h1', hasPassword: true })] },
    { id: 'r2', name: 'Other', hops: [] },
  ],
  defaultRoute: 'r1',
  tagColors: {},
  revision: 'rev1',
})

describe('parseTags', () => {
  it('trims, drops empties and case-insensitive duplicates', () => {
    expect(parseTags(' web, DB,, web , Db ,  ,cache')).toEqual(['web', 'DB', 'cache'])
  })
  it('handles empty text', () => {
    expect(parseTags('')).toEqual([])
    expect(parseTags(' , ,')).toEqual([])
  })
})

describe('parsePort', () => {
  it('accepts plain numbers only', () => {
    expect(parsePort(' 2222 ')).toBe(2222)
    expect(parsePort('')).toBe(0)
    expect(parsePort('22a')).toBe(0)
    expect(parsePort('-1')).toBe(0)
  })
})

describe('fromDTO / toConfig', () => {
  it('round-trips without sending passwords or UI-only fields', () => {
    const cfg = config()
    const out = toConfig(fromDTO(cfg))
    expect(out).toEqual(cfg)
    for (const s of out.servers) {
      expect(Object.keys(s).sort()).toEqual(
        ['auth', 'color', 'favorite', 'group', 'hasPassword', 'host', 'id', 'keyPath', 'name', 'noMonitor', 'password', 'passwordAction', 'port', 'production', 'route', 'tags', 'tunnels', 'user'].sort(),
      )
    }
    expect(Object.keys(out.routes[0]!.hops[0]!)).not.toContain('show')
    expect(Object.keys(out.routes[0]!.hops[0]!)).not.toContain('key')
  })

  it('keeps the revision of the loaded list and sends it back unchanged', () => {
    const state = fromDTO({ ...config(), revision: 'abc123' })
    expect(state.revision).toBe('abc123')
    expect(toConfig(state).revision).toBe('abc123')
  })

  it('tolerates null lists from Go', () => {
    const state = fromDTO({ servers: null, groups: null, routes: null, defaultRoute: '', tagColors: {}, revision: '' } as unknown as EditableConfig)
    expect(state.servers).toEqual([])
    expect(state.groups).toEqual([])
    expect(state.routes).toEqual([])
  })

  it('turns tags into text and back, and trims fields', () => {
    const state = fromDTO({ ...config(), servers: [server({ tags: ['a', 'b'] })] })
    expect(state.servers[0]!.tags).toBe('a, b')
    state.servers[0]!.tags = 'x, X, y'
    state.servers[0]!.name = '  Web  '
    const dto = toConfig(state).servers[0]!
    expect(dto.tags).toEqual(['x', 'y'])
    expect(dto.name).toBe('Web')
  })

  it('sends an invalid port as 0 and the key path only for key auth', () => {
    const state = fromDTO({ ...config(), servers: [server({ auth: 'key', keyPath: ' ~/.ssh/id ' })] })
    state.servers[0]!.port = 'abc'
    let dto = toConfig(state).servers[0]!
    expect(dto.port).toBe(0)
    expect(dto.keyPath).toBe('~/.ssh/id')
    state.servers[0]!.auth = 'password'
    dto = toConfig(state).servers[0]!
    expect(dto.keyPath).toBe('')
  })

  it('keeps new rows with an empty ID and gives groups and routes an ID', () => {
    expect(newServer().id).toBe('')
    expect(newHop().id).toBe('')
    expect(newServer().port).toBe('22')
    expect(newGroup().id).not.toBe('')
    expect(newRoute().id).not.toBe('')
    expect(newRoute().id).not.toBe(newRoute().id)
  })
})

describe('passwords', () => {
  const saved = () => fromDTO({ ...config(), servers: [server({ hasPassword: true })] }).servers[0]!

  it('starts as saved/keep with an empty field', () => {
    const r = saved()
    expect(passwordView(r)).toBe('saved')
    expect(r.password).toBe('')
    expect(canReveal(r)).toBe(true)
    expect(toConfig({ servers: [r], groups: [], routes: [], defaultRoute: '', tagColors: {}, revision: '' }).servers[0]!.passwordAction).toBe('keep')
  })

  it('reveal keeps the action and does not change the saved data', () => {
    const r = saved()
    const state = { servers: [r], groups: [], routes: [], defaultRoute: '', tagColors: {}, revision: '' }
    const before = snapshot(state)
    applyRevealed(r, 'secret')
    expect(r.password).toBe('secret')
    expect(r.passwordAction).toBe('keep')
    expect(canReveal(r)).toBe(false)
    expect(snapshot(state)).toBe(before)
    expect(toConfig(state).servers[0]!.password).toBe('')
  })

  it('editing sets, emptying goes back to keep', () => {
    const r = saved()
    editPassword(r, 'new')
    expect(r.passwordAction).toBe('set')
    const dto = toConfig({ servers: [r], groups: [], routes: [], defaultRoute: '', tagColors: {}, revision: '' }).servers[0]!
    expect(dto.password).toBe('new')
    expect(dto.passwordAction).toBe('set')
    editPassword(r, '')
    expect(r.passwordAction).toBe('keep')
  })

  it('clear and undo', () => {
    const r = saved()
    editPassword(r, 'typed')
    clearPassword(r)
    expect(passwordView(r)).toBe('removing')
    const dto = toConfig({ servers: [r], groups: [], routes: [], defaultRoute: '', tagColors: {}, revision: '' }).servers[0]!
    expect(dto.passwordAction).toBe('clear')
    expect(dto.password).toBe('')
    undoClearPassword(r)
    expect(passwordView(r)).toBe('saved')
  })

  it('a new row: typed password is set, empty means none', () => {
    const r = newServer()
    const state = { servers: [r], groups: [], routes: [], defaultRoute: '', tagColors: {}, revision: '' }
    expect(passwordView(r)).toBe('none')
    expect(canReveal(r)).toBe(false)
    expect(toConfig(state).servers[0]!.passwordAction).toBe('keep')
    editPassword(r, 'pw')
    expect(toConfig(state).servers[0]!).toMatchObject({ passwordAction: 'set', password: 'pw' })
  })
})

describe('list editing', () => {
  it('moves items within bounds', () => {
    const l = [1, 2, 3]
    expect(moveItem(l, 0, -1)).toBe(0)
    expect(moveItem(l, 0, 1)).toBe(1)
    expect(l).toEqual([2, 1, 3])
    expect(moveItem(l, 2, 1)).toBe(2)
    expect(l).toEqual([2, 1, 3])
  })

  it('removes and returns the index to select', () => {
    const l = ['a', 'b', 'c']
    expect(removeItem(l, 2)).toBe(1)
    expect(removeItem(l, 0)).toBe(0)
    expect(removeItem(l, 0)).toBe(-1)
    expect(l).toEqual([])
  })
})

describe('reference cleanup', () => {
  it('removing a route resets servers, groups and the default route', () => {
    const s = fromDTO(config())
    removeRoute(s, 'r1')
    expect(s.routes.map((r) => r.id)).toEqual(['r2'])
    expect(s.servers.map((x) => x.route)).toEqual(['', 'direct', 'r2'])
    expect(s.groups.map((g) => g.route)).toEqual(['', ''])
    expect(s.defaultRoute).toBe('')
  })

  it('removing a group ungroups its servers', () => {
    const s = fromDTO(config())
    removeGroup(s, 'g1')
    expect(s.groups.map((g) => g.id)).toEqual(['g2'])
    expect(s.servers.map((x) => x.group)).toEqual(['', '', ''])
  })

  it('counts route usage', () => {
    const s = fromDTO(config())
    expect(routeUsage(s, 'r1')).toEqual({ servers: 1, groups: 1, isDefault: true, total: 3 })
    expect(routeUsage(s, 'r2')).toEqual({ servers: 1, groups: 0, isDefault: false, total: 1 })
    expect(routeUsage(s, 'none').total).toBe(0)
  })
})

describe('client-side hints', () => {
  it('flags empty name/host/user and bad ports', () => {
    const r = newServer()
    expect(serverIssues(r)).toEqual(['name', 'host', 'user'])
    r.name = 'a'
    r.host = 'h'
    r.user = 'u'
    expect(serverIssues(r)).toEqual([])
    r.port = '0'
    expect(serverIssues(r)).toEqual(['port'])
    r.port = '65536'
    expect(serverIssues(r)).toEqual(['port'])
    r.port = '65535'
    expect(serverIssues(r)).toEqual([])
    r.name = '   '
    expect(serverIssues(r)).toEqual(['name'])
  })

  it('flags routes with a bad hop and groups without a name', () => {
    const route = newRoute()
    route.name = 'R'
    expect(routeHasIssues(route)).toBe(false)
    route.hops.push(newHop())
    expect(routeHasIssues(route)).toBe(true)
    expect(groupHasIssues(newGroup())).toBe(true)
  })

  it('counts items with issues', () => {
    const s = fromDTO(config())
    expect(issueCounts(s)).toEqual({ servers: 0, routes: 0, groups: 0 })
    s.servers[0]!.host = ''
    s.groups[1]!.name = ''
    expect(issueCounts(s)).toEqual({ servers: 1, routes: 0, groups: 1 })
  })
})

describe('snapshot', () => {
  it('changes only with real edits', () => {
    const s = fromDTO(config())
    const before = snapshot(s)
    expect(snapshot(fromDTO(config()))).toBe(before)
    s.servers[0]!.show = true
    expect(snapshot(s)).toBe(before)
    s.servers[0]!.name = 'Changed'
    expect(snapshot(s)).not.toBe(before)
  })
})

describe('colours and the production mark in the editor', () => {
  const marked = (): EditableConfig => ({
    ...config(),
    servers: [
      server({ id: 's1', group: 'g1', color: 'purple', production: true, tags: ['db'] }),
      server({ id: 's2', name: 'DB', group: 'g1', tags: ['DB', 'web'] }),
      server({ id: 's3', name: 'Cache', group: 'g2', tags: ['misc', 'Web', 'db'] }),
      server({ id: 's4', name: 'Plain', tags: ['misc'] }),
    ],
    groups: [
      { id: 'g1', name: 'Prod', route: 'r1', color: 'red', production: true },
      { id: 'g2', name: 'Dev', route: '', color: '', production: false },
    ],
    tagColors: { web: 'green', db: 'blue' },
  })

  it('round-trips the colours, the flags and the tag colours', () => {
    const cfg = marked()
    expect(toConfig(fromDTO(cfg))).toEqual(cfg)
  })

  it('reads a list written before colours existed', () => {
    const old = JSON.parse(JSON.stringify(config())) as Record<string, unknown>
    delete old.tagColors
    const state = fromDTO(old as unknown as EditableConfig)
    expect(state.tagColors).toEqual({})
    expect(state.servers[0]).toMatchObject({ color: '', production: false })
    expect(toConfig(state).tagColors).toEqual({})
  })

  it('new rows are unmarked', () => {
    expect(newServer()).toMatchObject({ color: '', production: false })
    expect(newGroup()).toMatchObject({ color: '', production: false })
  })

  it('lists the tags in use once, sorted, in the first spelling', () => {
    expect(tagsInUse(fromDTO(marked()))).toEqual(['db', 'misc', 'web'])
    expect(tagsInUse({ servers: [] })).toEqual([])
  })

  it('shows the colour a server will get: its own, its group\'s, then its first coloured tag', () => {
    const state = fromDTO(marked())
    expect(state.servers.map((s) => effectiveColor(state, s))).toEqual(['purple', 'red', 'green', ''])
    // Typing a tag in another case still finds its colour.
    state.servers[3]!.tags = 'misc, WEB'
    expect(effectiveColor(state, state.servers[3]!)).toBe('green')
  })

  it('a tag colour is stored under the lower-case tag and removed with an empty colour', () => {
    const state = fromDTO(marked())
    setTagColor(state, ' Misc ', 'pink')
    expect(state.tagColors).toEqual({ web: 'green', db: 'blue', misc: 'pink' })
    setTagColor(state, 'WEB', '')
    expect(state.tagColors).toEqual({ db: 'blue', misc: 'pink' })
  })

  it('a changed colour makes the editor dirty, the order of tag colours does not', () => {
    const state = fromDTO(marked())
    const before = snapshot(state)
    setTagColor(state, 'web', '')
    setTagColor(state, 'web', 'green') // the same content, added in another order
    expect(snapshot(state)).toBe(before)
    state.groups[1]!.production = true
    expect(snapshot(state)).not.toBe(before)
  })
})