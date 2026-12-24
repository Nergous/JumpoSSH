import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick, reactive, ref, type App } from 'vue'
import type { Edge } from '../../models/paneLayout'
import type { ServerView } from '../../types'

const srv = (id: string, extra: Partial<ServerView> = {}): ServerView => ({
  id, name: id, host: `${id}.example.com`, user: 'ops', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false, ...extra,
})

const mocks = vi.hoisted(() => ({
  split: vi.fn((..._a: unknown[]) => true),
  state: null as unknown as { servers: { value: unknown[] }; active: { value: unknown }; activePane: { value: unknown } },
}))
vi.mock('../../composables/useSessions', () => ({
  MAX_PANES: 4,
  useSessions: () => ({ active: mocks.state.active, activePane: mocks.state.activePane, split: mocks.split }),
}))
vi.mock('../../composables/useServers', () => ({
  useServers: () => ({ servers: mocks.state.servers, groups: { value: [] } }),
}))

import { i18n } from '../../i18n'
import { messages } from '../../i18n/locales'
import SplitPicker from './SplitPicker.vue'

const en = messages.en
let app: App | null = null
let host: HTMLElement
const closed = vi.fn()

const list = [srv('web'), srv('db', { color: 'red', production: true }), srv('lab')]

async function mount(panes: ServerView[], edge: Edge = 'right') {
  const tab = reactive({ key: 't', panes: panes.map((server, i) => ({ key: `p${i}`, server })) })
  mocks.state = { servers: ref(list), active: ref(tab), activePane: ref(tab.panes[0]) }
  host = document.createElement('div')
  document.body.appendChild(host)
  app = createApp(SplitPicker, { edge, onClose: closed })
  app.use(i18n)
  app.mount(host)
  await nextTick()
  return tab
}

const box = () => host.querySelector<HTMLInputElement>('[role="combobox"]')!
const options = () => [...host.querySelectorAll<HTMLElement>('[role="option"]')]
const key = (k: string, init: KeyboardEventInit = {}) => box().dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true, ...init }))
async function type(text: string) {
  box().value = text
  box().dispatchEvent(new Event('input', { bubbles: true }))
  await nextTick()
}

beforeEach(() => {
  i18n.global.locale.value = 'en'
  mocks.split.mockClear()
  closed.mockClear()
  Element.prototype.scrollIntoView = vi.fn()
})

afterEach(() => {
  app?.unmount()
  app = null
  host.remove()
})

describe('SplitPicker', () => {
  it('lists the server of the focused pane first, marked as the same, then the others with their marks', async () => {
    await mount([list[0]!])
    expect(document.activeElement).toBe(box())
    expect(options().map((o) => o.querySelector('.name')!.textContent)).toEqual(['web', 'db', 'lab'])
    expect(options()[0]!.querySelector('.same')?.textContent).toBe(en.split.same)
    expect(options()[1]!.querySelector('.prod-chip')?.textContent).toBe(en.identity.prodChip)
    expect(options()[1]!.querySelector<HTMLElement>('.mark')!.style.background).toBe('var(--host-red)')
    // The combobox says which option the arrow keys are on.
    expect(options()[0]!.getAttribute('aria-selected')).toBe('true')
    expect(box().getAttribute('aria-activedescendant')).toBe(options()[0]!.id)
    expect(box().getAttribute('aria-controls')).toBe(host.querySelector('[role="listbox"]')!.id)
  })

  it('Enter at once repeats the current server, as the split button does', async () => {
    await mount([list[0]!])
    key('Enter')
    expect(mocks.split).toHaveBeenCalledWith('right', expect.objectContaining({ id: 'web' }))
    expect(closed).toHaveBeenCalledTimes(1)
  })

  it('searches, moves with the arrow keys and opens the chosen server on the chosen side', async () => {
    await mount([list[0]!])
    await type('b') // "web", "db" and "lab" all have a "b"; narrow it down
    await type('example')
    expect(options()).toHaveLength(3)
    key('ArrowDown')
    key('ArrowDown')
    key('ArrowDown') // stops at the end
    await nextTick()
    expect(options()[2]!.getAttribute('aria-selected')).toBe('true')
    key('ArrowUp')
    await nextTick()
    expect(box().getAttribute('aria-activedescendant')).toBe(options()[1]!.id)
    const down = host.querySelector<HTMLInputElement>('input[type="radio"][value="bottom"]')!
    down.checked = true
    down.dispatchEvent(new Event('change', { bubbles: true }))
    key('Enter')
    expect(mocks.split).toHaveBeenCalledWith('bottom', expect.objectContaining({ id: 'db' }))
  })

  it('a new search starts from the first match, and a click picks a row', async () => {
    await mount([list[0]!])
    key('ArrowDown')
    await type('lab')
    expect(options().map((o) => o.querySelector('.name')!.textContent)).toEqual(['lab'])
    expect(options()[0]!.getAttribute('aria-selected')).toBe('true')
    options()[0]!.click()
    expect(mocks.split).toHaveBeenCalledWith('right', expect.objectContaining({ id: 'lab' }))
  })

  it('says when nothing matches, and Enter then does nothing', async () => {
    await mount([list[0]!])
    await type('zzz')
    expect(options()).toHaveLength(0)
    expect(host.querySelector('[role="status"]')?.textContent).toBe(en.split.none)
    expect(box().hasAttribute('aria-activedescendant')).toBe(false)
    key('Enter')
    expect(mocks.split).not.toHaveBeenCalled()
    expect(closed).not.toHaveBeenCalled()
  })

  it('offers all four sides, in a tab that is already split too', async () => {
    await mount([list[0]!, list[2]!], 'bottom')
    const sides = [...host.querySelectorAll<HTMLInputElement>('[role="radiogroup"] input')]
    expect(sides.map((i) => i.value)).toEqual(['left', 'right', 'top', 'bottom'])
    expect(sides.find((i) => i.checked)?.value).toBe('bottom')
    key('Enter')
    expect(mocks.split).toHaveBeenCalledWith('bottom', expect.anything())
  })

  it('Escape and a press outside close it; a press on its own button is left to the button', async () => {
    await mount([list[0]!])
    key('Escape')
    expect(closed).toHaveBeenCalledTimes(1)
    const toggle = document.createElement('button')
    toggle.setAttribute('data-split-picker-toggle', '')
    document.body.append(toggle)
    toggle.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    box().dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    expect(closed).toHaveBeenCalledTimes(1)
    document.body.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    expect(closed).toHaveBeenCalledTimes(2)
    toggle.remove()
  })

  it('closes by itself when the tab fills up or goes away', async () => {
    const tab = await mount([list[0]!, list[1]!, list[2]!])
    expect(closed).not.toHaveBeenCalled()
    tab.panes.push({ key: 'p9', server: list[0]! })
    await nextTick()
    expect(closed).toHaveBeenCalledTimes(1)
    mocks.state.active.value = null
    await nextTick()
    expect(closed).toHaveBeenCalledTimes(1) // still "nothing to split": no second call
  })
})