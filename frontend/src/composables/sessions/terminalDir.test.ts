// The folder report through the real xterm parser, from the bytes a shell prints to the pane.
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { ServerView } from '../../types'

const mocks = vi.hoisted(() => ({ write: vi.fn(async (..._a: unknown[]) => {}), copy: vi.fn(async (..._a: unknown[]) => true) }))
vi.mock('../../api', () => ({
  api: { connect: async () => {}, close: async () => {}, resize: async () => {}, ack: async () => {}, write: mocks.write },
  errorText: (e: unknown) => String(e),
  onEvent: () => () => {},
}))
vi.mock('../../lib/clipboard', () => ({ writeClipboard: mocks.copy, readClipboard: async () => '' }))

import { i18n } from '../../i18n'
import { openInTerminal } from '../useOpenInTerminal'
import { clearToasts, useToasts } from '../useToasts'
import { applyState, connect, disposePane, makePane } from './connection'
import type { Pane } from './state'

const server: ServerView = {
  id: 'quick:1', name: 'web', host: 'h', user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false,
}
const E = '\x1b'
let pane: Pane

function connected() {
  pane = makePane(server)
  connect(pane)
  applyState(pane, pane.sid!, 'connected', '')
}
const print = (data: string | Uint8Array) => new Promise<void>((done) => pane.term.write(data, done))
const line = () => pane.term.buffer.active.getLine(pane.term.buffer.active.cursorY)?.translateToString(true)

afterEach(() => {
  disposePane(pane)
  mocks.write.mockClear()
  mocks.copy.mockClear()
  clearToasts()
  i18n.global.locale.value = 'en'
})

describe('the folder of the shell', () => {
  it('is taken from the output, in either form of the terminator, and never shown', async () => {
    connected()
    expect(pane.cwd).toBeNull()
    await print(new TextEncoder().encode(`${E}]7;file://web/srv/ж%20a${E}\\$ `))
    expect(pane.cwd).toBe('/srv/ж a')
    expect(line()?.trim()).toBe('$')
    await print(`${E}]7;file://web/etc\x07`)
    expect(pane.cwd).toBe('/etc')
    await print(`${E}]7;nonsense\x07`)
    expect(pane.cwd).toBe('/etc')
    await print(`${E}]7;file://db/root\x07`)
    expect(pane.cwd).toBeNull()
  })

  it('is forgotten when the pane connects again', async () => {
    connected()
    await print(`${E}]7;file://web/etc\x07`)
    connect(pane)
    expect([pane.cwd, pane.cwdHost]).toEqual([null, null])
  })
})

describe('openInTerminal', () => {
  it('types the quoted command and leaves Enter to the user', async () => {
    connected()
    await openInTerminal(pane, "/srv/it's here")
    await vi.waitFor(() => expect(mocks.write).toHaveBeenCalled())
    expect(mocks.write.mock.calls.map((c) => c[1]).join('')).toBe("cd '/srv/it'\\''s here'")
  })

  it('does not type into a full-screen program: the command goes to the clipboard', async () => {
    connected()
    await print(`${E}[?1049h`)
    await openInTerminal(pane, '/srv')
    expect(mocks.write).not.toHaveBeenCalled()
    expect(mocks.copy).toHaveBeenCalledWith("cd '/srv'")
    expect(useToasts().toasts.value.at(-1)).toMatchObject({ kind: 'info', text: i18n.global.t('sftp.follow.cdCopied') })
  })

  it('refuses a folder whose name would press a key, and does nothing without a connection', async () => {
    connected()
    await openInTerminal(pane, '/a\nreboot\n')
    expect(useToasts().toasts.value).toHaveLength(1)
    applyState(pane, pane.sid!, 'closed', '')
    await openInTerminal(pane, '/srv')
    expect(mocks.write).not.toHaveBeenCalled()
  })
})