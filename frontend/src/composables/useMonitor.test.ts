import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, h, nextTick, type App } from 'vue'
import type { LoadSample, ServerView } from '../types'

const mocks = vi.hoisted(() => ({
  handlers: new Map<string, (p: unknown) => void>(),
  pollLoad: vi.fn(async (_ids: string[]): Promise<string[]> => []),
}))
vi.mock('../api', () => ({
  api: { pollLoad: mocks.pollLoad },
  errorText: String,
  onEvent: (name: string, fn: (p: unknown) => void) => {
    mocks.handlers.set(name, fn)
    return () => mocks.handlers.delete(name)
  },
}))

import ServerLoad from '../components/sidebar/ServerLoad.vue'
import { i18n } from '../i18n'
import { useMonitor } from './useMonitor'
import { useServers } from './useServers'

const server = (id: string, noMonitor = false): ServerView => ({
  id, name: id, host: 'h', user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false, noMonitor,
})
const sample = (extra: Partial<LoadSample> = {}): LoadSample => ({
  cpu: 42, cores: 4, load: [0.5, 0.6, 0.7], memUsed: 3 * 1024 ** 3, memTotal: 4 * 1024 ** 3, swapUsed: 0, swapTotal: 0, uptime: 93784,
  disks: [{ mount: '/', used: 95, avail: 5 }], ...extra,
})
const emit = (name: string, p: unknown) => mocks.handlers.get(name)!(p)
let hidden = false
let off: () => void
const monitor = useMonitor()

beforeEach(async () => {
  vi.useFakeTimers()
  i18n.global.locale.value = 'en'
  hidden = false
  Object.defineProperty(document, 'hidden', { configurable: true, get: () => hidden })
  mocks.pollLoad.mockReset().mockResolvedValue(['a'])
  monitor.setInterval(10)
  useServers().servers.value = [server('a'), server('b', true)]
  off = monitor.listen()
  await vi.advanceTimersByTimeAsync(0)
})
afterEach(() => {
  monitor.setInterval(0)
  off()
  vi.useRealTimers()
  useServers().servers.value = []
})

describe('useMonitor', () => {
  it('asks at the interval, without the servers that are switched off', async () => {
    expect(mocks.pollLoad.mock.calls).toEqual([[['a']]])
    await vi.advanceTimersByTimeAsync(20_000)
    expect(mocks.pollLoad).toHaveBeenCalledTimes(3)
  })

  it('does not ask while the window is hidden, and asks at once when it is back', async () => {
    hidden = true
    await vi.advanceTimersByTimeAsync(60_000)
    expect(mocks.pollLoad).toHaveBeenCalledTimes(1)
    hidden = false
    document.dispatchEvent(new Event('visibilitychange'))
    expect(mocks.pollLoad).toHaveBeenCalledTimes(2)
  })

  it('collects the figures and drops them when the server is gone', async () => {
    emit('monitor:sample', { server: 'a', sample: sample({ cpu: null }) })
    emit('monitor:sample', { server: 'a', sample: sample() })
    emit('monitor:sample', { server: 'b', sample: sample() }) // was on its way when it was switched off
    expect(monitor.loadOf('a')?.history.map((x) => x.cpu)).toEqual([null, 42])
    expect(monitor.loadOf('b')).toBeUndefined()
    mocks.pollLoad.mockResolvedValue([])
    emit('term:state', { id: 's', state: 'closed', message: '' })
    await vi.advanceTimersByTimeAsync(1000)
    expect(monitor.loadOf('a')).toBeUndefined()
  })

  it('a failed question keeps the figures', async () => {
    emit('monitor:sample', { server: 'a', sample: sample() })
    mocks.pollLoad.mockRejectedValue(new Error('no'))
    await vi.advanceTimersByTimeAsync(10_000)
    expect(monitor.loadOf('a')).toBeDefined()
  })

  it('can be turned off', async () => {
    emit('monitor:sample', { server: 'a', sample: sample() })
    monitor.setInterval(0)
    await vi.advanceTimersByTimeAsync(60_000)
    expect(mocks.pollLoad).toHaveBeenCalledTimes(1)
    expect(monitor.loadOf('a')).toBeUndefined()
    expect(localStorage.getItem('jumpossh.monitorInterval')).toBe('0')
  })
})

describe('ServerLoad', () => {
  it('says the figures and shows the details on a click', async () => {
    emit('monitor:sample', { server: 'a', sample: sample() })
    const host = document.createElement('div')
    document.body.appendChild(host)
    const app: App = createApp({ render: () => h(ServerLoad, { load: monitor.loadOf('a')!, name: 'web' }) })
    app.use(i18n).mount(host)
    const button = host.querySelector('button')!
    expect(button.getAttribute('aria-label')).toBe('Load of web: CPU 42%, memory 75%, disk 95%')
    button.click()
    await nextTick()
    const card = document.querySelector<HTMLElement>('.load-card')!
    expect(card.textContent).toContain('3 GB of 4 GB')
    expect(card.textContent).toContain('Up 1 d 2 h')
    expect(card.classList).toContain('load-card-enter-active')
    await vi.advanceTimersByTimeAsync(300)
    card.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await nextTick()
    expect(document.activeElement).toBe(button)
    expect(card.classList).toContain('load-card-leave-active') // it eases out, then it is gone
    await vi.advanceTimersByTimeAsync(300)
    expect(document.querySelector('.load-card')).toBeNull()
    app.unmount()
    host.remove()
  })
})
