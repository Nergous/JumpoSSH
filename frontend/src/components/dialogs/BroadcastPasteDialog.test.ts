import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick, type App } from 'vue'

const mocks = vi.hoisted(() => ({ answerPaste: vi.fn() }))
vi.mock('../../composables/useBroadcast', () => ({ useBroadcast: () => ({ answerPaste: mocks.answerPaste }) }))

import { i18n } from '../../i18n'
import BroadcastPasteDialog from './BroadcastPasteDialog.vue'

let app: App | null = null
let host: HTMLElement

async function mount(data: string, lines: number, panes = 3) {
  host = document.createElement('div')
  document.body.appendChild(host)
  app = createApp(BroadcastPasteDialog, { question: { tabKey: 't', source: {}, data, lines, panes } })
  app.use(i18n)
  app.mount(host)
  await nextTick()
}

const byText = (text: string) => [...host.querySelectorAll<HTMLButtonElement>('button')].find((b) => b.textContent?.trim() === text)!

beforeEach(() => {
  i18n.global.locale.value = 'en'
  mocks.answerPaste.mockClear()
})
afterEach(() => {
  app?.unmount()
  app = null
  host.remove()
})

describe('BroadcastPasteDialog', () => {
  it('says how many panes and lines, shows the text and starts on the safe answer', async () => {
    await mount('\x1b[200~uptime\rreboot\r\x1b[201~', 2)
    const dialog = host.querySelector('[role="alertdialog"]')!
    expect(dialog.textContent).toContain(i18n.global.t('broadcast.paste.title', { n: 3 }))
    expect(dialog.textContent).toContain(i18n.global.t('broadcast.paste.text', { lines: 2 }))
    // The preview is the text itself: no paste marks, one line per command.
    expect(dialog.querySelector('pre')!.textContent).toBe('uptime\nreboot')
    expect(document.activeElement?.textContent?.trim()).toBe(i18n.global.t('prompt.cancel'))
  })

  it('shows control characters as a mark instead of letting them hide in the preview', async () => {
    await mount('echo ok\x08\x08\x1b[2Krm -rf x\r', 1)
    const text = host.querySelector('pre')!.textContent!
    expect(text).not.toMatch(/[\x00-\x08\x0b-\x1f]/)
    expect(text).toContain('\uFFFD')
    expect(host.querySelector('[role="alertdialog"]')!.textContent).toContain(i18n.global.t('broadcast.paste.one'))
  })

  it('answers with the button that was pressed', async () => {
    await mount('a\rb\r', 2)
    byText(i18n.global.t('broadcast.paste.here')).click()
    byText(i18n.global.t('broadcast.paste.all', { n: 3 })).click()
    byText(i18n.global.t('prompt.cancel')).click()
    expect(mocks.answerPaste.mock.calls.map((c) => c[0])).toEqual(['here', 'all', 'cancel'])
  })

  it('Escape is "cancel"', async () => {
    await mount('a\rb\r', 2)
    host.querySelector('[role="alertdialog"]')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await nextTick()
    expect(mocks.answerPaste).toHaveBeenCalledWith('cancel')
  })
})