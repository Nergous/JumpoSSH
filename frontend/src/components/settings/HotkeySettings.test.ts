import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { createApp, nextTick, type App } from 'vue'
import { createI18n } from 'vue-i18n'
import { reloadHotkeys, useHotkeyBindings } from '../../composables/useHotkeyBindings'
import { HOTKEYS_KEY } from '../../models/hotkeyConfig'
import { en } from '../../i18n/en'
import { ru } from '../../i18n/ru'
import { HOTKEYS } from '../../models/hotkeys'
import HotkeySettings from './HotkeySettings.vue'

let app: App | null = null
let host: HTMLElement

function mount() {
  const i18n = createI18n({ legacy: false, locale: 'en', fallbackLocale: 'en', messages: { en, ru } })
  host = document.createElement('div')
  document.body.appendChild(host)
  app = createApp(HotkeySettings)
  app.use(i18n)
  app.mount(host)
}

const flush = async () => {
  await nextTick()
  await nextTick()
}
const row = (id: string) => host.querySelector<HTMLElement>(`tr[data-action="${id}"]`)!
const keysOf = (id: string) => row(id).querySelector('kbd, .none')!.textContent
const press = (code: string, mods: KeyboardEventInit = {}) =>
  window.dispatchEvent(new KeyboardEvent('keydown', { code, key: '', bubbles: true, cancelable: true, ...mods }))
const change = async (id: string) => {
  host.querySelector<HTMLElement>(`[data-change="${id}"]`)!.click()
  await flush()
}

beforeEach(() => {
  localStorage.clear()
  reloadHotkeys()
})

afterEach(() => {
  app?.unmount()
  app = null
  host.remove()
  localStorage.clear()
  reloadHotkeys()
})

describe('HotkeySettings', () => {
  it('lists every action with its current combination', async () => {
    mount()
    await flush()
    expect([...host.querySelectorAll<HTMLElement>('tr[data-action]')].map((r) => r.dataset.action)).toEqual(HOTKEYS.map((d) => d.id))
    expect(keysOf('terminal.search')).toBe('Ctrl+Shift+S')
    expect(keysOf('tab.goto')).toBe('Alt+1…9')
    expect(keysOf('help.open')).toBe('F1')
  })

  it('captures a new combination, saves it and leaves capture mode', async () => {
    mount()
    await flush()
    await change('tab.close')
    expect(row('tab.close').textContent).toContain('Press the new combination')
    press('KeyK', { ctrlKey: true, altKey: true })
    await flush()
    // Ctrl+Alt+letter is an AltGr combination: refused with a reason, capture continues
    expect(host.querySelector('[role="alert"]')!.textContent).toContain('AltGr')
    press('ArrowLeft', { ctrlKey: true, altKey: true })
    await flush()
    expect(keysOf('tab.close')).toBe('Ctrl+Alt+Left')
    expect(host.querySelector('[role="alert"]')).toBeNull()
    expect(JSON.parse(localStorage.getItem(HOTKEYS_KEY)!)).toEqual({ 'tab.close': 'Ctrl+Alt+Left' })
    expect(host.querySelector('[data-change="tab.close"]')).not.toBeNull()
  })

  it('cancels with Escape without changing anything', async () => {
    mount()
    await flush()
    await change('tab.close')
    const e = new KeyboardEvent('keydown', { code: 'Escape', key: 'Escape', bubbles: true, cancelable: true })
    window.dispatchEvent(e)
    await flush()
    expect(e.defaultPrevented).toBe(true)
    expect(keysOf('tab.close')).toBe('Ctrl+Shift+W')
    expect(localStorage.getItem(HOTKEYS_KEY)).toBeNull()
    expect(host.querySelector('[data-change="tab.close"]')).not.toBeNull()
  })

  it('removes the hotkey with Backspace or Delete', async () => {
    mount()
    await flush()
    await change('help.open')
    press('Backspace')
    await flush()
    expect(keysOf('help.open')).toBe('None')
    expect(JSON.parse(localStorage.getItem(HOTKEYS_KEY)!)).toEqual({ 'help.open': null })
    await change('split.down')
    press('Delete')
    await flush()
    expect(keysOf('split.down')).toBe('None')
  })

  it('refuses combinations without Ctrl or Alt and the ones the shell needs', async () => {
    mount()
    await flush()
    await change('tab.close')
    press('KeyK')
    await flush()
    expect(host.querySelector('[role="alert"]')!.textContent).toContain('Ctrl or Alt')
    press('KeyC', { ctrlKey: true })
    await flush()
    expect(host.querySelector('[role="alert"]')!.textContent).toContain('terminal needs')
    press('F5')
    await flush()
    expect(host.querySelector('[role="alert"]')!.textContent).toContain('window uses')
    expect(row('tab.close').textContent).toContain('Press the new combination') // still waiting
    expect(localStorage.getItem(HOTKEYS_KEY)).toBeNull()
    press('F2')
    await flush()
    expect(keysOf('tab.close')).toBe('F2')
  })

  it('waits while only modifiers are held', async () => {
    mount()
    await flush()
    await change('tab.close')
    press('ControlLeft', { ctrlKey: true })
    await flush()
    expect(row('tab.close').querySelector('.capture')!.textContent).toBe('Ctrl+')
    expect(host.querySelector('[role="alert"]')).toBeNull()
    expect(localStorage.getItem(HOTKEYS_KEY)).toBeNull()
  })

  it('shows a conflict and offers to swap or cancel; nothing is saved silently', async () => {
    mount()
    await flush()
    await change('tab.close')
    press('KeyF', { ctrlKey: true, shiftKey: true })
    await flush()
    const alert = host.querySelector('[role="alert"]')!
    expect(alert.textContent).toContain('Ctrl+Shift+F is already used by')
    expect(alert.textContent).toContain('Show or hide the file manager')
    expect(keysOf('tab.close')).toBe('Ctrl+Shift+W')
    expect(keysOf('files.toggle')).toBe('Ctrl+Shift+F')
    expect(localStorage.getItem(HOTKEYS_KEY)).toBeNull()

    host.querySelector<HTMLElement>('[data-swap]')!.click()
    await flush()
    expect(keysOf('tab.close')).toBe('Ctrl+Shift+F')
    expect(keysOf('files.toggle')).toBe('Ctrl+Shift+W')
    expect(host.querySelector('[role="alert"]')).toBeNull()
  })

  it('cancels a conflict and keeps the old combinations', async () => {
    mount()
    await flush()
    await change('tab.close')
    press('KeyF', { ctrlKey: true, shiftKey: true })
    await flush()
    const cancel = [...host.querySelectorAll<HTMLElement>('.acts-row button')].find((b) => !b.hasAttribute('data-swap'))!
    cancel.click()
    await flush()
    expect(host.querySelector('[role="alert"]')).toBeNull()
    expect(keysOf('tab.close')).toBe('Ctrl+Shift+W')
    expect(keysOf('files.toggle')).toBe('Ctrl+Shift+F')
  })

  it('resets one action and all of them', async () => {
    useHotkeyBindings().assign('tab.close', { code: 'ArrowLeft', key: 'arrowleft', ctrl: true, alt: true, shift: false })
    useHotkeyBindings().assign('help.open', null)
    mount()
    await flush()
    expect(keysOf('tab.close')).toBe('Ctrl+Alt+Left')
    const resetButton = (id: string) => row(id).querySelectorAll<HTMLButtonElement>('button')[1]!
    expect(resetButton('settings.open').disabled).toBe(true)
    resetButton('tab.close').click()
    await flush()
    expect(keysOf('tab.close')).toBe('Ctrl+Shift+W')
    expect(keysOf('help.open')).toBe('None')
    const all = [...host.querySelectorAll<HTMLButtonElement>('.foot button')][0]!
    expect(all.disabled).toBe(false)
    all.click()
    await flush()
    expect(keysOf('help.open')).toBe('F1')
    expect(all.disabled).toBe(true)
    expect(localStorage.getItem(HOTKEYS_KEY)).toBeNull()
  })

  it('stops capturing when the component goes away', async () => {
    mount()
    await flush()
    await change('tab.close')
    app!.unmount()
    app = null
    const e = new KeyboardEvent('keydown', { code: 'Escape', key: 'Escape', bubbles: true, cancelable: true })
    window.dispatchEvent(e)
    expect(e.defaultPrevented).toBe(false)
  })
})
