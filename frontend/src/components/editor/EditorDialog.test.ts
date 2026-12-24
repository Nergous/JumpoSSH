import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick, type App } from 'vue'

const mocks = vi.hoisted(() => ({
  editableConfig: vi.fn(),
  saveConfig: vi.fn(async (_c: unknown) => {}),
}))
vi.mock('../../api', () => ({
  api: { editableConfig: mocks.editableConfig, saveConfig: mocks.saveConfig },
  errorText: (e: unknown) => (e instanceof Error ? e.message : String(e)),
  onEvent: () => () => {},
}))

import { i18n } from '../../i18n'
import EditorDialog from './EditorDialog.vue'

let app: App
let host: HTMLElement
const closed = vi.fn()
const settle = async () => {
  for (let i = 0; i < 8; i++) await Promise.resolve()
  await nextTick()
}
const find = <T extends HTMLElement = HTMLElement>(selector: string) => document.querySelector<T>(`#editor-panel-servers ${selector}`)!
async function enter(el: HTMLElement, init: KeyboardEventInit = {}) {
  const e = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true, ...init })
  el.dispatchEvent(e)
  await settle()
  return e
}
async function rename(text: string) {
  const el = find<HTMLInputElement>('.form input')
  el.value = text
  el.dispatchEvent(new Event('input'))
  await settle()
  return el
}

beforeEach(async () => {
  Element.prototype.scrollIntoView = () => {} // jsdom has none
  i18n.global.locale.value = 'en'
  closed.mockClear()
  mocks.saveConfig.mockReset().mockResolvedValue(undefined)
  mocks.editableConfig.mockResolvedValue({ servers: [{ id: 's', name: 'web', host: 'h', user: 'u', port: 22 }], groups: [], routes: [], defaultRoute: '', tagColors: {}, revision: 'r' })
  host = document.createElement('div')
  document.body.append(host)
  app = createApp(EditorDialog, { onClose: closed })
  app.use(i18n)
  app.mount(host)
  await settle()
})
afterEach(() => {
  app.unmount()
  document.body.innerHTML = ''
})

describe('Enter in the server editor', () => {
  it('saves what was typed and closes the editor', async () => {
    await enter(await rename('renamed'))
    expect(mocks.saveConfig).toHaveBeenCalledTimes(1)
    expect(mocks.saveConfig.mock.calls[0]![0]).toMatchObject({ revision: 'r', servers: [{ id: 's', name: 'renamed' }] })
    expect(closed).toHaveBeenCalledTimes(1)
  })

  it('saves from a check box and from the selected entry of the list, whose own click is not needed', async () => {
    await enter(find('input[type="checkbox"]'))
    expect((await enter(find('[role="option"]'))).defaultPrevented).toBe(true)
    expect(mocks.saveConfig).toHaveBeenCalledTimes(2)
  })

  it('leaves buttons, selects, the search box, a held key and an unfinished composition alone', async () => {
    for (const selector of ['.tool', 'button.delete', '[role="combobox"]', 'input[type="search"]']) await enter(find(selector))
    await enter(find('.form input'), { repeat: true })
    await enter(find('.form input'), { isComposing: true })
    expect(mocks.saveConfig).not.toHaveBeenCalled()
    expect(closed).not.toHaveBeenCalled()
  })

  it('stays open with the reason when the list is refused', async () => {
    mocks.saveConfig.mockRejectedValue(new Error('no host'))
    await enter(await rename(''))
    expect(closed).not.toHaveBeenCalled()
    expect(document.body.textContent).toContain('no host')
  })

  it('does not answer the question about unsaved changes', async () => {
    const field = await rename('renamed')
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await settle()
    expect(document.body.textContent).toContain(i18n.global.t('editor.discard.text'))
    await enter(field)
    expect(mocks.saveConfig).not.toHaveBeenCalled()
  })
})