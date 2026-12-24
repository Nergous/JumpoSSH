import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Overview, ServerView } from '../types'

const servers = vi.fn<() => Promise<Overview>>()

vi.mock('../api', () => ({
  api: { servers: () => servers(), setFavorite: vi.fn() },
  errorText: (e: unknown) => String(e instanceof Error ? e.message : e),
}))

import { useServers } from './useServers'

const view = (id: string): ServerView => ({
  id, name: id, host: 'h', user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false,
})

const overview = (ids: string[], extra: Partial<Overview> = {}): Overview => ({
  dir: '/cfg',
  error: '',
  version: '1',
  storage: 'system',
  storageReason: '',
  storageError: '',
  servers: ids.map(view),
  groups: [],
  routes: [],
  tagColors: {},
  settings: { defaultRoute: '', autoReconnect: false, updateUrl: '', defaultUpdateUrl: '', checkUpdates: true, editor: '' },
  ...extra,
})

describe('useServers.load', () => {
  const s = useServers()
  beforeEach(() => {
    servers.mockReset()
    s.error.value = ''
  })

  it('fills the lists and the storage details', async () => {
    servers.mockResolvedValueOnce(overview(['a', 'b'], { storage: 'file', storageReason: 'unavailable', storageError: 'no dbus' }))
    expect(await s.load()).toBe(true)
    expect(s.servers.value.map((x) => x.id)).toEqual(['a', 'b'])
    expect([s.storage.value, s.storageReason.value, s.storageError.value]).toEqual(['file', 'unavailable', 'no dbus'])
    expect(s.loaded.value).toBe(true)
  })

  it('keeps the previous lists when a load fails and shows the error', async () => {
    servers.mockResolvedValueOnce(overview(['a']))
    await s.load()
    servers.mockRejectedValueOnce(new Error('bridge down'))
    expect(await s.load()).toBe(false)
    expect(s.servers.value.map((x) => x.id)).toEqual(['a'])
    expect(s.error.value).toBe('bridge down')
  })

  it('drops a stale answer that arrives after a newer load', async () => {
    let releaseOld: (o: Overview) => void = () => {}
    servers.mockImplementationOnce(() => new Promise<Overview>((r) => (releaseOld = r)))
    servers.mockResolvedValueOnce(overview(['new']))
    const old = s.load()
    expect(await s.load()).toBe(true)
    releaseOld(overview(['old']))
    expect(await old).toBe(false)
    expect(s.servers.value.map((x) => x.id)).toEqual(['new'])
  })

  it('a stale failure does not overwrite the state either', async () => {
    let failOld: (e: Error) => void = () => {}
    servers.mockImplementationOnce(() => new Promise<Overview>((_, rej) => (failOld = rej)))
    servers.mockResolvedValueOnce(overview(['x']))
    const old = s.load()
    await s.load()
    failOld(new Error('late'))
    await old
    expect(s.error.value).toBe('')
  })
})
