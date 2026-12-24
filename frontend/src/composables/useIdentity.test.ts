import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Overview, ServerView } from '../types'

const mocks = vi.hoisted(() => ({ servers: vi.fn() }))
vi.mock('../api', () => ({ api: { servers: mocks.servers }, errorText: (e: unknown) => String(e) }))

import { TINT_KEY, useIdentity } from './useIdentity'
import { useServers } from './useServers'

const srv = (id: string, color = '', production = false): ServerView => ({
  id, name: id, host: 'h', user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color, production,
})

async function saved(...servers: ServerView[]) {
  mocks.servers.mockResolvedValue({
    dir: '', error: '', version: '1', storage: 'system', storageReason: '', storageError: '', servers, groups: [], routes: [], tagColors: {},
    settings: { defaultRoute: '', autoReconnect: false, updateUrl: '', defaultUpdateUrl: '', checkUpdates: true, editor: '' },
  } satisfies Overview)
  await useServers().load()
}

describe('useIdentity', () => {
  const id = useIdentity()

  beforeEach(() => localStorage.clear())

  it('marks an open pane as the list says now: a colour changed later shows without reopening the tab', async () => {
    const opened = srv('db', 'red')
    await saved(srv('db', 'red'))
    expect(id.colorOf(opened)).toBe('var(--host-red)')
    await saved(srv('db', 'green', true))
    expect(id.colorOf(opened)).toBe('var(--host-green)')
    expect(id.identity(opened).production).toBe(true)
    await saved(srv('db'))
    expect(id.colorOf(opened)).toBeUndefined()
  })

  it('makes the stripe of a tab from the colours of its panes', async () => {
    await saved(srv('a', 'red'), srv('b', 'blue'), srv('c'))
    expect(id.stripeOf([srv('c')])).toBeUndefined()
    expect(id.stripeOf([srv('a'), srv('c'), srv('a')])).toBe('var(--host-red)')
    expect(id.stripeOf([srv('a'), srv('b')])).toContain('linear-gradient')
  })

  it('names the production servers of a tab once each', async () => {
    await saved(srv('a', '', true), srv('b'), srv('c', 'red', true))
    expect(id.productionOf([srv('a'), srv('b'), srv('a'), srv('c')]).map((s) => s.id)).toEqual(['a', 'c'])
    expect(id.productionOf([srv('b')])).toEqual([])
  })

  it('the terminal tint is off until switched on, and the choice is kept', () => {
    expect(id.tint.value).toBe(false)
    id.setTint(true)
    expect(id.tint.value).toBe(true)
    expect(localStorage.getItem(TINT_KEY)).toBe('1')
    id.setTint(false)
    expect(localStorage.getItem(TINT_KEY)).toBe('0')
  })
})