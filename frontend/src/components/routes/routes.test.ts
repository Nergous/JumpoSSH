// The way of a connection: legs and latencies, keeping the traces, the graph.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, h } from 'vue'
import type { HopTrace, RouteTrace } from '../../types'

const mocks = vi.hoisted(() => ({
  handlers: new Map<string, (p: unknown) => void>(),
  routes: vi.fn(async (): Promise<unknown[]> => []),
  measureRoutes: vi.fn(async (_ids: string[]) => {}),
}))
vi.mock('../../api', () => ({
  api: { routes: mocks.routes, measureRoutes: mocks.measureRoutes },
  errorText: String,
  onEvent: (name: string, fn: (p: unknown) => void) => {
    mocks.handlers.set(name, fn)
    return () => mocks.handlers.delete(name)
  },
}))

import { bySid, type Pane } from '../../composables/sessions/state'
import { MEASURE_MS, useLatency, useRoutes } from '../../composables/useRoutes'
import { i18n } from '../../i18n'
import { formatMs, routeLegs, totalLatency } from '../../models/routeModel'
import RouteGraph from './RouteGraph.vue'

const hop = (host: string, state: HopTrace['state'], latency: number | null = null): HopTrace => ({ user: 'u', host, port: 22, state, latency })
const trace = (id: string, ...hops: HopTrace[]): RouteTrace => ({ id, server: 'web', hops })
const emit = (name: string, p: unknown) => mocks.handlers.get(name)!(p)

describe('routeLegs', () => {
  it('a leg is what a hop adds to the round trip', () => {
    const hops = [hop('a', 'connected', 10), hop('b', 'connected', 35), hop('c', 'connected', 34.8)]
    expect(routeLegs(hops, 'connected').map((x) => x.ms)).toEqual([10, 25, 0])
    expect(totalLatency(hops, 'connected')).toBe(34.8)
    expect(totalLatency(hops, 'lost')).toBeNull()
  })
  it('an unknown hop hides its leg and the next one', () => {
    expect(routeLegs([hop('a', 'connected'), hop('b', 'connected', 5)], 'connected').map((x) => x.ms)).toEqual([null, null])
  })
  it('a broken connection is not shown as connected, a failed one keeps the hops that worked', () => {
    expect(routeLegs([hop('a', 'connected', 1)], 'lost')).toMatchObject([{ state: 'lost', ms: null }])
    expect(routeLegs([hop('a', 'connected', 1), hop('b', 'failed')], 'failed').map((x) => x.state)).toEqual(['connected', 'failed'])
  })
  it('formats milliseconds', () => expect([0.44, 9.96, 12.6, 250.2].map(formatMs)).toEqual(['0.4', '10', '13', '250']))
})

describe('useRoutes', () => {
  const { listen, routeOf, traces } = useRoutes()
  let off: () => void
  beforeEach(() => {
    traces.clear()
    bySid.clear()
    mocks.measureRoutes.mockClear()
    mocks.routes.mockReset().mockResolvedValue([])
  })
  afterEach(() => off())

  it('learns the sessions that were there before the window', async () => {
    mocks.routes.mockResolvedValue([trace('old', hop('a', 'connecting')), trace('other', hop('b', 'connected'))])
    off = listen()
    emit('route:state', trace('old', hop('a', 'connected'))) // newer than the answer
    await vi.waitFor(() => expect(traces.size).toBe(2))
    expect(routeOf('old')!.hops[0]!.state).toBe('connected')
  })

  it('keeps the way of a failed session only while a pane shows it', () => {
    off = listen()
    bySid.set('mine', {} as Pane)
    for (const id of ['mine', 'theirs']) {
      emit('route:state', trace(id, hop('a', 'failed')))
      emit('term:state', { id, state: 'failed', message: '' })
    }
    expect(routeOf('mine')).toBeDefined()
    expect(routeOf('theirs')).toBeUndefined()
    bySid.delete('mine') // reconnected: the pane has another session now
    emit('route:state', trace('new', hop('a', 'connecting')))
    expect([...traces.keys()]).toEqual(['new'])
  })

  it('measures only while somebody looks', () => {
    vi.useFakeTimers()
    off = listen()
    const app = createApp({ setup: () => (useLatency(() => ['s']), () => null) })
    app.mount(document.createElement('div'))
    vi.advanceTimersByTime(MEASURE_MS * 2)
    expect(mocks.measureRoutes).toHaveBeenCalledTimes(3)
    app.unmount()
    vi.advanceTimersByTime(MEASURE_MS * 5)
    expect(mocks.measureRoutes).toHaveBeenCalledTimes(3)
    vi.useRealTimers()
  })
})

it('the graph names the hops and points at the one that failed', () => {
  i18n.global.locale.value = 'en'
  const host = document.createElement('div')
  const app = createApp({ render: () => h(RouteGraph, { hops: [hop('jump', 'connected', 12), hop('10.0.0.5', 'failed')], status: 'failed', name: 'Web' }) })
  app.use(i18n).mount(host)
  expect([...host.querySelectorAll('.name')].map((x) => x.textContent)).toEqual(['This computer', 'jump', 'Web'])
  expect(host.querySelector('.leg.failed')!.textContent).toContain('failed here')
  expect(host.querySelector('.leg.connected .ms')!.textContent).toBe('12 ms')
  app.unmount()
})
