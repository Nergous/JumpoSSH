// Dragging a tab or a pane onto the panes: what a drop calls. What the calls do is tested in useSessions.test.ts.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'

const spies = vi.hoisted(() => ({
  mergeTab: vi.fn((..._a: unknown[]) => true),
  movePane: vi.fn((..._a: unknown[]) => true),
  detachPane: vi.fn((..._a: unknown[]) => ({ key: 'own' })),
  dropTab: vi.fn(async (..._a: unknown[]) => {}),
}))
vi.mock('./useSessions', async () => {
  const { tabs, active, activePane } = await import('./sessions/state')
  return { MAX_PANES: 4, useSessions: () => ({ tabs, active, activePane, ...spies }) }
})
vi.mock('./useTabWindows', () => ({ useTabWindows: () => ({ dropTab: spies.dropTab }) }))

import { activeKey, tabs, type Tab } from './sessions/state'
import { usePaneDrag } from './usePaneDrag'
import { TAB_HOVER_MS, usePaneDrop } from './usePaneDrop'
import { useTabDrag } from './useTabDrag'

const box = (left: number, top: number, right: number, bottom: number) => () => ({ left, top, right, bottom, width: right - left, height: bottom - top, x: left, y: top, toJSON: () => ({}) })
const makeTab = (key: string, ...panes: string[]) =>
  ({ key, panes: panes.map((p) => ({ key: p, server: { name: p }, disposed: false, term: { focus: vi.fn() } })), layout: { pane: panes[0] }, activePane: panes[0], files: false }) as unknown as Tab

/** The window: a tab bar (40 px high) with tabs of 100 px, and below it the first pane of the visible tab. */
function elementsAt(x: number, y: number): Element[] {
  const el = document.createElement('div')
  if (x < 0 || y < 0 || x > window.innerWidth) return []
  if (y < 40) {
    const bar = document.createElement('div')
    bar.dataset.tabBar = ''
    bar.append(el)
    const tab = tabs.value[Math.floor(x / 100)]
    if (tab) el.dataset.tabKey = tab.key
    return [el]
  }
  el.dataset.paneKey = tabs.value.find((t) => t.key === activeKey.value)?.panes[0]?.key
  el.getBoundingClientRect = box(0, 40, 800, 640)
  return [el]
}

const source = document.createElement('div')
const press = () => ({ button: 0, isPrimary: true, pointerId: 1, clientX: 10, clientY: 10, target: source, currentTarget: source }) as unknown as PointerEvent
function send(type: string, x: number, y: number) {
  window.dispatchEvent(Object.assign(new MouseEvent(type, { clientX: x, clientY: y, screenX: x, screenY: y }), { pointerId: 1 }))
}
const [LEFT, TOP] = [[40, 340], [400, 60]] as const

const bar = document.createElement('div')
bar.getBoundingClientRect = box(0, 0, 800, 40)
const drops = vi.fn()
const tabDrag = useTabDrag(ref(bar), drops)
const paneDrag = usePaneDrag()
const { hover } = usePaneDrop()

beforeEach(() => {
  vi.useFakeTimers()
  document.elementsFromPoint = elementsAt
  tabs.value = [makeTab('A', 'a1', 'a2'), makeTab('B', 'b1')]
  activeKey.value = 'A'
  activeKey.value = 'B'
  Object.values(spies).forEach((s) => s.mockClear())
  drops.mockClear()
})
afterEach(() => {
  vi.runAllTimers()
  vi.useRealTimers()
  tabs.value = []
  activeKey.value = null
})

describe('dragging a tab', () => {
  it('the visible tab makes room for the one before it and joins it on the chosen side', () => {
    tabDrag.down(press(), tabs.value[1]!)
    send('pointermove', ...LEFT)
    expect(activeKey.value).toBe('A')
    expect(hover.value).toMatchObject({ paneKey: 'a1', edge: 'left', moves: true })
    expect(tabDrag.drag.value!.torn).toBe(false)
    send('pointerup', ...LEFT)
    expect(spies.mergeTab).toHaveBeenCalledWith(tabs.value[1], tabs.value[0], 'a1', 'left')
    expect(hover.value).toBeNull()
    expect(drops).not.toHaveBeenCalled()
  })

  it('Escape shows the tab from before again and does nothing', () => {
    tabDrag.down(press(), tabs.value[1]!)
    send('pointermove', ...TOP)
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    send('pointerup', ...TOP)
    expect([activeKey.value, hover.value, tabDrag.drag.value]).toEqual(['B', null, null])
    expect(spies.mergeTab).not.toHaveBeenCalled()
  })

  it('without a tab that has room it opens a window, as it does outside of this one', () => {
    tabs.value = [makeTab('A', 'a1', 'a2', 'a3', 'a4'), tabs.value[1]!]
    tabDrag.down(press(), tabs.value[1]!)
    send('pointermove', ...LEFT)
    expect([activeKey.value, tabDrag.drag.value!.torn]).toEqual(['B', true])
    send('pointerup', ...LEFT)
    expect(drops).toHaveBeenCalledTimes(1)
  })

  it('back on the bar it does nothing', () => {
    tabDrag.down(press(), tabs.value[1]!)
    send('pointermove', ...LEFT)
    send('pointermove', 150, 20)
    send('pointerup', 150, 20)
    expect(activeKey.value).toBe('B')
    expect(spies.mergeTab).not.toHaveBeenCalled()
    expect(drops).not.toHaveBeenCalled()
  })
})

describe('dragging a pane', () => {
  beforeEach(() => (activeKey.value = 'A'))

  it('goes to a side of another pane, not of itself', () => {
    const [tab] = tabs.value
    paneDrag.down(press(), tab!, tab!.panes[0]!)
    send('pointermove', ...TOP)
    expect(paneDrag.drag.value).toMatchObject({ target: null, full: false })
    send('pointerup', ...TOP)
    expect(spies.movePane).not.toHaveBeenCalled()

    paneDrag.down(press(), tab!, tab!.panes[1]!)
    send('pointermove', ...TOP)
    send('pointerup', ...TOP)
    expect(spies.movePane).toHaveBeenCalledWith(tab, tab!.panes[1], tab, 'a1', 'top')
  })

  it('a full tab still lets its own panes change places', () => {
    tabs.value = [makeTab('A', 'a1', 'a2', 'a3', 'a4')]
    paneDrag.down(press(), tabs.value[0]!, tabs.value[0]!.panes[3]!)
    send('pointermove', ...LEFT)
    expect(paneDrag.drag.value).toMatchObject({ target: { paneKey: 'a1', edge: 'left' }, full: false })
    send('pointerup', ...LEFT)
  })

  it('held over another tab it shows that tab and can be dropped there', () => {
    const [a, b] = tabs.value
    paneDrag.down(press(), a!, a!.panes[1]!)
    send('pointermove', 150, 20)
    expect(activeKey.value).toBe('A')
    vi.advanceTimersByTime(TAB_HOVER_MS)
    expect(activeKey.value).toBe('B')
    send('pointermove', ...LEFT)
    send('pointerup', ...LEFT)
    expect(spies.movePane).toHaveBeenCalledWith(a, a!.panes[1], b, 'b1', 'left')
    expect(activeKey.value).toBe('B')
  })

  it('on the tab bar it gets a tab of its own, outside a window', () => {
    const [tab] = tabs.value
    paneDrag.down(press(), tab!, tab!.panes[1]!)
    send('pointermove', 500, 20)
    expect(paneDrag.drag.value!.way).toBe('tab')
    send('pointerup', 500, 20)
    expect(spies.detachPane).toHaveBeenCalledWith(tab, tab!.panes[1])
    expect(spies.dropTab).not.toHaveBeenCalled()

    paneDrag.down(press(), tab!, tab!.panes[1]!)
    send('pointermove', -50, 200)
    expect(paneDrag.drag.value!.way).toBe('window')
    send('pointerup', -50, 200)
    expect(spies.dropTab).toHaveBeenCalledWith({ key: 'own' }, -50, 200)
  })

  it('a pane that was closed during the drag goes nowhere', () => {
    const [tab] = tabs.value
    paneDrag.down(press(), tab!, tab!.panes[1]!)
    send('pointermove', ...LEFT)
    tab!.panes.splice(1, 1)
    send('pointerup', ...LEFT)
    expect(spies.movePane).not.toHaveBeenCalled()
  })
})
