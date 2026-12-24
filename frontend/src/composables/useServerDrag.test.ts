import { beforeEach, describe, expect, it, vi } from 'vitest'
import { reactive } from 'vue'
import type { ServerView } from '../types'

// The composable only reads `active.value`: a plain holder stands for the ref.
const mocks = vi.hoisted(() => ({ insertPane: vi.fn((..._a: unknown[]) => true), active: { value: null as unknown } }))
vi.mock('./useSessions', () => ({
  MAX_PANES: 4,
  useSessions: () => ({ tabs: { value: [] }, active: mocks.active, insertPane: mocks.insertPane }),
}))

import { useServerDrag } from './useServerDrag'

const srv = (id: string): ServerView => ({
  id, name: id, host: 'h', user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false,
})

type FakeTab = { key: string; panes: { key: string }[] }
const tab = (...keys: string[]): FakeTab => reactive({ key: 't', panes: keys.map((key) => ({ key })) })

/** A pane element 400 x 200 at (100, 50) that the pointer is over. */
function paneEl(key: string): HTMLElement {
  const el = document.createElement('div')
  el.dataset.paneKey = key
  el.getBoundingClientRect = () => ({ left: 100, top: 50, right: 500, bottom: 250, width: 400, height: 200, x: 100, y: 50, toJSON: () => ({}) })
  const inner = document.createElement('canvas') // the pointer is over something inside the pane
  el.appendChild(inner)
  document.body.appendChild(el)
  return inner
}

const row = document.createElement('li')
row.setPointerCapture = vi.fn()
const ev = (type: string, x: number, y: number, extra: Record<string, unknown> = {}) =>
  ({ type, button: 0, isPrimary: true, pointerId: 1, clientX: x, clientY: y, target: row, currentTarget: row, ...extra }) as unknown as PointerEvent
/** The rest of a press is followed on the window. */
function send(type: string, x: number, y: number, pointerId = 1) {
  window.dispatchEvent(Object.assign(new MouseEvent(type, { clientX: x, clientY: y }), { pointerId }))
}

describe('useServerDrag', () => {
  const d = useServerDrag()
  let under: Element | null = null

  beforeEach(() => {
    vi.useFakeTimers()
    document.body.innerHTML = ''
    under = null
    document.elementsFromPoint = () => (under ? [under] : [])
    mocks.insertPane.mockClear()
    mocks.active.value = null
    d.swallowClick()
  })

  it('a press without a move is a click: nothing is dragged and nothing is swallowed', () => {
    d.down(ev('pointerdown', 10, 10), srv('db'))
    send('pointermove', 12, 11)
    expect(d.drag.value).toBeNull()
    send('pointerup', 12, 11)
    expect(d.swallowClick()).toBe(false)
    expect(mocks.insertPane).not.toHaveBeenCalled()
  })

  it('dropping a server on the right edge of a single pane splits the tab to the right', () => {
    const t = tab('p1')
    mocks.active.value = t
    under = paneEl('p1')
    d.down(ev('pointerdown', 10, 10), srv('db'))
    send('pointermove', 480, 150)
    expect(row.setPointerCapture).toHaveBeenCalledWith(1)
    expect(d.drag.value).toMatchObject({ server: { id: 'db' }, target: { paneKey: 'p1', edge: 'right' }, full: false })
    send('pointerup', 480, 150)
    expect(mocks.insertPane).toHaveBeenCalledWith(t, 'p1', 'right', expect.objectContaining({ id: 'db' }))
    expect(d.drag.value).toBeNull()
    // The click that follows the release does not also open the server in a new tab.
    expect(d.swallowClick()).toBe(true)
    expect(d.swallowClick()).toBe(false)
  })

  it('dropping on the top edge of a single pane puts the new pane above', () => {
    const t = tab('p1')
    mocks.active.value = t
    under = paneEl('p1')
    d.down(ev('pointerdown', 10, 10), srv('db'))
    send('pointermove', 300, 60)
    send('pointerup', 300, 60)
    expect(mocks.insertPane).toHaveBeenCalledWith(t, 'p1', 'top', expect.objectContaining({ id: 'db' }))
  })

  it('a tab that is already split takes the pane on any side as well', () => {
    const t = tab('p1', 'p2')
    mocks.active.value = t
    under = paneEl('p2')
    d.down(ev('pointerdown', 10, 10), srv('db'))
    send('pointermove', 110, 100)
    expect(d.drag.value!.target).toEqual({ paneKey: 'p2', edge: 'left' })
    send('pointerup', 110, 100)
    expect(mocks.insertPane).toHaveBeenCalledWith(t, 'p2', 'left', expect.objectContaining({ id: 'db' }))
  })

  it('a full tab is no target, and says so', () => {
    mocks.active.value = tab('p1', 'p2', 'p3', 'p4')
    under = paneEl('p1')
    d.down(ev('pointerdown', 10, 10), srv('db'))
    send('pointermove', 480, 150)
    expect(d.drag.value).toMatchObject({ target: null, full: true })
    send('pointerup', 480, 150)
    expect(mocks.insertPane).not.toHaveBeenCalled()
  })

  it('a drop outside the panes, without a tab, or on a pane of another tab does nothing', () => {
    d.down(ev('pointerdown', 10, 10), srv('db'))
    send('pointermove', 480, 150) // no tab at all
    expect(d.drag.value).toMatchObject({ target: null, full: false })
    send('pointerup', 480, 150)

    mocks.active.value = tab('p1')
    under = paneEl('other') // an element of a tab that is not the visible one
    d.down(ev('pointerdown', 10, 10), srv('db'))
    send('pointermove', 480, 150)
    expect(d.drag.value!.target).toBeNull()
    send('pointerup', 480, 150)
    expect(mocks.insertPane).not.toHaveBeenCalled()
  })

  it('Escape and a cancelled pointer give the drag up', () => {
    mocks.active.value = tab('p1')
    under = paneEl('p1')
    d.down(ev('pointerdown', 10, 10), srv('db'))
    send('pointermove', 480, 150)
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(d.drag.value).toBeNull()
    send('pointerup', 480, 150) // the release after Escape
    expect(mocks.insertPane).not.toHaveBeenCalled()
    expect(d.swallowClick()).toBe(true)

    d.down(ev('pointerdown', 10, 10), srv('db'))
    send('pointermove', 480, 150)
    send('pointercancel', 480, 150)
    expect(d.drag.value).toBeNull()
    expect(mocks.insertPane).not.toHaveBeenCalled()
  })

  it('ignores the other mouse buttons, other pointers and a press on a button inside the row', () => {
    const star = document.createElement('button')
    row.appendChild(star)
    d.down(ev('pointerdown', 10, 10, { button: 2 }), srv('db'))
    d.down(ev('pointerdown', 10, 10, { target: star }), srv('db'))
    send('pointermove', 480, 150)
    expect(d.drag.value).toBeNull()
    d.down(ev('pointerdown', 10, 10), srv('db'))
    send('pointermove', 480, 150, 7)
    expect(d.drag.value).toBeNull()
    send('pointerup', 10, 10)
  })
})