import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({ closeTab: vi.fn(), closePane: vi.fn(), running: vi.fn((_sids: string[]) => [] as unknown[]) }))

vi.mock('./useSessions', () => ({ useSessions: () => ({ closeTab: mocks.closeTab, closePane: mocks.closePane }) }))
vi.mock('./useTransfers', () => ({ useTransfers: () => ({ runningFor: mocks.running }) }))
// The saved list says which servers are production ones; here a server is one when its name says so.
vi.mock('./useIdentity', () => ({ useIdentity: () => ({ identity: (s: { name: string }) => ({ color: '', production: s.name.startsWith('prod') }) }) }))

import type { Pane, Tab } from './useSessions'
import { CONFIRM_CLOSE_KEY, canStopAsking, closeImpact, needsConfirm, useCloseConfirm } from './useCloseConfirm'

const pane = (sid: string | null, status: Pane['status'] = 'connected', name = 'web') =>
  ({ sid, status, key: sid ?? 'k', server: { id: name, name } }) as unknown as Pane
const tab = (...panes: Pane[]) => ({ key: 't', panes }) as unknown as Tab

describe('closeImpact / needsConfirm', () => {
  it('counts only connected or connecting panes and passes every sid to the transfer lookup', () => {
    const lookup = vi.fn(() => 2)
    const impact = closeImpact([pane('a'), pane('b', 'connecting'), pane('c', 'closed'), pane(null, 'connecting')], lookup)
    expect(impact).toEqual({ sessions: 2, transfers: 2, production: [] })
    expect(lookup).toHaveBeenCalledWith(['a', 'b', 'c'])
  })

  it('names the production servers with a live connection, each once', () => {
    const isProd = (s: { name: string }) => s.name.startsWith('prod')
    const panes = [pane('a', 'connected', 'prod-db'), pane('b', 'connecting', 'prod-db'), pane('c', 'connected', 'web'), pane('d', 'closed', 'prod-old'), pane('e', 'connected', 'prod-web')]
    expect(closeImpact(panes, () => 0, isProd).production).toEqual(['prod-db', 'prod-web'])
  })

  it('transfers always ask, a live session asks unless opted out, nothing live never asks', () => {
    expect(needsConfirm({ sessions: 0, transfers: 0, production: [] }, true)).toBe(false)
    expect(needsConfirm({ sessions: 1, transfers: 0, production: [] }, true)).toBe(true)
    expect(needsConfirm({ sessions: 1, transfers: 0, production: [] }, false)).toBe(false)
    expect(needsConfirm({ sessions: 1, transfers: 1, production: [] }, false)).toBe(true)
  })

  it('a production server always asks and the question cannot be switched off over it', () => {
    const impact = { sessions: 1, transfers: 0, production: ['prod-db'] }
    expect(needsConfirm(impact, false)).toBe(true)
    expect(canStopAsking(impact)).toBe(false)
    expect(canStopAsking({ sessions: 1, transfers: 0, production: [] })).toBe(true)
    expect(canStopAsking({ sessions: 1, transfers: 1, production: [] })).toBe(false)
  })
})

describe('useCloseConfirm', () => {
  const c = useCloseConfirm()

  beforeEach(() => {
    localStorage.clear()
    c.setAsk(true)
    c.cancel()
    mocks.closeTab.mockClear()
    mocks.closePane.mockClear()
    mocks.running.mockReturnValue([])
  })

  it('closes at once when nothing is connected', () => {
    const t = tab(pane('a', 'closed'))
    c.requestCloseTab(t)
    expect(mocks.closeTab).toHaveBeenCalledWith(t)
    expect(c.request.value).toBeNull()
  })

  it('asks for a connected tab and closes only after confirmation', () => {
    const t = tab(pane('a'), pane('b'))
    c.requestCloseTab(t)
    expect(mocks.closeTab).not.toHaveBeenCalled()
    expect(c.request.value).toMatchObject({ sessions: 2, transfers: 0, pane: null })
    c.confirm(false)
    expect(mocks.closeTab).toHaveBeenCalledWith(t)
    expect(c.request.value).toBeNull()
  })

  it('cancel keeps everything open', () => {
    c.requestCloseTab(tab(pane('a')))
    c.cancel()
    expect(mocks.closeTab).not.toHaveBeenCalled()
    expect(c.request.value).toBeNull()
  })

  it('"don\'t ask again" is stored and later closes go through without a question', () => {
    c.requestCloseTab(tab(pane('a')))
    c.confirm(true)
    expect(localStorage.getItem(CONFIRM_CLOSE_KEY)).toBe('0')
    c.requestCloseTab(tab(pane('b')))
    expect(c.request.value).toBeNull()
    expect(mocks.closeTab).toHaveBeenCalledTimes(2)
  })

  it('running transfers still ask after opting out and never store the opt-out', () => {
    c.setAsk(false)
    mocks.running.mockReturnValue([{}, {}])
    c.requestCloseTab(tab(pane('a')))
    expect(c.request.value).toMatchObject({ transfers: 2 })
    c.confirm(true)
    expect(localStorage.getItem(CONFIRM_CLOSE_KEY)).toBe('0') // from setAsk(false) above, not from the checkbox
    expect(c.askBeforeClose.value).toBe(false)
    expect(mocks.closeTab).toHaveBeenCalledTimes(1)
  })

  it('a live production server asks even after opting out, and agreeing does not store an opt-out', () => {
    c.setAsk(false)
    const t = tab(pane('a', 'connected', 'prod-db'), pane('b'))
    c.requestCloseTab(t)
    expect(mocks.closeTab).not.toHaveBeenCalled()
    expect(c.request.value).toMatchObject({ sessions: 2, production: ['prod-db'] })
    c.setAsk(true)
    c.confirm(true)
    expect(c.askBeforeClose.value).toBe(true) // the checkbox is not offered, and a stray value changes nothing
    expect(mocks.closeTab).toHaveBeenCalledWith(t)
  })

  it('a production server whose connection is over closes without a question', () => {
    c.setAsk(false)
    const t = tab(pane('a', 'closed', 'prod-db'))
    c.requestCloseTab(t)
    expect(mocks.closeTab).toHaveBeenCalledWith(t)
  })

  it('closing one pane of several closes just that pane; the last pane closes the tab', () => {
    c.setAsk(false)
    const a = pane('a')
    const b = pane('b')
    const both = tab(a, b)
    c.requestClosePane(both, b)
    expect(mocks.closePane).toHaveBeenCalledWith(both, b)
    const single = tab(a)
    c.requestClosePane(single, a)
    expect(mocks.closeTab).toHaveBeenCalledWith(single)
  })
})
