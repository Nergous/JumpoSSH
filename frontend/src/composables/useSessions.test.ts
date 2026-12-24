import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LayoutNode, Split } from '../models/paneLayout'
import type { ServerView } from '../types'

const handlers = new Map<string, (p: unknown) => void>()
const calls = {
  connect: vi.fn(async (..._a: unknown[]) => {}),
  close: vi.fn(async (..._a: unknown[]) => {}),
  write: vi.fn(async (..._a: unknown[]) => {}),
  resize: vi.fn(async (..._a: unknown[]) => {}),
  ack: vi.fn(async (..._a: unknown[]) => {}),
}

vi.mock('../api', () => ({
  api: {
    connect: (...a: unknown[]) => calls.connect(...a),
    close: (...a: unknown[]) => calls.close(...a),
    write: (...a: unknown[]) => calls.write(...a),
    resize: (...a: unknown[]) => calls.resize(...a),
    ack: (...a: unknown[]) => calls.ack(...a),
  },
  errorText: (e: unknown) => String(e instanceof Error ? e.message : e),
  onEvent: (name: string, h: (p: unknown) => void) => {
    handlers.set(name, h)
    return () => handlers.delete(name)
  },
}))

class FakeTerm {
  rows = 24
  cols = 80
  options: Record<string, unknown> = {}
  out: string[] = []
  disposed = false
  dataCb: (d: string) => void = () => {}
  write(d: string | Uint8Array, cb?: () => void) {
    this.out.push(typeof d === 'string' ? d : new TextDecoder().decode(d))
    cb?.()
  }
  writeln(d: string) {
    this.out.push(d + '\n')
  }
  onData(cb: (d: string) => void) {
    this.dataCb = cb
  }
  onResize() {}
  dispose() {
    this.disposed = true
  }
  focus() {}
  text() {
    return this.out.join('')
  }
}

vi.mock('../terminal/terminal', () => ({
  createTerminal: () => ({ term: new FakeTerm(), fit: { fit: () => {} } }),
  attachTerminalKeys: () => {},
}))

import { connectedSid, MAX_PANES, MAX_RETRIES, retryDelay, secondsUntil, useSessions, type Pane, type Tab } from './useSessions'
import { useServers } from './useServers'

const server = (id = 's1'): ServerView => ({
  id, name: 'Web', host: 'h.example.com', user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false,
})

const emit = (name: string, payload: unknown) => handlers.get(name)!(payload)
const fake = (p: Pane) => p.term as unknown as FakeTerm

describe('useSessions', () => {
  const s = useSessions()
  let off: () => void

  beforeEach(() => {
    vi.useFakeTimers()
    Object.values(calls).forEach((c) => c.mockClear())
    off = s.listen()
    useServers().settings.value.autoReconnect = false
  })
  afterEach(() => {
    for (const t of [...s.tabs.value]) s.closeTab(t)
    off()
    vi.useRealTimers()
  })

  it('connects by stable server id, not by list position', () => {
    s.openTab(server('abc'))
    expect(calls.connect).toHaveBeenCalledTimes(1)
    const [sid, serverId, rows, cols] = calls.connect.mock.calls[0]!
    expect(serverId).toBe('abc')
    expect([rows, cols]).toEqual([24, 80])
    expect(s.activePane.value?.sid).toBe(sid)
  })

  it('tracks state events and draws output, acknowledging the bytes', () => {
    s.openTab(server())
    const pane = s.activePane.value!
    const sid = pane.sid!
    emit('term:state', { id: sid, state: 'connected', message: '' })
    expect(pane.status).toBe('connected')
    expect(connectedSid(pane)).toBe(sid)

    emit('term:data', { id: sid, data: btoa('hello'), size: 5 })
    expect(fake(pane).text()).toContain('hello')
    expect(calls.ack).toHaveBeenCalledWith(sid, 5)
    emit('term:data', { id: 'unknown', data: btoa('x'), size: 1 }) // must not throw
  })

  it('sends typed input through the ordered queue', async () => {
    s.openTab(server())
    const pane = s.activePane.value!
    emit('term:state', { id: pane.sid, state: 'connected', message: '' })
    fake(pane).dataCb('ls')
    fake(pane).dataCb('\r')
    await vi.advanceTimersByTimeAsync(0)
    expect(calls.write.mock.calls.map((c) => c[1]).join('')).toBe('ls\r')
  })

  it('a closed session waits for Enter, then reconnects with a new session id', () => {
    s.openTab(server())
    const pane = s.activePane.value!
    const first = pane.sid!
    emit('term:state', { id: first, state: 'closed', message: 'bye' })
    expect(pane.ended).toBe(true)
    fake(pane).dataCb('x') // other keys are ignored
    expect(calls.connect).toHaveBeenCalledTimes(1)
    fake(pane).dataCb('\r')
    expect(calls.connect).toHaveBeenCalledTimes(2)
    expect(pane.sid).not.toBe(first)
    emit('term:state', { id: first, state: 'closed', message: '' }) // stale event of the old session
    expect(pane.ended).toBe(false)
  })

  it('without auto-reconnect a lost connection just ends', () => {
    s.openTab(server())
    const pane = s.activePane.value!
    emit('term:state', { id: pane.sid, state: 'lost', message: '' })
    expect(pane.ended).toBe(true)
    vi.advanceTimersByTime(60_000)
    expect(calls.connect).toHaveBeenCalledTimes(1)
  })

  it('with auto-reconnect it retries with growing pauses and gives up', () => {
    useServers().settings.value.autoReconnect = true
    s.openTab(server())
    const pane = s.activePane.value!
    emit('term:state', { id: pane.sid, state: 'lost', message: '' })
    expect(calls.connect).toHaveBeenCalledTimes(1)
    vi.advanceTimersByTime(1999)
    expect(calls.connect).toHaveBeenCalledTimes(1)
    vi.advanceTimersByTime(1)
    expect(calls.connect).toHaveBeenCalledTimes(2)

    // The retry fails again: next pause is longer.
    emit('term:state', { id: pane.sid, state: 'failed', message: 'net down' })
    vi.advanceTimersByTime(3999)
    expect(calls.connect).toHaveBeenCalledTimes(2)
    vi.advanceTimersByTime(1)
    expect(calls.connect).toHaveBeenCalledTimes(3)

    // A successful connection resets the counter.
    emit('term:state', { id: pane.sid, state: 'connected', message: '' })
    expect(pane.attempts).toBe(0)

    // Keep failing until it gives up.
    emit('term:state', { id: pane.sid, state: 'lost', message: '' })
    for (let i = 0; i < MAX_RETRIES + 2; i++) {
      vi.advanceTimersByTime(31_000)
      emit('term:state', { id: pane.sid, state: 'failed', message: 'x' })
    }
    const total = calls.connect.mock.calls.length
    vi.advanceTimersByTime(120_000)
    expect(calls.connect.mock.calls.length).toBe(total)
    expect(pane.ended).toBe(true)
  })

  it('Enter during the wait reconnects at once and cancels the timer', () => {
    useServers().settings.value.autoReconnect = true
    s.openTab(server())
    const pane = s.activePane.value!
    emit('term:state', { id: pane.sid, state: 'lost', message: '' })
    fake(pane).dataCb('\r')
    expect(calls.connect).toHaveBeenCalledTimes(2)
    vi.advanceTimersByTime(60_000)
    expect(calls.connect).toHaveBeenCalledTimes(2) // the pending timer was cancelled
  })

  it('a failed first connection is not retried automatically', () => {
    useServers().settings.value.autoReconnect = true
    s.openTab(server())
    emit('term:state', { id: s.activePane.value!.sid, state: 'failed', message: 'auth' })
    vi.advanceTimersByTime(60_000)
    expect(calls.connect).toHaveBeenCalledTimes(1)
  })

  describe('failure kinds and the retry policy', () => {
    /** Opens a pane whose first attempt was lost, so the next attempt is an automatic one. */
    function autoAttempt() {
      useServers().settings.value.autoReconnect = true
      s.openTab(server())
      const pane = s.activePane.value!
      emit('term:state', { id: pane.sid, state: 'lost', message: '' })
      vi.advanceTimersByTime(2000)
      expect(calls.connect).toHaveBeenCalledTimes(2)
      expect(pane.auto).toBe(true)
      return pane
    }

    it('tells Go whether an attempt is automatic', () => {
      const pane = autoAttempt()
      expect(calls.connect.mock.calls[0]![4]).toBe(false)
      expect(calls.connect.mock.calls[1]![4]).toBe(true)
      emit('term:state', { id: pane.sid, state: 'connected', message: '' })
      emit('term:state', { id: pane.sid, state: 'closed', message: '' })
      fake(pane).dataCb('\r')
      expect(calls.connect.mock.calls[2]![4]).toBe(false)
    })

    it.each(['network', 'timeout'])('an automatic attempt that failed with "%s" is tried again', (kind) => {
      const pane = autoAttempt()
      emit('term:state', { id: pane.sid, state: 'failed', message: 'down', kind })
      expect(pane.failure?.kind).toBe(kind)
      vi.advanceTimersByTime(4000)
      expect(calls.connect).toHaveBeenCalledTimes(3)
      expect(calls.connect.mock.calls[2]![4]).toBe(true)
    })

    it('an automatic attempt without a failure kind (the call itself rejected) is tried again', async () => {
      useServers().settings.value.autoReconnect = true
      s.openTab(server())
      const pane = s.activePane.value!
      emit('term:state', { id: pane.sid, state: 'lost', message: '' })
      calls.connect.mockRejectedValueOnce(new Error('bridge down'))
      vi.advanceTimersByTime(2000)
      await vi.advanceTimersByTimeAsync(0)
      expect(pane.failure?.kind).toBe('other')
      vi.advanceTimersByTime(4000)
      expect(calls.connect).toHaveBeenCalledTimes(3)
    })

    it.each(['auth', 'hostkey_changed', 'hostkey_rejected', 'interactive', 'other'])(
      'an automatic attempt that failed with "%s" ends the pane; Enter then reconnects as a manual attempt',
      (kind) => {
        const pane = autoAttempt()
        emit('term:state', { id: pane.sid, state: 'failed', message: `why-${kind}`, kind, hop: 'u@h:22' })
        expect(pane.ended).toBe(true)
        expect(pane.auto).toBe(false)
        expect(pane.retryAt).toBeNull()
        expect(pane.failure).toMatchObject({ kind, hop: 'u@h:22', message: `why-${kind}` })
        expect(fake(pane).text()).toContain(`why-${kind}`)
        vi.advanceTimersByTime(120_000)
        expect(calls.connect).toHaveBeenCalledTimes(2) // no further automatic attempt
        fake(pane).dataCb('\r')
        expect(calls.connect).toHaveBeenCalledTimes(3)
        expect(calls.connect.mock.calls[2]![4]).toBe(false)
        expect(pane.failure).toBeNull() // cleared by the new attempt
      },
    )

    it('a manual failure never retries and keeps the host key details', () => {
      useServers().settings.value.autoReconnect = true
      s.openTab(server())
      const pane = s.activePane.value!
      emit('term:state', {
        id: pane.sid, state: 'failed', message: 'key changed', kind: 'hostkey_changed',
        hostname: '[h.example.com]:2222', fingerprint: 'SHA256:new', oldFingerprints: 'SHA256:a, SHA256:b', knownHosts: '/k/known_hosts',
      })
      vi.advanceTimersByTime(120_000)
      expect(calls.connect).toHaveBeenCalledTimes(1)
      expect(pane.failure).toEqual({
        kind: 'hostkey_changed', hop: '', message: 'key changed', hostname: '[h.example.com]:2222',
        fingerprint: 'SHA256:new', oldFingerprints: ['SHA256:a', 'SHA256:b'], knownHosts: '/k/known_hosts',
      })
    })

    it('a lost connection still retries, and a successful connection clears the failure', () => {
      const pane = autoAttempt()
      emit('term:state', { id: pane.sid, state: 'failed', message: 'x', kind: 'network' })
      vi.advanceTimersByTime(4000)
      emit('term:state', { id: pane.sid, state: 'connected', message: '' })
      expect(pane.failure).toBeNull()
      emit('term:state', { id: pane.sid, state: 'lost', message: '' })
      vi.advanceTimersByTime(2000)
      expect(calls.connect).toHaveBeenCalledTimes(4)
    })
  })

  it('a quick server is not "deleted": it is not in the saved list but still connects', async () => {
    const sv = useServers()
    sv.servers.value = [server('keep')]
    sv.loaded.value = true
    s.openTab({ ...server('quick:u@h:22'), name: 'u@h' })
    const pane = s.activePane.value!
    expect(calls.connect).toHaveBeenCalledTimes(1)
    expect(calls.connect.mock.calls[0]![1]).toBe('quick:u@h:22')
    emit('term:state', { id: pane.sid, state: 'closed', message: '' })
    sv.servers.value = [server('keep'), server('other')] // the list reloads: the quick pane stays as it is
    await vi.advanceTimersByTimeAsync(0)
    expect(pane.server.id).toBe('quick:u@h:22')
    fake(pane).dataCb('\r')
    expect(calls.connect).toHaveBeenCalledTimes(2)
    expect(fake(pane).text()).not.toContain('no longer exists')
    sv.servers.value = []
    sv.loaded.value = false
  })

  it('splits a tab up to the limit and closes panes and tabs on the Go side', () => {
    s.openTab(server('a'))
    const tab = s.active.value!
    while (tab.panes.length < MAX_PANES) expect(s.split('right')).toBe(true)
    expect(s.split('right')).toBe(false)
    expect(tab.panes).toHaveLength(MAX_PANES)

    const victim = tab.panes[1]!
    const sid = victim.sid
    s.closePane(tab, victim)
    expect(calls.close).toHaveBeenCalledWith(sid)
    expect(fake(victim).disposed).toBe(true)
    expect(tab.panes).toHaveLength(MAX_PANES - 1)

    const rest = tab.panes.map((p) => p.sid)
    s.closeTab(tab)
    for (const r of rest) expect(calls.close).toHaveBeenCalledWith(r)
    expect(s.tabs.value).toHaveLength(0)
    expect(s.activeKey.value).toBeNull()
  })

  /** The servers of a tab as they lie: "a|b" is a row, "a/b" a column. */
  const shape = (tab: Tab): string => {
    const name = (key: string) => tab.panes.find((p) => p.key === key)!.server.id
    const draw = (n: LayoutNode): string => ('pane' in n ? name(n.pane) : `(${n.children.map(draw).join(n.direction === 'row' ? '|' : '/')})`)
    return draw(tab.layout)
  }
  /** A new tab with these servers side by side. */
  const open = (...ids: string[]): Tab => {
    s.openTab(server(ids[0]))
    for (const id of ids.slice(1)) s.split('right', server(id))
    return s.active.value!
  }

  it('opens another server on any side of a pane, also in a tab that is split the other way', () => {
    const tab = open('a')
    const a = tab.panes[0]!
    expect(s.insertPane(tab, a.key, 'top', server('b'))).toBe(true)
    expect(shape(tab)).toBe('(b/a)')
    expect(tab.panes.map((p) => p.server.id)).toEqual(['b', 'a']) // in the order of the layout
    expect(tab.activePane).toBe(tab.panes[0]!.key) // the new pane gets the focus
    expect(calls.connect.mock.calls.at(-1)!.slice(0, 2)).toEqual([tab.panes[0]!.sid, 'b'])
    expect(s.insertPane(tab, a.key, 'right', server('c'))).toBe(true)
    expect(shape(tab)).toBe('(b/(a|c))')
    const before = calls.connect.mock.calls.length
    expect(s.insertPane(tab, 'gone', 'left', server('d'))).toBe(false)
    expect(s.insertPane(tab, a.key, 'left', server('d'))).toBe(true)
    expect(s.insertPane(tab, a.key, 'left', server('e'))).toBe(false) // full
    expect(calls.connect).toHaveBeenCalledTimes(before + 1)
  })

  it('moves a pane inside its tab, a full one too, without touching its connection', () => {
    const tab = open('a', 'b', 'c', 'd')
    const [a, , , d] = tab.panes
    calls.connect.mockClear()
    expect(s.movePane(tab, d!, tab, a!.key, 'bottom')).toBe(true)
    expect(shape(tab)).toBe('((a/d)|b|c)')
    expect(tab.panes.map((p) => p.server.id)).toEqual(['a', 'd', 'b', 'c'])
    expect(tab.activePane).toBe(d!.key)
    expect(s.movePane(tab, d!, tab, d!.key, 'left')).toBe(false)
    expect(calls.connect).not.toHaveBeenCalled()
    expect(calls.close).not.toHaveBeenCalled()
  })

  it('moves a pane to another tab; its output follows, and an empty tab goes away', () => {
    const one = open('a', 'b')
    const two = open('c')
    const [a, b] = one.panes
    expect(s.movePane(one, b!, two, two.panes[0]!.key, 'left')).toBe(true)
    expect([shape(one), shape(two)]).toEqual(['a', '(b|c)'])
    expect(one.activePane).toBe(a!.key)
    emit('term:data', { id: b!.sid, data: btoa('still here'), size: 10 })
    expect(fake(b!).text()).toContain('still here')
    expect(s.movePane(one, a!, two, b!.key, 'top')).toBe(true)
    expect(shape(two)).toBe('((a/b)|c)')
    expect(s.tabs.value.map((x) => x.key)).toEqual([two.key])
    expect(s.activeKey.value).toBe(two.key)
    expect(calls.close).not.toHaveBeenCalled()
  })

  it('joins two tabs with the layout of both, unless there is no room', () => {
    const one = open('a', 'b')
    const two = open('c')
    s.split('bottom', server('d'))
    const focused = two.activePane
    expect(s.mergeTab(two, one, one.panes[1]!.key, 'right')).toBe(true)
    expect(shape(one)).toBe('(a|b|(c/d))')
    expect(one.activePane).toBe(focused)
    expect(s.tabs.value).toHaveLength(1)
    const three = open('e')
    expect(s.mergeTab(three, one, one.panes[0]!.key, 'left')).toBe(false)
    expect(s.tabs.value).toHaveLength(2)
    expect(calls.close).not.toHaveBeenCalled()
  })

  it('gives a pane a tab of its own next to the old one', () => {
    const one = open('a', 'b')
    open('c')
    const own = s.detachPane(one, one.panes[0]!)
    expect(s.tabs.value.map(shape)).toEqual(['b', 'a', 'c'])
    expect(s.activeKey.value).toBe(own.key)
    expect(s.detachPane(own, own.panes[0]!).key).toBe(own.key) // alone already
  })

  it('restores a nested layout', () => {
    const layout = { direction: 'row' as const, children: [{ pane: '0' }, { direction: 'column' as const, children: [{ pane: '1' }, { pane: '2' }], sizes: [0.3, 0.7] }], sizes: [0.6, 0.4] }
    s.restoreLayout({ version: 1, activeTab: 0, tabs: [{ panes: ['a', 'b', 'c'], direction: 'row', layout, activePane: 2, files: false }] }, [server('a'), server('b'), server('c')])
    const tab = s.active.value!
    expect(shape(tab)).toBe('(a|(b/c))')
    expect((tab.layout as Split).sizes).toEqual([0.6, 0.4])
    expect(tab.activePane).toBe(tab.panes[2]!.key)
  })
  it('ignores a connect failure that arrives after the pane reconnected', async () => {
    let fail: (e: Error) => void = () => {}
    calls.connect.mockImplementationOnce(() => new Promise<void>((_, rej) => (fail = rej)))
    s.openTab(server())
    const pane = s.activePane.value!
    emit('term:state', { id: pane.sid, state: 'closed', message: '' })
    fake(pane).dataCb('\r') // reconnect: a new session id
    expect(pane.status).toBe('connecting')
    fail(new Error('old attempt failed'))
    await vi.advanceTimersByTimeAsync(0)
    expect(pane.status).toBe('connecting') // the stale rejection did not end the new attempt
    expect(fake(pane).text()).not.toContain('old attempt failed')
  })

  it('handles the end of a session once, whether Go reports it or the connect call rejects', async () => {
    let fail: (e: Error) => void = () => {}
    calls.connect.mockImplementationOnce(() => new Promise<void>((_, rej) => (fail = rej)))
    s.openTab(server())
    const pane = s.activePane.value!
    emit('term:state', { id: pane.sid, state: 'failed', message: 'auth failed' })
    fail(new Error('auth failed'))
    await vi.advanceTimersByTimeAsync(0)
    emit('term:state', { id: pane.sid, state: 'failed', message: 'auth failed' })
    expect(fake(pane).text().split('auth failed')).toHaveLength(2) // written exactly once
    expect(pane.status).toBe('failed')
  })

  it('a rejected connect call ends the pane when nothing else reported it', async () => {
    calls.connect.mockRejectedValueOnce(new Error('no route'))
    s.openTab(server())
    await vi.advanceTimersByTimeAsync(0)
    expect(s.activePane.value!.status).toBe('failed')
    expect(s.activePane.value!.ended).toBe(true)
  })

  it('closing a pane while it connects ignores the late result', async () => {
    let fail: (e: Error) => void = () => {}
    calls.connect.mockImplementationOnce(() => new Promise<void>((_, rej) => (fail = rej)))
    s.openTab(server('a'))
    s.split('right')
    const tab = s.active.value!
    const victim = tab.panes[0]!
    s.closePane(tab, victim)
    fail(new Error('late'))
    await vi.advanceTimersByTimeAsync(0)
    expect(fake(victim).text()).not.toContain('late')
    s.closePane(tab, victim) // closing twice is harmless
    expect(tab.panes).toHaveLength(1)
  })

  it('exposes the retry time for a countdown and "Reconnect now" / "Stop" work', () => {
    useServers().settings.value.autoReconnect = true
    s.openTab(server())
    const pane = s.activePane.value!
    emit('term:state', { id: pane.sid, state: 'lost', message: '' })
    expect(pane.attempts).toBe(1)
    expect(secondsUntil(pane.retryAt, Date.now())).toBe(retryDelay(1))
    vi.advanceTimersByTime(1000)
    expect(secondsUntil(pane.retryAt, Date.now())).toBe(retryDelay(1) - 1)

    s.stopRetry(pane)
    expect(pane.retryAt).toBeNull()
    vi.advanceTimersByTime(60_000)
    expect(calls.connect).toHaveBeenCalledTimes(1)
    expect(pane.ended).toBe(true)

    s.reconnect(pane) // "Reconnect now" works any time
    expect(calls.connect).toHaveBeenCalledTimes(2)
    expect(secondsUntil(null, 0)).toBeNull()
  })

  it('a deleted server shows a clear message instead of connecting', async () => {
    const sv = useServers()
    sv.servers.value = [server('keep')]
    sv.loaded.value = true
    s.openTab(server('keep'))
    const pane = s.activePane.value!
    emit('term:state', { id: pane.sid, state: 'closed', message: '' })
    sv.servers.value = [] // deleted in the editor
    await vi.advanceTimersByTimeAsync(0)
    fake(pane).dataCb('\r')
    expect(calls.connect).toHaveBeenCalledTimes(1)
    expect(pane.status).toBe('failed')
    expect(fake(pane).text()).toContain('no longer exists')
    sv.loaded.value = false
  })

  it('pane titles follow the reloaded server list', async () => {
    const sv = useServers()
    s.openTab(server('r1'))
    const pane = s.activePane.value!
    sv.servers.value = [{ ...server('r1'), name: 'Renamed' }]
    await vi.advanceTimersByTimeAsync(0)
    expect(pane.server.name).toBe('Renamed')
    sv.servers.value = []
  })

  it('restores a saved layout: tabs, split direction, active pane and file dock', () => {
    const list = [server('a'), server('b'), server('c')]
    s.restoreLayout(
      {
        version: 1,
        activeTab: 0,
        tabs: [
          { panes: ['a', 'b'], direction: 'column', activePane: 1, files: true },
          { panes: ['c'], direction: 'row', activePane: 0, files: false },
        ],
      },
      list,
    )
    expect(s.tabs.value).toHaveLength(2)
    const first = s.tabs.value[0]!
    expect(first.panes.map((p) => p.server.id)).toEqual(['a', 'b'])
    expect([(first.layout as Split).direction, first.files, first.activePane]).toEqual(['column', true, first.panes[1]!.key])
    expect(s.activeKey.value).toBe(first.key)
    expect(calls.connect).toHaveBeenCalledTimes(3)
  })

  it('switches tabs by number and cycles with wrap-around', () => {
    s.openTab(server('a'))
    s.openTab(server('b'))
    s.openTab(server('c'))
    const [a, b, c] = s.tabs.value
    s.activateNumber(1)
    expect(s.activeKey.value).toBe(a!.key)
    s.activateNumber(2)
    expect(s.activeKey.value).toBe(b!.key)
    s.activateNumber(9) // the last one
    expect(s.activeKey.value).toBe(c!.key)
    s.activateNumber(5) // no such tab: unchanged
    expect(s.activeKey.value).toBe(c!.key)
    s.cycleTab(1)
    expect(s.activeKey.value).toBe(a!.key)
    s.cycleTab(-1)
    expect(s.activeKey.value).toBe(c!.key)
  })

  it('moves the focus between panes along the split direction', () => {
    s.openTab(server('a'))
    s.split('right')
    const tab = s.active.value!
    expect(tab.activePane).toBe(tab.panes[1]!.key)
    expect(s.focusNeighbor('up')).toBe(false)
    expect(s.focusNeighbor('left')).toBe(true)
    expect(tab.activePane).toBe(tab.panes[0]!.key)
    expect(s.focusNeighbor('left')).toBe(false)
    expect(s.focusNeighbor('right')).toBe(true)
  })

  it('closing a tab twice does not touch another tab', () => {
    s.openTab(server('a'))
    s.openTab(server('b'))
    const [a, b] = s.tabs.value
    s.closeTab(a!)
    s.closeTab(a!)
    expect(s.tabs.value.map((x) => x.key)).toEqual([b!.key])
  })
  it('openInSplit falls back to a new tab when there is no room', () => {
    s.openTab(server('a'))
    s.openInSplit(server('b'))
    expect(s.tabs.value).toHaveLength(1)
    expect(s.active.value!.panes).toHaveLength(2)
    while (s.active.value!.panes.length < MAX_PANES) s.openInSplit(server('c'))
    s.openInSplit(server('d'))
    expect(s.tabs.value).toHaveLength(2)
  })
})

describe('retryDelay', () => {
  it('doubles and is capped at 30 seconds', () => {
    expect([1, 2, 3, 4, 5, 6, 8].map(retryDelay)).toEqual([2, 4, 8, 16, 30, 30, 30])
  })
})