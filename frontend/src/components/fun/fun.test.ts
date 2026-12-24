// The small extras: when they happen and, more important, when they do not.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, h, nextTick, ref, type App } from 'vue'

const mocks = vi.hoisted(() => ({ state: (_: unknown) => {}, playChime: vi.fn() }))
vi.mock('../../api', () => ({
  api: {},
  errorText: String,
  onEvent: (_: string, fn: (p: unknown) => void) => ((mocks.state = fn), () => {}),
}))
vi.mock('../../lib/chime', () => ({ playChime: mocks.playChime }))

import { bySid, tabs, type Pane, type Tab } from '../../composables/sessions/state'
import { cleanFun, PARTY_MS, useFun } from '../../composables/useFun'
import { i18n } from '../../i18n'
import PacketGame from './PacketGame.vue'

const fun = useFun()
const state = (s: string, id = 's') => mocks.state({ id, state: s, message: '' })

beforeEach(() => {
  vi.useFakeTimers()
  i18n.global.locale.value = 'en'
  mocks.playChime.mockReset()
  fun.set({ ...cleanFun(null), soundConnected: true, soundFailed: true })
  tabs.value = [{ key: 't', panes: [{ key: 'p' }], activePane: 'p' }] as unknown as Tab[]
  bySid.set('s', tabs.value[0]!.panes[0] as Pane)
  fun.listen()
})
afterEach(() => {
  vi.advanceTimersByTime(10_000)
  vi.useRealTimers()
  bySid.clear()
  tabs.value = []
})

describe('useFun', () => {
  it('sounds are off by default, broken settings are repaired', () => {
    expect(cleanFun(null)).toMatchObject({ soundConnected: false, soundFailed: false })
    expect(cleanFun({ volume: 900, game: 'x' })).toMatchObject({ volume: 100, game: true })
  })

  it('celebrates after several failures only', () => {
    state('connected')
    state('lost')
    state('connected')
    expect(fun.party.value).toBeNull()
    for (const s of ['lost', 'failed', 'connected']) state(s)
    expect(fun.party.value).toBe('p')
    vi.advanceTimersByTime(PARTY_MS)
    expect(fun.party.value).toBeNull()
    fun.set({ confetti: false })
    for (const s of ['failed', 'failed', 'connected']) state(s)
    expect(fun.party.value).toBeNull()
  })

  it('a series of failed retries makes one sound', () => {
    vi.advanceTimersByTime(60_000) // the clock starts anew with every test, the time of the last sound does not
    for (const s of ['lost', 'failed', 'failed', 'connected']) {
      state(s)
      vi.advanceTimersByTime(5000)
    }
    state('failed', 'a session of another window')
    expect(mocks.playChime.mock.calls.map((c) => c[0])).toEqual(['failed', 'connected'])
    fun.set({ soundConnected: false })
    state('connected')
    expect(mocks.playChime).toHaveBeenCalledTimes(2)
  })
})

describe('PacketGame', () => {
  let app: App
  let host: HTMLElement
  const connected = ref(false)
  const close = vi.fn()
  const key = (code: string, k = code) => host.querySelector('.game')!.dispatchEvent(new KeyboardEvent('keydown', { code, key: k, bubbles: true, cancelable: true }))
  const status = () => host.querySelector('[role=status]')?.textContent ?? ''

  beforeEach(async () => {
    connected.value = false
    close.mockReset()
    HTMLCanvasElement.prototype.getContext = (() => null) as never
    host = document.body.appendChild(document.createElement('div'))
    app = createApp({ render: () => h(PacketGame, { connected: connected.value, onClose: close }) })
    app.use(i18n).mount(host)
    await nextTick()
  })
  afterEach(() => {
    app.unmount()
    host.remove()
  })

  it('stops when the connection is back and keeps the keyboard away from the terminal', async () => {
    expect(document.activeElement).toBe(host.querySelector('.game'))
    key('Space', ' ')
    await vi.advanceTimersByTimeAsync(300)
    expect(status()).toBe('')
    connected.value = true
    await nextTick()
    expect(status()).toContain('The connection is back')
    const points = host.querySelector('.top span')!.textContent
    key('Space', ' ')
    await vi.advanceTimersByTimeAsync(500)
    expect(host.querySelector('.top span')!.textContent).toBe(points)
    expect(document.activeElement).toBe(host.querySelector('.game'))
    expect(close).not.toHaveBeenCalled()
    host.querySelector('button')!.click()
    expect(close).toHaveBeenCalled()
  })

  it('can be lost and started again; Escape closes it', async () => {
    key('Space', ' ')
    await vi.advanceTimersByTimeAsync(8000)
    expect(status()).toContain('Packet dropped')
    key('Space', ' ')
    await nextTick()
    expect(status()).toBe('')
    key('Escape')
    expect(close).toHaveBeenCalled()
  })
})
