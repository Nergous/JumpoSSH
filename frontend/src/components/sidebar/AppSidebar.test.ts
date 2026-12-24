import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick, type App } from 'vue'
import type { Overview, ServerView } from '../../types'

const mocks = vi.hoisted(() => ({
  api: {
    servers: vi.fn(),
    setFavorite: vi.fn(),
    setServerGroup: vi.fn(),
    setServerTags: vi.fn(),
    setServerColor: vi.fn(),
    setTagColor: vi.fn(),
    deleteServer: vi.fn(),
    quickConnect: vi.fn(),
    openConfigDir: vi.fn(),
  },
  openTab: vi.fn(),
  openInSplit: vi.fn(),
  insertPane: vi.fn(),
  // The visible tab, as useServerDrag reads it.
  active: { value: null as unknown },
}))

vi.mock('../../api', () => ({
  api: mocks.api,
  errorText: (e: unknown) => String(e instanceof Error ? e.message : e),
  onEvent: vi.fn(() => () => {}),
}))
vi.mock('../../composables/useSessions', () => ({
  MAX_PANES: 4,
  useSessions: () => ({ openTab: mocks.openTab, openInSplit: mocks.openInSplit, insertPane: mocks.insertPane, active: mocks.active }),
}))

import { useContextMenu } from '../../composables/useContextMenu'
import { useServers } from '../../composables/useServers'
import { i18n } from '../../i18n'
import { messages } from '../../i18n/messages'
import AppSidebar from './AppSidebar.vue'

const en = messages.en

const view = (id: string, extra: Partial<ServerView> = {}): ServerView => ({
  id, name: id, host: `${id}.example.com`, user: 'ops', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false, ...extra,
})

const overview = (servers: ServerView[], tagColors: Record<string, string> = {}): Overview => ({
  dir: '/cfg', error: '', version: '1', storage: 'system', storageReason: '', storageError: '',
  servers,
  groups: [{ id: 'g1', name: 'Production', route: '', color: '', production: false }],
  routes: [],
  tagColors,
  settings: { defaultRoute: '', autoReconnect: false, updateUrl: '', defaultUpdateUrl: '', checkUpdates: true, editor: '' },
})

const flush = async () => {
  for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0))
  await nextTick()
}

let app: App | null = null
let host: HTMLElement
const emitted = { edit: vi.fn(), add: vi.fn() }

async function mount(servers: ServerView[], tagColors: Record<string, string> = {}) {
  mocks.api.servers.mockResolvedValue(overview(servers, tagColors))
  await useServers().load()
  host = document.createElement('div')
  document.body.appendChild(host)
  app = createApp(AppSidebar, { onEdit: emitted.edit, onAdd: emitted.add })
  app.use(i18n)
  app.mount(host)
  await flush()
}

const options = () => [...host.querySelectorAll<HTMLElement>('[role="option"]')]
const names = () => options().map((o) => o.querySelector('.name')?.textContent)
const key = (el: HTMLElement, k: string, init: KeyboardEventInit = {}) => el.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true, ...init }))

beforeEach(() => {
  localStorage.clear()
  i18n.global.locale.value = 'en'
  for (const fn of Object.values(mocks.api)) fn.mockReset()
  mocks.openTab.mockReset()
  mocks.openInSplit.mockReset()
  mocks.insertPane.mockReset()
  mocks.active.value = null
  emitted.edit.mockReset()
  emitted.add.mockReset()
  useServers().filter.value = ''
  useServers().tag.value = ''
  useContextMenu().close()
})

afterEach(() => {
  app?.unmount()
  app = null
  host.remove()
})

describe('AppSidebar', () => {
  const list = [
    view('web', { group: 'g1', tags: ['nginx'], routeName: 'office', hasPassword: true }),
    view('db', { group: 'g1', favorite: true }),
    view('lab'),
  ]

  it('lists the servers by section with their address, route, tags and password mark', async () => {
    await mount(list)
    expect([...host.querySelectorAll('.sec-title')].map((x) => x.textContent)).toEqual([en.sidebar.favorites, 'Production', en.sidebar.ungrouped])
    // A favourite is listed twice: under Favorites and in its group. Inside a group the saved order is kept.
    expect(names()).toEqual(['db', 'web', 'db', 'lab'])
    const web = options()[1]!
    expect(web.querySelector('.addr')?.textContent).toBe('ops@web.example.com:22')
    expect(web.querySelector('.route')?.textContent).toContain('office')
    expect([...web.querySelectorAll('.chip')].map((x) => x.textContent)).toEqual(['nginx'])
    expect(web.querySelector('.key')).not.toBeNull()
    expect(options()[3]!.querySelector('.key')).toBeNull()
    // No interactive element sits inside an option: the star is its sibling.
    expect(host.querySelector('[role="option"] button')).toBeNull()
    expect(web.parentElement!.querySelector('.star')).not.toBeNull()
  })

  it('opens a tab on click and on Enter, a pane with Shift', async () => {
    await mount(list)
    options()[1]!.click()
    expect(mocks.openTab).toHaveBeenLastCalledWith(expect.objectContaining({ id: 'web' }))
    key(options()[3]!, 'Enter')
    expect(mocks.openTab).toHaveBeenLastCalledWith(expect.objectContaining({ id: 'lab' }))
    options()[1]!.dispatchEvent(new MouseEvent('click', { bubbles: true, shiftKey: true }))
    key(options()[3]!, ' ', { shiftKey: true })
    expect(mocks.openInSplit.mock.calls.map((c) => c[0].id)).toEqual(['web', 'lab'])
    expect(mocks.openTab).toHaveBeenCalledTimes(2)
  })

  it('moves the focus between rows across the sections with the arrow keys', async () => {
    await mount(list)
    const rows = options()
    rows[0]!.focus()
    key(rows[0]!, 'ArrowDown')
    expect(document.activeElement).toBe(rows[1])
    key(rows[1]!, 'End')
    expect(document.activeElement).toBe(rows[3])
    key(rows[3]!, 'ArrowUp')
    expect(document.activeElement).toBe(rows[2])
    key(rows[2]!, 'Home')
    expect(document.activeElement).toBe(rows[0])
    key(rows[0]!, 'ArrowUp') // nothing above: the focus stays
    expect(document.activeElement).toBe(rows[0])
  })

  it('toggles the favourite with the star without connecting', async () => {
    await mount(list)
    mocks.api.setFavorite.mockResolvedValue(undefined)
    options()[1]!.parentElement!.querySelector<HTMLElement>('.star')!.click()
    await flush()
    expect(mocks.api.setFavorite).toHaveBeenCalledWith('web', true)
    expect(mocks.openTab).not.toHaveBeenCalled()
  })

  it('opens the menu of the server that was right-clicked, and the "+" menu', async () => {
    await mount(list)
    const menu = useContextMenu()
    options()[1]!.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 40, clientY: 50 }))
    expect(menu.state.value).toMatchObject({ x: 40, y: 50, label: 'web' })
    menu.state.value!.entries.find((e) => e.id === 'pane')!.run!()
    expect(mocks.openInSplit).toHaveBeenLastCalledWith(expect.objectContaining({ id: 'web' }))
    menu.state.value!.entries.find((e) => e.id === 'edit')!.run!()
    expect(emitted.edit).toHaveBeenCalled()

    host.querySelector<HTMLElement>('header .actions button')!.click()
    expect(menu.state.value!.entries.map((e) => e.id)).toEqual(['add-server', 'add-route'])
    menu.state.value!.entries[1]!.run!()
    expect(emitted.add).toHaveBeenCalledWith('route')
  })

  it('offers to connect to a typed address and remembers it', async () => {
    await mount(list)
    expect(host.textContent).not.toContain(en.extra.quick.recent)
    useServers().filter.value = 'root@10.0.0.5'
    await flush()
    expect(names()).toEqual([i18n.global.t('extra.quick.connectTo', { spec: 'root@10.0.0.5' })])
    mocks.api.quickConnect.mockResolvedValue(view('quick:1', { name: 'root@10.0.0.5' }))
    options()[0]!.click()
    await flush()
    expect(mocks.api.quickConnect).toHaveBeenCalledWith('root@10.0.0.5')
    expect(mocks.openTab).toHaveBeenLastCalledWith(expect.objectContaining({ id: 'quick:1' }))
    // The search box is cleared, and the address is now offered as a recent one.
    expect(useServers().filter.value).toBe('')
    expect(host.textContent).toContain(en.extra.quick.recent)
    expect(names()[0]).toBe('root@10.0.0.5')
    host.querySelector<HTMLElement>('.clear')!.click()
    await flush()
    expect(host.textContent).not.toContain(en.extra.quick.recent)
  })

  it('marks a server with its colour and says that it is a production server', async () => {
    await mount([view('db', { color: 'red', production: true, tags: ['pg'] }), view('lab'), view('odd', { color: 'ultraviolet' })])
    const [db, lab, odd] = options().map((o) => o.parentElement!)
    expect(db!.querySelector<HTMLElement>('.mark')!.style.background).toBe('var(--host-red)')
    // The mark is told in words too, inside the option, so a screen reader and a colour-blind user get it.
    expect(options()[0]!.querySelector('.prod-chip')?.textContent).toBe(en.identity.prodChip)
    expect(options()[0]!.querySelector('.prod-chip')?.getAttribute('title')).toBe(en.identity.prodTitle)
    expect(lab!.querySelector('.mark')).toBeNull()
    expect(lab!.querySelector('.prod-chip')).toBeNull()
    // A colour name this version does not know draws nothing instead of reaching the style.
    expect(odd!.querySelector('.mark')).toBeNull()
  })

  it('changes the colour of a server from its menu', async () => {
    await mount([view('db', { color: 'red' })])
    mocks.api.setServerColor.mockResolvedValue(undefined)
    const menu = useContextMenu()
    options()[0]!.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 40, clientY: 50 }))
    menu.state.value!.entries.find((e) => e.id === 'color')!.run!()
    expect(menu.state.value!.entries.find((e) => e.checked)?.id).toBe('color-red')
    menu.state.value!.entries.find((e) => e.id === 'color-teal')!.run!()
    await flush()
    expect(mocks.api.setServerColor).toHaveBeenCalledWith('db', 'teal')
    expect(mocks.api.servers).toHaveBeenCalledTimes(2) // the list is read again
  })

  it('shows the colour of a tag in the filter and changes it from the menu of the tag', async () => {
    await mount([view('db', { tags: ['Pg', 'misc'] })], { pg: 'blue' })
    mocks.api.setTagColor.mockResolvedValue(undefined)
    const chips = [...host.querySelectorAll<HTMLElement>('.tags .tag')]
    const pg = chips.find((c) => c.textContent?.trim() === 'Pg')!
    const misc = chips.find((c) => c.textContent?.trim() === 'misc')!
    expect(pg.querySelector<HTMLElement>('.tag-dot')!.style.background).toBe('var(--host-blue)')
    expect(misc.querySelector('.tag-dot')).toBeNull()

    const menu = useContextMenu()
    pg.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true }))
    expect(menu.state.value!.label).toBe(i18n.global.t('identity.tagColor', { tag: 'Pg' }))
    expect(menu.state.value!.entries.find((e) => e.checked)?.id).toBe('color-blue')
    menu.state.value!.entries.find((e) => e.id === 'color-none')!.run!()
    await flush()
    expect(mocks.api.setTagColor).toHaveBeenCalledWith('Pg', '')
    // A right click chooses a colour; it does not switch the filter.
    expect(useServers().tag.value).toBe('')
  })

  it('dragging a server onto a pane splits the tab there instead of opening a tab', async () => {
    await mount(list)
    const tab = { key: 't', direction: 'row', panes: [{ key: 'p1' }] }
    mocks.active.value = tab
    const pane = document.createElement('div')
    pane.dataset.paneKey = 'p1'
    pane.getBoundingClientRect = () => ({ left: 300, top: 0, right: 700, bottom: 400, width: 400, height: 400, x: 300, y: 0, toJSON: () => ({}) })
    document.body.appendChild(pane)
    document.elementFromPoint = () => pane
    const pointer = (type: string, x: number, y: number) =>
      Object.assign(new MouseEvent(type, { bubbles: true, cancelable: true, button: 0, clientX: x, clientY: y }), { pointerId: 1, isPrimary: true })

    const row = options()[1]! // web
    row.dispatchEvent(pointer('pointerdown', 40, 80))
    row.dispatchEvent(pointer('pointermove', 320, 200))
    await flush()
    // The label that follows the pointer names the server; over a target it needs no hint.
    const ghost = document.querySelector('.server-ghost')!
    expect(ghost.querySelector('strong')!.textContent).toBe('web')
    expect(ghost.classList.contains('ok')).toBe(true)
    row.dispatchEvent(pointer('pointerup', 320, 200))
    // The click the browser sends right after the release does not open a tab.
    row.click()
    expect(mocks.openTab).not.toHaveBeenCalled()
    await flush()
    expect(mocks.insertPane).toHaveBeenCalledWith(tab, 0, 'row', expect.objectContaining({ id: 'web' }))
    expect(document.querySelector('.server-ghost')).toBeNull()
    row.click() // the next click is an ordinary one again
    expect(mocks.openTab).toHaveBeenCalledTimes(1)
    pane.remove()
  })

  it('a full tab says that it has no room while a server is dragged over it', async () => {
    await mount(list)
    mocks.active.value = { key: 't', direction: 'row', panes: [{ key: 'p1' }, { key: 'p2' }, { key: 'p3' }, { key: 'p4' }] }
    const pane = document.createElement('div')
    pane.dataset.paneKey = 'p1'
    document.body.appendChild(pane)
    document.elementFromPoint = () => pane
    const pointer = (type: string, x: number, y: number) =>
      Object.assign(new MouseEvent(type, { bubbles: true, cancelable: true, button: 0, clientX: x, clientY: y }), { pointerId: 1, isPrimary: true })
    const row = options()[1]!
    row.dispatchEvent(pointer('pointerdown', 40, 80))
    row.dispatchEvent(pointer('pointermove', 320, 200))
    await flush()
    const ghost = document.querySelector('.server-ghost')!
    expect(ghost.classList.contains('no')).toBe(true)
    expect(ghost.textContent).toContain(i18n.global.t('split.full', { max: 4 }))
    row.dispatchEvent(pointer('pointerup', 320, 200))
    await flush()
    expect(mocks.insertPane).not.toHaveBeenCalled()
    pane.remove()
  })

  it('reloads the list and says what changed', async () => {
    await mount(list)
    mocks.api.servers.mockResolvedValue(overview([...list, view('new')]))
    const reload = [...host.querySelectorAll<HTMLElement>('header .actions button')].find((b) => b.getAttribute('aria-label') === en.sidebar.reload)!
    reload.click()
    await flush()
    expect(names()).toContain('new')
  })
})
