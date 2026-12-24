// Tunnels in the interface: the list with its switches, the editor and the message about a failure.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, h, nextTick, reactive, type App, type Component } from 'vue'
import type { ServerView, TunnelDTO, TunnelStateEvent } from '../../types'

const mocks = vi.hoisted(() => ({
  handler: null as ((p: unknown) => void) | null,
  tunnelStates: vi.fn(async (_id: string): Promise<unknown[]> => []),
  switchTunnel: vi.fn(async (..._a: unknown[]) => {}),
}))
vi.mock('../../api', () => ({
  api: { tunnelStates: mocks.tunnelStates, switchTunnel: mocks.switchTunnel },
  errorText: (e: unknown) => (e instanceof Error ? e.message : String(e)),
  onEvent: (_name: string, handler: (p: unknown) => void) => {
    mocks.handler = handler
    return () => (mocks.handler = null)
  },
}))

import { tabs } from '../../composables/sessions/state'
import { useServers } from '../../composables/useServers'
import { clearToasts, useToasts } from '../../composables/useToasts'
import { useTunnels } from '../../composables/useTunnels'
import { i18n } from '../../i18n'
import { newServer, type EditorState } from '../../models/editorModel'
import EditorServersTab from '../editor/EditorServersTab.vue'
import TunnelsPopover from './TunnelsPopover.vue'

const t = i18n.global.t
const tunnel = (extra: Partial<TunnelDTO> = {}): TunnelDTO => ({ id: 'a', name: 'Database', type: 'local', bindHost: '', bindPort: 5433, host: 'db', port: 5432, auto: true, ...extra })
const server = (tunnels?: TunnelDTO[]): ServerView => ({
  id: 's', name: 'web', host: 'h', user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false, tunnels,
})
const emitState = (ev: TunnelStateEvent) => mocks.handler!(ev)
const settle = async () => {
  for (let i = 0; i < 4; i++) await Promise.resolve()
  await nextTick()
}

let app: App | null = null
let host: HTMLElement
let off: () => void
async function mount(comp: Component, props: Record<string, unknown>) {
  host = document.createElement('div')
  document.body.appendChild(host)
  let inner: unknown
  app = createApp({ render: () => h(comp, { ...props, ref: (x: unknown) => (inner = x) }) })
  app.use(i18n)
  app.mount(host)
  await settle()
  return inner as Record<string, (...a: unknown[]) => unknown>
}

beforeEach(() => {
  Element.prototype.scrollIntoView = () => {} // jsdom has none
  i18n.global.locale.value = 'en'
  clearToasts()
  mocks.switchTunnel.mockReset().mockResolvedValue(undefined)
  mocks.tunnelStates.mockReset().mockResolvedValue([])
  off = useTunnels().listen()
  emitState({ server: 's', tunnels: [] })
})
afterEach(() => {
  app?.unmount()
  app = null
  host?.remove()
  tabs.value = []
  useServers().servers.value = []
  off()
})

describe('TunnelsPopover', () => {
  it('shows what each tunnel does and follows its state', async () => {
    const sv = server([tunnel(), tunnel({ id: 'b', name: '', type: 'dynamic', bindHost: '0.0.0.0', bindPort: 1080 })])
    useServers().servers.value = [sv]
    mocks.tunnelStates.mockResolvedValue([{ id: 'a', state: 'on', error: '' }]) // started before this window was there
    await mount(TunnelsPopover, { server: sv, connected: true })
    const switches = host.querySelectorAll<HTMLInputElement>('[role="switch"]')
    expect([...switches].map((x) => x.checked)).toEqual([true, false])
    expect(host.textContent).toContain(t('tunnels.does.local', { listen: '127.0.0.1:5433', target: 'db:5432' }))
    expect(host.textContent).toContain(t('tunnels.exposed'))

    switches[1]!.click()
    await settle()
    expect(mocks.switchTunnel).toHaveBeenCalledWith('s', 'b', true)
    emitState({ server: 's', tunnels: [{ id: 'a', state: 'on', error: 'no connection to db:5432' }, { id: 'b', state: 'failed', error: 'port in use' }] })
    await settle()
    expect([...host.querySelectorAll('.error')].map((x) => x.textContent)).toEqual(['no connection to db:5432', 'port in use'])
  })

  it('has nothing to switch without a connection, and says why a quick connection has no tunnels', async () => {
    const sv = server([tunnel()])
    useServers().servers.value = [sv]
    await mount(TunnelsPopover, { server: sv, connected: false })
    expect(host.querySelector<HTMLInputElement>('[role="switch"]')!.disabled).toBe(true)
    expect(host.textContent).toContain(t('tunnels.offline'))
    app!.unmount()
    host.remove()
    await mount(TunnelsPopover, { server: { ...server(), id: 'quick:1' }, connected: true })
    expect(host.textContent).toContain(t('tunnels.quick'))
  })
})

describe('a tunnel that fails', () => {
  const failed: TunnelStateEvent = { server: 's', tunnels: [{ id: 'a', state: 'failed', error: 'port in use' }] }

  it('is told once, and only where the server is shown', () => {
    useServers().servers.value = [server([tunnel()])]
    emitState(failed)
    expect(useToasts().toasts.value).toHaveLength(0)
    emitState({ server: 's', tunnels: [] })
    tabs.value = [{ key: 'k', panes: [{ server: server() }], direction: 'row', activePane: '', files: false }] as unknown as typeof tabs.value
    emitState(failed)
    expect(useToasts().toasts.value.map((x) => x.text)).toEqual([t('tunnels.failed', { name: 'Database', reason: 'port in use' })])
    clearToasts()
    emitState(failed)
    expect(useToasts().toasts.value).toHaveLength(0)
  })
})

describe('tunnels in the editor', () => {
  it('adds one, marks what is missing and keeps the part when another server is chosen', async () => {
    const state = reactive({ servers: [{ ...newServer(), id: 's', name: 'web' }, { ...newServer(), id: 's2', name: 'other' }], groups: [], routes: [], defaultRoute: '', tagColors: {}, revision: '' }) as EditorState
    const tab = await mount(EditorServersTab, { state })
    expect(host.querySelector('.tunnels')).toBeNull()
    await tab.show!('s2', 'tunnels')
    await settle()
    expect(host.querySelector('.tunnels')).not.toBeNull()
    ;[...host.querySelectorAll<HTMLButtonElement>('.tunnels .btn')].at(-1)!.click()
    await settle()
    expect(state.servers[1]!.tunnels).toHaveLength(1)
    const port = host.querySelector<HTMLInputElement>('input.port')!
    expect(document.activeElement).toBe(port)
    expect(port.getAttribute('aria-invalid')).toBe('true')
    port.value = '8080'
    port.dispatchEvent(new Event('input'))
    await settle()
    expect(port.getAttribute('aria-invalid')).toBe('false')
    expect(state.servers[1]!.tunnels[0]).toMatchObject({ type: 'local', bindPort: '8080', auto: true })
    host.querySelector<HTMLButtonElement>(`button[aria-label="${t('tunnels.remove')}"]`)!.click()
    await settle()
    expect(state.servers[1]!.tunnels).toHaveLength(0)
  })
})
