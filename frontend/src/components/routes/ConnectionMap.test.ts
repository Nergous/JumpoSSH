import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createApp, h, nextTick, type App } from 'vue'
import type { HopTrace } from '../../types'

const mocks = vi.hoisted(() => ({ handlers: new Map<string, (p: unknown) => void>(), measureRoutes: vi.fn(async (_ids: string[]) => {}) }))
vi.mock('../../api', () => ({
  api: { measureRoutes: mocks.measureRoutes },
  errorText: String,
  onEvent: (name: string, fn: (p: unknown) => void) => {
    mocks.handlers.set(name, fn)
    return () => mocks.handlers.delete(name)
  },
}))

import { activeKey, bySid, tabs, type Pane, type Tab } from '../../composables/sessions/state'
import { useRoutes } from '../../composables/useRoutes'
import { i18n } from '../../i18n'
import ConnectionMap from './ConnectionMap.vue'

const { traces } = useRoutes()
const hop = (host: string): HopTrace => ({ user: 'u', host, port: 22, state: 'connected', latency: 4 })
const close = vi.fn()
let app: App
let host: HTMLElement

async function mount() {
  host = document.createElement('div')
  document.body.appendChild(host)
  app = createApp({ render: () => h(ConnectionMap, { onClose: close }) })
  app.use(i18n).mount(host)
  await nextTick()
}

beforeEach(() => {
  vi.useFakeTimers()
  i18n.global.locale.value = 'en'
  close.mockReset()
  mocks.measureRoutes.mockClear()
  const pane = { key: 'p2', sid: 'mine', status: 'connected', server: { id: 'x', name: 'Web' } } as unknown as Pane
  tabs.value = [
    { key: 't1', panes: [], direction: 'row', activePane: '', files: false },
    { key: 't2', panes: [pane], direction: 'row', activePane: 'p1', files: false },
  ] as unknown as Tab[]
  activeKey.value = 't1'
  bySid.set('mine', tabs.value[1]!.panes[0]!)
  traces.set('mine', { id: 'mine', server: 'x', hops: [hop('jump'), hop('web')] })
  traces.set('theirs', { id: 'theirs', server: 'y', hops: [hop('jump'), hop('db')] })
})
afterEach(() => {
  app.unmount()
  host.remove()
  traces.clear()
  bySid.clear()
  tabs.value = []
  vi.useRealTimers()
})

it('goes to the pane of a server; a server of another window is only shown', async () => {
  await mount()
  expect([...host.querySelectorAll('.node .name')].map((x) => x.textContent)).toEqual(['This computer', 'jump', 'Web', 'db'])
  const buttons = host.querySelectorAll<HTMLButtonElement>('button.node')
  expect(buttons).toHaveLength(1)
  buttons[0]!.click()
  expect(activeKey.value).toBe('t2')
  expect(tabs.value[1]!.activePane).toBe('p2')
  expect(close).toHaveBeenCalled()
})

it('a line is busy for a moment after its terminal received something', async () => {
  await mount()
  expect(host.querySelectorAll('.busy')).toHaveLength(0)
  mocks.handlers.get('term:data')!({ id: 'mine', data: '' })
  await vi.advanceTimersByTimeAsync(1000)
  expect(host.querySelectorAll('.busy')).toHaveLength(2) // to the jump host and on to the server
  await vi.advanceTimersByTimeAsync(3000)
  expect(host.querySelectorAll('.busy')).toHaveLength(0)
  expect(mocks.measureRoutes).toHaveBeenCalledWith(['mine', 'theirs'])
})

it('says so when nothing is connected', async () => {
  traces.clear()
  await mount()
  expect(host.textContent).toContain(i18n.global.t('routes.mapEmpty'))
})
