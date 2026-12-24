// The way of a saved command from the list to the terminals, through the real composables; only Go and xterm are fakes.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, defineComponent, h, nextTick, type App } from 'vue'
import type { ServerView, Snippet } from '../../types'

const mocks = vi.hoisted(() => ({
  handlers: new Map<string, (p: unknown) => void>(),
  write: vi.fn(async (..._a: unknown[]) => {}),
  stored: [] as unknown[],
  saveSnippet: vi.fn(),
  deleteSnippet: vi.fn(async (_id: string) => {}),
}))
vi.mock('../../api', () => ({
  api: {
    connect: async () => {}, close: async () => {}, resize: async () => {}, ack: async () => {}, write: mocks.write,
    servers: vi.fn(async () => ({ servers: [], groups: [], routes: [], settings: {}, tagColors: {} })),
    snippets: async () => JSON.parse(JSON.stringify(mocks.stored)),
    saveSnippet: mocks.saveSnippet,
    deleteSnippet: mocks.deleteSnippet,
  },
  errorText: (e: unknown) => (e instanceof Error ? e.message : String(e)),
  onEvent: (name: string, handler: (p: unknown) => void) => {
    mocks.handlers.set(name, handler)
    return () => mocks.handlers.delete(name)
  },
}))
vi.mock('../../terminal/terminal', () => ({
  createTerminal: () => ({
    term: { rows: 24, cols: 80, options: {}, modes: { bracketedPasteMode: false }, write: (_d: unknown, cb?: () => void) => cb?.(), writeln() {}, onData() {}, onResize() {}, dispose() {}, focus: vi.fn() },
    fit: { fit: () => {} },
  }),
  attachTerminalKeys: () => {},
}))

import { i18n } from '../../i18n'
import { useAsk } from '../../composables/useAsk'
import { useBroadcast } from '../../composables/useBroadcast'
import { useServers } from '../../composables/useServers'
import { useSessions, type Pane, type Tab } from '../../composables/useSessions'
import { useSnippets } from '../../composables/useSnippets'
import { clearToasts, useToasts } from '../../composables/useToasts'
import SnippetPicker from './SnippetPicker.vue'
import SnippetsDialog from './SnippetsDialog.vue'
import SnippetSendDialog from './SnippetSendDialog.vue'

const t = i18n.global.t
const server = (id: string, extra: Partial<ServerView> = {}): ServerView => ({
  id, name: id, host: `${id}.lan`, user: 'root', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false, ...extra,
})
const snippet = (extra: Partial<Snippet> = {}): Snippet => ({ id: 'n1', name: 'Uptime', text: 'uptime', tags: [], run: true, confirm: false, servers: [], groups: [], steps: [], ...extra })

const sessions = useSessions()
const s = useSnippets()
const settle = async () => {
  for (let i = 0; i < 8; i++) await Promise.resolve()
  await nextTick()
}
const written = (p: Pane) => mocks.write.mock.calls.filter((c) => c[0] === p.sid).map((c) => c[1]).join('')

let off: () => void
let app: App | null = null
let host: HTMLElement
/** Shows what App.vue would show. */
function mount(closed = vi.fn()) {
  host = document.createElement('div')
  document.body.appendChild(host)
  app = createApp(
    defineComponent({
      render: () => [
        s.pickerOpen.value ? h(SnippetPicker) : null,
        s.managerOpen.value ? h(SnippetsDialog, { onClose: closed }) : null,
        s.request.value ? h(SnippetSendDialog, { request: s.request.value }) : null,
      ],
    }),
  )
  app.use(i18n)
  app.mount(host)
}
const button = (label: string) => [...host.querySelectorAll<HTMLButtonElement>('button')].find((b) => b.textContent?.trim() === label)!
const type = async (el: HTMLInputElement | HTMLTextAreaElement, value: string) => {
  el.value = value
  el.dispatchEvent(new Event('input', { bubbles: true }))
  await nextTick()
}

function open(...list: ServerView[]): Tab {
  useServers().servers.value = list
  sessions.openTab(list[0]!)
  const tab = sessions.active.value!
  for (const sv of list.slice(1)) sessions.split('right', sv)
  for (const p of tab.panes) mocks.handlers.get('term:state')!({ id: p.sid, state: 'connected', message: '' })
  tab.activePane = tab.panes[0]!.key
  return tab
}

beforeEach(() => {
  localStorage.clear()
  i18n.global.locale.value = 'en'
  mocks.write.mockClear()
  mocks.saveSnippet.mockReset()
  mocks.deleteSnippet.mockClear()
  mocks.stored = []
  s.list.value = []
  s.request.value = null
  s.remembered.clear()
  clearToasts()
  off = sessions.listen()
})
afterEach(async () => {
  useAsk().answer(null)
  s.pickerOpen.value = false
  s.managerOpen.value = false
  s.request.value = null
  app?.unmount()
  app = null
  host?.remove()
  for (const tab of [...sessions.tabs.value]) sessions.closeTab(tab)
  useServers().servers.value = []
  useServers().groups.value = []
  await settle()
  off()
})

describe('sending a snippet', () => {
  it('goes at once to the focused pane when there is nothing to ask', async () => {
    const tab = open(server('a'), server('b'))
    s.start(snippet())
    s.start(snippet({ text: 'ls {{host}} {{user}}', run: false }))
    await settle()
    expect(s.request.value).toBeNull()
    expect(written(tab.panes[0]!)).toBe('uptime\rls a.lan root')
    expect(written(tab.panes[1]!)).toBe('')
    expect(tab.panes[0]!.term.focus).toHaveBeenCalled()
  })

  it.each([
    ['a variable', snippet({ text: 'x {{service}}' }), {}],
    ['"always ask"', snippet({ confirm: true }), {}],
    ['a destructive command', snippet({ text: 'rm -rf x' }), {}],
    ['a production server', snippet(), { production: true }],
    ['several lines to paste where each would run', snippet({ text: 'a\nb', run: false }), {}],
  ])('asks first for %s', async (_name, sn, extra) => {
    open(server('a', extra))
    s.start(sn)
    await settle()
    expect(s.request.value).not.toBeNull()
    expect(mocks.write).not.toHaveBeenCalled()
  })

  it('says so without a connected terminal', () => {
    const tab = open(server('a'))
    mocks.handlers.get('term:state')!({ id: tab.panes[0]!.sid, state: 'closed', message: '' })
    s.start(snippet())
    expect(s.request.value).toBeNull()
    expect(useToasts().toasts.value.at(-1)?.text).toBe(t('snippets.noTerminal'))
  })

  it('while input is broadcast it is meant for all receivers, once each, after a question', async () => {
    const tab = open(server('a'), server('b'))
    await useBroadcast().turnOn(tab)
    s.start(snippet())
    mount()
    await settle()
    expect(mocks.write).not.toHaveBeenCalled()
    button(t('snippets.send.runMany', { n: 2 })).click()
    await settle()
    for (const p of tab.panes) expect(written(p)).toBe('uptime\r')
  })
})

describe('SnippetSendDialog', () => {
  it('needs every value, shows the result and remembers it for the next time', async () => {
    const tab = open(server('a'))
    s.start(snippet({ text: 'systemctl status {{service}} # {{host}}' }))
    mount()
    await settle()
    const field = host.querySelector<HTMLInputElement>('.vars input')!
    expect(document.activeElement).toBe(field)
    expect(button(t('snippets.send.run')).disabled).toBe(true)
    await type(field, 'nginx')
    expect(host.querySelector('pre')!.textContent).toBe('systemctl status nginx # a.lan')
    field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await settle()
    expect(written(tab.panes[0]!)).toBe('systemctl status nginx # a.lan\r')
    expect(s.request.value).toBeNull()
    s.start(snippet({ text: 'x {{service}}' }))
    await settle()
    expect(host.querySelector<HTMLInputElement>('.vars input')!.value).toBe('nginx')
  })

  it('hides a secret, does not show it in the preview and forgets it', async () => {
    const tab = open(server('a'))
    s.start(snippet({ text: 'login {{password}}' }))
    mount()
    await settle()
    const field = host.querySelector<HTMLInputElement>('.vars input')!
    expect(field.type).toBe('password')
    await type(field, 'hunter2')
    expect(host.textContent).not.toContain('hunter2')
    button(t('snippets.send.run')).click()
    await settle()
    expect(written(tab.panes[0]!)).toBe('login hunter2\r')
    expect(s.remembered.size).toBe(0)
  })

  it('a value can make a command destructive: Enter then does not send', async () => {
    open(server('a'))
    s.start(snippet({ text: 'sudo {{what}}' }))
    mount()
    await settle()
    const field = host.querySelector<HTMLInputElement>('.vars input')!
    await type(field, 'reboot')
    expect(host.textContent).toContain(t('snippets.send.destructive'))
    field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await settle()
    expect(mocks.write).not.toHaveBeenCalled()
    expect(document.activeElement?.textContent?.trim()).toBe(t('prompt.cancel'))
  })

  it('sends to a group of open panes, each with its own values', async () => {
    const tab = open(server('a', { group: 'g' }), server('b', { group: 'g' }), server('c', { production: true }))
    useServers().groups.value = [{ id: 'g', name: 'Web', route: '', color: '', production: false }]
    s.start(snippet({ text: 'ping {{host}}' }), true)
    mount()
    await settle()
    expect([...host.querySelectorAll<HTMLInputElement>('.panes input')].map((i) => i.checked)).toEqual([true, false, false])
    button(t('snippets.send.all')).click()
    await nextTick()
    expect(host.textContent).toContain(t('snippets.send.production', { names: 'c' }))
    button(t('snippets.send.group', { name: 'Web', n: 2 })).click()
    await nextTick()
    expect(host.querySelectorAll('pre')).toHaveLength(2)
    button(t('snippets.send.runMany', { n: 2 })).click()
    await settle()
    expect(tab.panes.map(written)).toEqual(['ping a.lan\r', 'ping b.lan\r', ''])
  })

  it('does not offer to paste lines that would run', async () => {
    const tab = open(server('a'))
    s.start(snippet({ text: 'a\nb', run: false }))
    mount()
    await settle()
    expect(button(t('snippets.send.paste')).disabled).toBe(true)
    expect(host.textContent).toContain(t('snippets.send.cannotPaste'))
    button(t('snippets.send.run')).click()
    await settle()
    expect(written(tab.panes[0]!)).toBe('a\rb\r')
  })

  it('leaves out a pane that lost its connection meanwhile', async () => {
    const tab = open(server('a'), server('b'))
    s.start(snippet({ confirm: true }))
    mount()
    await settle()
    mocks.handlers.get('term:state')!({ id: tab.panes[0]!.sid, state: 'closed', message: '' })
    await nextTick()
    expect(host.textContent).toContain(t('snippets.send.nobody'))
    expect(button(t('snippets.send.run')).disabled).toBe(true)
  })
})

describe('SnippetPicker', () => {
  it('offers the snippets of the server; Enter sends, Ctrl+Enter asks where to', async () => {
    const tab = open(server('a'))
    mocks.stored = [snippet({ id: '1', name: 'Disk', text: 'df -h' }), snippet({ id: '2', name: 'Only b', servers: ['b'] }), snippet({ id: '3', name: 'Memory', text: 'free -m', servers: ['a'] })]
    s.openPicker()
    mount()
    await settle()
    expect([...host.querySelectorAll('[role="option"] .name')].map((x) => x.textContent)).toEqual(['Disk', 'Memory'])
    const input = host.querySelector<HTMLInputElement>('[role="combobox"]')!
    await type(input, 'mem')
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await settle()
    expect(written(tab.panes[0]!)).toBe('free -m\r')
    expect(s.pickerOpen.value).toBe(false)

    s.openPicker()
    await settle()
    host.querySelector('[role="combobox"]')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', ctrlKey: true, bubbles: true }))
    await settle()
    expect(s.request.value?.snippet.name).toBe('Disk')
  })
})

describe('SnippetsDialog', () => {
  it('stores a new snippet and shows what Go says about a bad one', async () => {
    s.openManager()
    mount()
    await settle()
    button(t('snippets.edit.add')).click()
    await settle()
    const field = (sel: string) => host.querySelector<HTMLInputElement>(`.form ${sel}`)!
    await type(field('input'), 'Restart')
    await type(field('textarea'), 'PASSWORD=hunter22 x')
    expect(host.querySelector('.secret')).not.toBeNull()
    await type(field('textarea'), 'x {{service}}')
    expect(host.querySelector('.secret')).toBeNull()

    mocks.saveSnippet.mockRejectedValueOnce(new Error('too long'))
    host.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    await settle()
    expect(host.querySelector('.form [role="alert"]')?.textContent).toBe('too long')

    mocks.saveSnippet.mockImplementationOnce(async (x: Snippet) => {
      mocks.stored = [{ ...x, id: 'new', tags: [] }]
      return mocks.stored[0]
    })
    host.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    await settle()
    expect(mocks.saveSnippet.mock.lastCall![0]).toMatchObject({ id: '', name: 'Restart', text: 'x {{service}}', run: true, servers: [], groups: [] })
    expect(host.querySelector('.list .row.on .name')?.textContent).toBe('Restart')
  })

  it('refuses "only for some servers" without any: it would be offered everywhere', async () => {
    mocks.stored = [snippet()]
    s.openManager()
    mount()
    await settle()
    host.querySelector<HTMLElement>('.list .row')!.click()
    await settle()
    host.querySelectorAll<HTMLInputElement>('.form > .check input')[2]!.click()
    await nextTick()
    host.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    await settle()
    expect(mocks.saveSnippet).not.toHaveBeenCalled()
    expect(host.querySelector('.form [role="alert"]')?.textContent).toBe(t('snippets.edit.chooseWhere'))
  })

  it('asks before changes are lost and before a delete', async () => {
    mocks.stored = [snippet()]
    const closed = vi.fn()
    s.openManager()
    mount(closed)
    await settle()
    host.querySelector<HTMLElement>('.list .row')!.click()
    await settle()
    await type(host.querySelector<HTMLInputElement>('.form input')!, 'Other')
    host.querySelector('[role="dialog"]')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await settle()
    expect(useAsk().current.value?.title).toBe(t('snippets.edit.leaveTitle'))
    useAsk().answer(null)
    await settle()
    expect(closed).not.toHaveBeenCalled()

    button(t('snippets.edit.delete')).click()
    await settle()
    expect(mocks.deleteSnippet).not.toHaveBeenCalled()
    useAsk().answer('')
    await settle()
    expect(mocks.deleteSnippet).toHaveBeenCalledWith('n1')
  })
})

describe('macros in the dialogs', () => {
  const steps = [
    { kind: 'send' as const, text: 'login {{password}}', run: true, seconds: 0 },
    { kind: 'send' as const, text: 'id {{user}}', run: false, seconds: 0 },
  ]

  it('asks for the variables of the steps, shows them in words and runs them', async () => {
    const tab = open(server('a'))
    s.start(snippet({ text: '', steps }))
    mount()
    await settle()
    await type(host.querySelector<HTMLInputElement>('.vars input')!, 'hunter2')
    expect(host.querySelector('pre')!.textContent).toBe([t('macros.show.enter', { text: 'login ••••••' }), t('macros.show.send', { text: 'id root' })].join('\n'))
    expect(button(t('snippets.send.paste'))).toBeUndefined()
    button(t('snippets.send.run')).click()
    await settle()
    expect(written(tab.panes[0]!)).toBe('login hunter2\rid root')
  })

  it('a recorded macro opens as a form that is not saved yet', async () => {
    const closed = vi.fn()
    s.openManager({ ...snippet({ id: '', name: 'Recorded', text: '' }), steps })
    mount(closed)
    await settle()
    expect([...host.querySelectorAll<HTMLInputElement>('input.what')].map((x) => x.value)).toEqual(['login {{password}}', 'id {{user}}'])
    host.querySelector('[role="dialog"]')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await settle()
    expect(useAsk().current.value?.title).toBe(t('snippets.edit.leaveTitle'))
    useAsk().answer(null)
    await settle()

    host.querySelector<HTMLButtonElement>(`button[aria-label="${t('macros.down')}"]`)!.click()
    await nextTick()
    const kind = host.querySelector<HTMLSelectElement>('.kind')!
    kind.value = 'expect'
    kind.dispatchEvent(new Event('change'))
    await nextTick()
    mocks.saveSnippet.mockImplementationOnce(async (x: Snippet) => ({ ...x, id: 'new', tags: [] }))
    host.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    await settle()
    expect(mocks.saveSnippet.mock.lastCall![0]).toMatchObject({
      id: '', text: '', steps: [{ kind: 'expect', text: 'id {{user}}', run: false, seconds: 30 }, steps[0]],
    })
  })

  it('turns a command into a macro line by line, and back without losing it', async () => {
    mocks.stored = [snippet({ text: 'cd /srv\nls' })]
    s.openManager()
    mount()
    await settle()
    host.querySelector<HTMLElement>('.list .row')!.click()
    await settle()
    const [command, macro] = host.querySelectorAll<HTMLInputElement>('.type input')
    macro!.click()
    await nextTick()
    expect([...host.querySelectorAll<HTMLInputElement>('input.what')].map((x) => x.value)).toEqual(['cd /srv', 'ls'])
    command!.click()
    await nextTick()
    mocks.saveSnippet.mockImplementationOnce(async (x: Snippet) => x)
    host.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    await settle()
    expect(mocks.saveSnippet.mock.lastCall![0]).toMatchObject({ text: 'cd /srv\nls', steps: [] })
  })
})
