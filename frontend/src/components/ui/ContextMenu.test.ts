import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick, type App } from 'vue'
import { useContextMenu } from '../../composables/useContextMenu'
import ContextMenu from './ContextMenu.vue'

const menu = useContextMenu()
const entries = [{ id: 'a', label: 'A' }]
let app: App
let plus: HTMLButtonElement
const split = vi.fn()

/** A press and a click of the mouse, as the browser sends them. */
async function click(el: HTMLElement) {
  el.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
  await nextTick()
  el.dispatchEvent(new MouseEvent('click', { bubbles: true }))
  await nextTick()
}

beforeEach(() => {
  const host = document.createElement('div')
  plus = document.createElement('button')
  plus.append(document.createElement('svg')) // the press lands on the icon
  document.body.append(host, plus)
  app = createApp(ContextMenu)
  app.mount(host)
})
afterEach(() => {
  menu.close()
  app.unmount()
  document.body.innerHTML = ''
  split.mockClear()
})

describe('ContextMenu', () => {
  it('the button that opened the menu closes it, and opens it again after that', async () => {
    plus.addEventListener('click', () => menu.openBelow(plus, entries))
    const icon = plus.firstElementChild as HTMLElement
    await click(icon)
    expect(menu.state.value).not.toBeNull()
    await click(icon)
    expect(menu.state.value).toBeNull()
    await click(icon)
    expect(menu.state.value).not.toBeNull()
    plus.click() // by keyboard there is no press before the click
    expect(menu.state.value).toBeNull()
  })

  it('a press elsewhere closes the menu, and the button then opens it at once', async () => {
    plus.addEventListener('click', () => menu.openBelow(plus, entries))
    await click(plus)
    await click(document.body)
    expect(menu.state.value).toBeNull()
    await click(plus)
    expect(menu.state.value).not.toBeNull()
  })

  it('a press that does something else on the button does not swallow the next request', async () => {
    plus.addEventListener('click', split)
    plus.addEventListener('contextmenu', () => menu.openBelow(plus, entries))
    plus.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true }))
    await click(plus)
    expect(split).toHaveBeenCalledTimes(1)
    expect(menu.state.value).toBeNull()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'F10', shiftKey: true }))
    plus.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true }))
    expect(menu.state.value).not.toBeNull()
  })
})