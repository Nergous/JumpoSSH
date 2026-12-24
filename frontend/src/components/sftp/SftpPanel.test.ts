import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick, type App } from 'vue'
import { createI18n } from 'vue-i18n'
import { sftp } from '../../i18n/messages/sftp'
import type { SftpEntry } from '../../types'

const mocks = vi.hoisted(() => ({
  api: {
    sftpOpen: vi.fn(),
    sftpList: vi.fn(),
    sftpMkdir: vi.fn(),
    sftpRename: vi.fn(),
    sftpRemove: vi.fn(),
    sftpExists: vi.fn(),
    sftpPickDownload: vi.fn(),
    sftpPickUpload: vi.fn(),
    sftpDownload: vi.fn(),
    sftpUpload: vi.fn(),
    sftpCancel: vi.fn(),
  },
  drop: { callback: null as null | ((paths: string[]) => void), off: vi.fn() },
}))

vi.mock('../../api', () => ({
  api: mocks.api,
  errorText: (e: unknown) => String(e instanceof Error ? e.message : e),
  onEvent: vi.fn(() => () => {}),
  onFileDrop: vi.fn((cb: (paths: string[]) => void) => {
    mocks.drop.callback = cb
    return mocks.drop.off
  }),
}))

import SftpPanel from './SftpPanel.vue'

const enSftp = sftp.en

const entry = (name: string, extra: Partial<SftpEntry> = {}): SftpEntry => ({
  name,
  path: `/home/u/${name}`,
  size: 2048,
  mode: '-rw-r--r--',
  isDir: false,
  isLink: false,
  modTime: new Date(2025, 0, 2, 3, 4).getTime(),
  ...extra,
})

const flush = async () => {
  for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0))
  await nextTick()
}

let app: App | null = null
let host: HTMLElement

function mount(props = { sid: 's1', title: 'prod' }, onClose = vi.fn()) {
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { sftp: enSftp } } })
  host = document.createElement('div')
  document.body.appendChild(host)
  app = createApp(SftpPanel, { ...props, onClose })
  app.use(i18n)
  app.mount(host)
  return onClose
}

beforeEach(() => {
  for (const fn of Object.values(mocks.api)) fn.mockReset()
  mocks.api.sftpOpen.mockResolvedValue({ home: '/home/u' })
  mocks.api.sftpList.mockResolvedValue([entry('docs', { isDir: true, size: 0 }), entry('a.txt'), entry('link', { isLink: true })])
  mocks.api.sftpExists.mockResolvedValue([])
})

afterEach(() => {
  app?.unmount()
  app = null
  host.remove()
})

describe('SftpPanel', () => {
  it('lists the home directory with sizes, dates and breadcrumbs', async () => {
    mount()
    await flush()
    const rows = host.querySelectorAll('[role="option"]')
    expect([...rows].map((r) => r.querySelector('.name')?.textContent)).toEqual(['docs', 'a.txt', 'link'])
    expect(rows[1]!.textContent).toContain('2 KB')
    expect(rows[1]!.textContent).toContain('2025-01-02 03:04')
    expect([...host.querySelectorAll('.crumb')].map((c) => c.textContent)).toEqual(['/', 'home', 'u'])
    expect(host.querySelector('.heading-server')?.textContent).toBe('prod')
  })

  it('selects a row on click and opens a directory on double click', async () => {
    mount()
    await flush()
    const rows = () => host.querySelectorAll<HTMLElement>('[role="option"]')
    rows()[1]!.click()
    await nextTick()
    expect(rows()[1]!.getAttribute('aria-selected')).toBe('true')
    mocks.api.sftpList.mockResolvedValue([entry('x.md')])
    rows()[0]!.dispatchEvent(new MouseEvent('dblclick', { bubbles: true }))
    await flush()
    expect(mocks.api.sftpList).toHaveBeenLastCalledWith('s1', '/home/u/docs')
    expect(host.querySelectorAll('[role="option"]')).toHaveLength(1)
  })

  it('asks before deleting with the Delete key', async () => {
    mount()
    await flush()
    const list = host.querySelector<HTMLElement>('[role="listbox"]')!
    host.querySelectorAll<HTMLElement>('[role="option"]')[1]!.click()
    list.dispatchEvent(new KeyboardEvent('keydown', { key: 'Delete', bubbles: true }))
    await flush()
    expect(host.querySelector('[role="alertdialog"]')).not.toBeNull()
    expect(mocks.api.sftpRemove).not.toHaveBeenCalled()
    host.querySelector<HTMLElement>('.btn.primary')!.click()
    await flush()
    expect(mocks.api.sftpRemove).toHaveBeenCalledWith('s1', '/home/u/a.txt')
    expect(host.querySelector('[role="alertdialog"]')).toBeNull()
  })

  it('shows a failed listing as an alert with a working retry', async () => {
    mocks.api.sftpList.mockRejectedValueOnce(new Error('permission denied'))
    mount()
    await flush()
    expect(host.querySelector('[role="alert"]')?.textContent).toContain('permission denied')
    host.querySelector<HTMLElement>('.banner-btn')!.click()
    await flush()
    expect(host.querySelector('.banner')).toBeNull()
    expect(host.querySelectorAll('[role="option"]')).toHaveLength(3)
  })

  it('uploads dropped files after an overwrite confirmation', async () => {
    mount()
    await flush()
    mocks.api.sftpExists.mockResolvedValue(['/home/u/a.txt'])
    mocks.drop.callback!(['/tmp/a.txt'])
    await flush()
    expect(host.querySelector('[role="alertdialog"]')?.textContent).toContain('a.txt')
    expect(mocks.api.sftpUpload).not.toHaveBeenCalled()
    host.querySelector<HTMLElement>('.btn.primary')!.click()
    await flush()
    expect(mocks.api.sftpUpload).toHaveBeenCalledWith('s1', '/home/u', ['/tmp/a.txt'])
  })

  // The list, the toolbar and the menu are separate components: these keys cross from one to another.
  it('turns the path bar into an input on Ctrl+L in the list', async () => {
    mount()
    await flush()
    expect(host.querySelector('.pathbar.editing')).toBeNull()
    const list = host.querySelector<HTMLElement>('[role="listbox"]')!
    list.dispatchEvent(new KeyboardEvent('keydown', { key: 'l', ctrlKey: true, bubbles: true }))
    await flush()
    expect(host.querySelector('.pathbar.editing')).not.toBeNull()
  })

  it('opens the menu of the selection with the menu key and the blank menu without one', async () => {
    mount()
    await flush()
    const list = host.querySelector<HTMLElement>('[role="listbox"]')!
    const labels = () => [...host.querySelectorAll('[role="menuitem"]')].map((b) => b.textContent?.trim())
    list.dispatchEvent(new KeyboardEvent('keydown', { key: 'ContextMenu', bubbles: true }))
    await flush()
    expect(labels()).toContain(enSftp.menu.newFolder)
    expect(labels()).not.toContain(enSftp.menu.delete)

    host.querySelector<HTMLElement>('[role="menu"]')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flush()
    host.querySelectorAll<HTMLElement>('[role="option"]')[1]!.click()
    await nextTick()
    list.dispatchEvent(new KeyboardEvent('keydown', { key: 'F10', shiftKey: true, bubbles: true }))
    await flush()
    expect(labels()).toContain(enSftp.menu.delete)
    expect(labels()).toContain(enSftp.menu.rename)
    expect(labels()).not.toContain(enSftp.menu.newFolder)
  })

  it('emits close and unregisters the drop handler on unmount', async () => {
    const onClose = mount()
    await flush()
    host.querySelector<HTMLElement>('.head .ib:last-child')!.click()
    expect(onClose).toHaveBeenCalled()
    app!.unmount()
    app = null
    expect(mocks.drop.off).toHaveBeenCalled()
  })
})
