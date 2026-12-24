import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, h, nextTick, ref, type App } from 'vue'
import { createI18n } from 'vue-i18n'
import { messages } from '../../i18n/locales'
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

import { useSftpFollow } from '../../composables/sftp/follow'
import { SHELL_SNIPPETS } from '../../models/shellIntegration'
import SftpPanel from './SftpPanel.vue'

const enSftp = messages.en.sftp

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

describe('SftpPanel following the terminal', () => {
  const cwd = ref<string | null>(null)
  const onTerminal = vi.fn()
  const { setFollow, follow } = useSftpFollow()
  const shown = () => [...host.querySelectorAll('.crumb')].at(-1)?.getAttribute('title')
  const listed = () => mocks.api.sftpList.mock.calls.map((c) => c[1])
  const button = (label: string) => host.querySelector<HTMLButtonElement>(`button[aria-label="${label}"]`)!

  function mountFollowing() {
    const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { sftp: enSftp } } })
    host = document.createElement('div')
    document.body.appendChild(host)
    app = createApp({ render: () => h(SftpPanel, { sid: 's1', title: 'prod', cwd: cwd.value, onTerminal }) })
    app.use(i18n)
    app.mount(host)
  }

  beforeEach(() => {
    cwd.value = null
    setFollow(false)
    onTerminal.mockClear()
  })
  afterEach(() => setFollow(false))

  it('stays where it is until following is switched on, then goes to the folder of the shell', async () => {
    cwd.value = '/srv'
    mountFollowing()
    await flush()
    expect(shown()).toBe('/home/u')
    button(enSftp.follow.toggle).click()
    await flush()
    expect(follow.value).toBe(true)
    expect(shown()).toBe('/srv')
    cwd.value = '/srv/app'
    await flush()
    expect(shown()).toBe('/srv/app')
  })

  it('a flood of reports makes one listing at a time and ends in the last folder', async () => {
    setFollow(true)
    mountFollowing()
    await flush()
    let release!: (v: SftpEntry[]) => void
    mocks.api.sftpList.mockClear()
    mocks.api.sftpList.mockImplementationOnce(() => new Promise((r) => (release = r)))
    cwd.value = '/d0'
    await flush()
    for (let i = 1; i <= 50; i++) {
      cwd.value = `/d${i}`
      await nextTick()
    }
    expect(listed()).toEqual(['/d0'])
    release([])
    await flush()
    expect(listed()).toEqual(['/d0', '/d50'])
    expect(shown()).toBe('/d50')
  })

  it('leaves a folder the user opened alone until the shell moves', async () => {
    setFollow(true)
    cwd.value = '/srv'
    mountFollowing()
    await flush()
    button(enSftp.nav.home).click()
    await flush()
    expect(shown()).toBe('/home/u')
    cwd.value = '/etc'
    await flush()
    expect(shown()).toBe('/etc')
  })

  it('waits while a question is open', async () => {
    setFollow(true)
    mountFollowing()
    await flush()
    host.querySelectorAll<HTMLElement>('[role="option"]')[1]!.click()
    host.querySelector('[role="listbox"]')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Delete', bubbles: true }))
    await flush()
    cwd.value = '/srv'
    await flush()
    expect(shown()).toBe('/home/u')
    host.querySelector<HTMLElement>('[role="alertdialog"] .btn:not(.primary)')!.click()
    await flush()
    expect(shown()).toBe('/srv')
  })

  it('a folder that cannot be opened is a note, not an error, and the panel stays', async () => {
    setFollow(true)
    mountFollowing()
    await flush()
    mocks.api.sftpList.mockRejectedValueOnce(new Error('permission denied'))
    cwd.value = '/root'
    await flush()
    expect(host.querySelector('.banner')).toBeNull()
    expect(host.textContent).toContain(enSftp.follow.unreachable)
    expect(shown()).toBe('/home/u')
  })

  it('says what to do when the shell reports nothing, and can be switched off there', async () => {
    setFollow(true)
    mountFollowing()
    await flush()
    const hint = () => host.querySelector('[role="note"]')
    expect(hint()?.textContent).toContain(enSftp.follow.hint)
    expect(SHELL_SNIPPETS.bash).toContain('PROMPT_COMMAND')
    expect(SHELL_SNIPPETS.zsh).toContain('add-zsh-hook precmd')
    cwd.value = '/home/u'
    await flush()
    expect(hint()).toBeNull()
    cwd.value = null
    await flush()
    ;[...hint()!.querySelectorAll('button')].at(-1)!.click()
    await flush()
    expect(follow.value).toBe(false)
    expect(hint()).toBeNull()
  })

  it('offers "Open in terminal" for a folder and for the folder on screen, not for a file', async () => {
    mountFollowing()
    await flush()
    const list = host.querySelector<HTMLElement>('[role="listbox"]')!
    const item = () => [...host.querySelectorAll<HTMLElement>('[role="menuitem"]')].find((b) => b.textContent?.trim() === enSftp.menu.openInTerminal)
    const openMenu = async () => {
      list.dispatchEvent(new KeyboardEvent('keydown', { key: 'ContextMenu', bubbles: true }))
      await flush()
    }
    await openMenu()
    item()!.click()
    expect(onTerminal).toHaveBeenLastCalledWith('/home/u')
    host.querySelectorAll<HTMLElement>('[role="option"]')[0]!.click()
    await openMenu()
    item()!.click()
    expect(onTerminal).toHaveBeenLastCalledWith('/home/u/docs')
    host.querySelectorAll<HTMLElement>('[role="option"]')[1]!.click()
    await openMenu()
    expect(item()).toBeUndefined()
  })
})
