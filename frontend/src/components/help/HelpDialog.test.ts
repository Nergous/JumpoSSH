import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { createApp, nextTick, type App } from 'vue'
import { createI18n } from 'vue-i18n'
import { reloadHotkeys, useHotkeyBindings } from '../../composables/useHotkeyBindings'
import { HELP_SECTION_IDS } from '../../models/helpModel'
import { helpDocs } from '../../i18n/help'
import { messages } from '../../i18n/locales'
import type { Lang } from '../../i18n/schema'
import { HOTKEYS, parseCombo } from '../../models/hotkeys'
import HelpDialog from './HelpDialog.vue'

let app: App | null = null
let host: HTMLElement

function mount(locale: Lang = 'en', onClose = () => {}) {
  const i18n = createI18n({ legacy: false, locale, fallbackLocale: 'en', messages })
  host = document.createElement('div')
  document.body.appendChild(host)
  app = createApp(HelpDialog, { onClose })
  app.use(i18n)
  app.mount(host)
}

const tabs = () => [...host.querySelectorAll<HTMLElement>('[role="tab"]')]
const flush = async () => {
  await nextTick()
  await nextTick()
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

describe('HelpDialog', () => {
  it('lists every section as a tab and shows the first one', async () => {
    mount()
    await flush()
    expect(tabs().map((t) => t.dataset.topic)).toEqual([...HELP_SECTION_IDS])
    expect(tabs().map((t) => t.textContent!.trim())).toEqual(helpDocs.en.map((s) => s.title))
    expect(tabs()[0]!.getAttribute('aria-selected')).toBe('true')
    expect(host.querySelector('[role="tabpanel"] h3')!.textContent).toBe(helpDocs.en[0]!.title)
    expect(host.querySelector('[role="dialog"]')!.getAttribute('aria-label')).toBe('Help')
  })

  it('shows the Russian documentation when the language is Russian', async () => {
    mount('ru')
    await flush()
    expect(tabs().map((t) => t.textContent!.trim())).toEqual(helpDocs.ru!.map((s) => s.title))
  })

  it('shows the English documentation, and says so, when a language has none', async () => {
    mount('de')
    await flush()
    expect(helpDocs.de).toBeUndefined()
    expect(tabs().map((t) => t.textContent!.trim())).toEqual(helpDocs.en.map((s) => s.title))
    expect(host.querySelector('.untranslated')!.textContent).toBe(messages.de.help.untranslated)
    expect(host.querySelector('.help')!.getAttribute('lang')).toBe('en')
  })

  it('renders every section with a body, in both languages, without raw markup', async () => {
    for (const lang of ['en', 'ru'] as const) {
      mount(lang)
      await flush()
      for (const tab of tabs()) {
        tab.click()
        await flush()
        const page = host.querySelector('[role="tabpanel"]')!
        expect(page.querySelectorAll('p, li, td, th').length, `${lang}/${tab.dataset.topic}`).toBeGreaterThan(0)
        expect(page.textContent, `${lang}/${tab.dataset.topic}`).not.toMatch(/\*\*|%[a-z]+\.[a-z]/)
        expect(page.querySelector('script, img, iframe'), tab.dataset.topic).toBeNull()
      }
      app!.unmount()
      app = null
      host.remove()
    }
  })

  it('switches the topic on click and with the arrow keys', async () => {
    mount()
    await flush()
    tabs()[2]!.click()
    await flush()
    expect(host.querySelector('[role="tabpanel"] h3')!.textContent).toBe(helpDocs.en[2]!.title)
    expect(tabs()[2]!.getAttribute('aria-selected')).toBe('true')
    expect(tabs()[2]!.tabIndex).toBe(0)
    expect(tabs()[0]!.tabIndex).toBe(-1)

    const list = host.querySelector('[role="tablist"]')!
    list.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    await flush()
    expect(host.querySelector('[role="tabpanel"] h3')!.textContent).toBe(helpDocs.en[3]!.title)
    list.dispatchEvent(new KeyboardEvent('keydown', { key: 'End', bubbles: true }))
    await flush()
    expect(host.querySelector('[role="tabpanel"] h3')!.textContent).toBe(helpDocs.en[helpDocs.en.length - 1]!.title)
    list.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    await flush()
    expect(host.querySelector('[role="tabpanel"] h3')!.textContent).toBe(helpDocs.en[0]!.title)
    list.dispatchEvent(new KeyboardEvent('keydown', { key: 'Home', bubbles: true }))
    await flush()
    expect(tabs()[0]!.getAttribute('aria-selected')).toBe('true')
  })

  it('renders a hotkey table row for every registered action', async () => {
    mount()
    await flush()
    host.querySelector<HTMLElement>('[data-topic="hotkeys"]')!.click()
    await flush()
    const rows = [...host.querySelectorAll<HTMLElement>('tr[data-action]')]
    expect(rows.map((r) => r.dataset.action)).toEqual(HOTKEYS.map((d) => d.id))
    const row = (id: string) => host.querySelector(`tr[data-action="${id}"]`)!
    expect(row('terminal.search').querySelector('kbd')!.textContent).toBe('Ctrl+Shift+S')
    expect(row('tab.goto').querySelector('kbd')!.textContent).toBe('Alt+1…9')
    expect(row('help.open').querySelector('kbd')!.textContent).toBe('F1')
  })

  it('shows the current bindings, not the defaults, and follows later changes', async () => {
    useHotkeyBindings().assign('terminal.search', parseCombo('Ctrl+Alt+Left'))
    useHotkeyBindings().assign('help.open', null)
    mount()
    await flush()
    host.querySelector<HTMLElement>('[data-topic="hotkeys"]')!.click()
    await flush()
    const row = (id: string) => host.querySelector(`tr[data-action="${id}"]`)!
    expect(row('terminal.search').querySelector('kbd')!.textContent).toBe('Ctrl+Alt+Left')
    expect(row('terminal.search').querySelector('.dim')!.textContent).toBe('Ctrl+Shift+S')
    expect(row('help.open').querySelector('kbd')!.textContent).toBe('None')

    useHotkeyBindings().resetAll()
    await flush()
    expect(row('terminal.search').querySelector('kbd')!.textContent).toBe('Ctrl+Shift+S')
  })

  it('quotes the current hotkey inside the text', async () => {
    useHotkeyBindings().assign('terminal.search', parseCombo('Ctrl+Alt+Left'))
    mount()
    await flush()
    host.querySelector<HTMLElement>('[data-topic="terminal"]')!.click()
    await flush()
    const keys = [...host.querySelectorAll('[role="tabpanel"] li kbd')].map((k) => k.textContent)
    expect(keys).toContain('Ctrl+Alt+Left')
    expect(keys).not.toContain('Ctrl+Shift+S')
  })

  it('closes with the button and with Escape, and traps focus inside', async () => {
    let closed = 0
    mount('en', () => closed++)
    await flush()
    expect(host.contains(document.activeElement)).toBe(true)
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    expect(closed).toBe(1)
    host.querySelector<HTMLElement>('footer .btn')!.click()
    expect(closed).toBe(2)
  })
})
