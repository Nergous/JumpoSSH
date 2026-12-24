import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick, type App } from 'vue'

const mocks = vi.hoisted(() => ({ installUpdate: vi.fn(async (_force: boolean) => {}) }))
vi.mock('../../api', () => ({
  api: { installUpdate: mocks.installUpdate, checkUpdate: vi.fn() },
  errorText: (e: unknown) => String(e instanceof Error ? e.message : e),
  onEvent: () => () => {},
}))
vi.mock('../../composables/useSessions', async () => {
  const { ref } = await import('vue')
  return { useSessions: () => ({ connectedCount: ref(0) }) }
})

import { useUpdates } from '../../composables/useUpdates'
import { i18n } from '../../i18n'
import UpdateDialog from './UpdateDialog.vue'

const u = useUpdates()
let app: App | null = null
let host: HTMLElement

const button = (key: string) => [...host.querySelectorAll<HTMLButtonElement>('footer button')].find((b) => b.textContent?.trim() === i18n.global.t(key))!
const cross = () => host.querySelector<HTMLButtonElement>('button.close')

/** Everything a user can try to close the dialog with. */
async function tryToClose() {
  cross()?.click()
  button('update.later').click()
  host.querySelector('.scrim')!.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
  host.querySelector('[role="dialog"]')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
  await nextTick()
}

beforeEach(async () => {
  i18n.global.locale.value = 'en'
  mocks.installUpdate.mockClear()
  u.progress.value = null
  u.info.value = { available: true, current: '1.0.0', version: '1.1.0', notes: '', configured: true, canInstall: true, sessions: 0 }
  u.open()
  host = document.createElement('div')
  document.body.appendChild(host)
  // A listener of the parent falls through to the panel: it must not get around the block.
  app = createApp(UpdateDialog, { onClose: u.close })
  app.use(i18n)
  app.mount(host)
  await nextTick()
})
afterEach(() => {
  app?.unmount()
  app = null
  host.remove()
})

describe('UpdateDialog', () => {
  it('closes while nothing is being installed', async () => {
    cross()!.click()
    expect(u.dialogOpen.value).toBe(false)
  })

  it.each(['downloading', 'applying', 'restarting'] as const)('cannot be closed or started again while %s', async (state) => {
    button('update.install').click()
    u.progress.value = { state, done: 1, total: 2, message: '' }
    await nextTick()
    expect(button('update.install').disabled).toBe(true)
    expect(button('update.later').disabled).toBe(true)
    expect(cross()).toBeNull()
    await tryToClose()
    button('update.install').click()
    await u.install(0)
    expect(u.dialogOpen.value).toBe(true)
    expect(mocks.installUpdate).toHaveBeenCalledTimes(1)
  })

  it('can be closed or tried again after a failure', async () => {
    u.progress.value = { state: 'error', done: 0, total: 0, message: 'no network' }
    await nextTick()
    expect(button('update.install').disabled).toBe(false)
    expect(cross()).not.toBeNull()
    button('update.later').click()
    expect(u.dialogOpen.value).toBe(false)
    expect(u.progress.value).toBeNull()
  })
})
