import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ServerView } from '../types'

const handlers = new Map<string, (p: unknown) => void>()
const calls = { write: vi.fn(async (..._a: unknown[]) => {}) }

vi.mock('../api', () => ({
  api: {
    connect: async () => {},
    close: async () => {},
    resize: async () => {},
    ack: async () => {},
    write: (...a: unknown[]) => calls.write(...a),
    servers: vi.fn(),
  },
  errorText: (e: unknown) => String(e),
  onEvent: (name: string, h: (p: unknown) => void) => {
    handlers.set(name, h)
    return () => handlers.delete(name)
  },
}))

class FakeTerm {
  rows = 24
  cols = 80
  options: Record<string, unknown> = {}
  modes = { bracketedPasteMode: false }
  dataCb: (d: string) => void = () => {}
  write(_d: unknown, cb?: () => void) {
    cb?.()
  }
  writeln() {}
  onData(cb: (d: string) => void) {
    this.dataCb = cb
  }
  onResize() {}
  dispose() {}
  focus() {}
}
vi.mock('../terminal/terminal', () => ({
  createTerminal: () => ({ term: new FakeTerm(), fit: { fit: () => {} } }),
  attachTerminalKeys: () => {},
}))

import { nextTick } from 'vue'
import { AUTO_OFF_KEY, useBroadcast } from './useBroadcast'
import { useAsk } from './useAsk'
import { useServers } from './useServers'
import { useSessions, type Pane, type Tab } from './useSessions'
import { clearToasts, useToasts } from './useToasts'
import { i18n } from '../i18n'

const server = (id: string, production = false): ServerView => ({
  id, name: id, host: 'h', user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production,
})
const E = '\x1b'
const fake = (p: Pane) => p.term as unknown as FakeTerm
const type = (p: Pane, data: string) => fake(p).dataCb(data)
const emit = (name: string, payload: unknown) => handlers.get(name)!(payload)
/** What was written to the session of a pane, in order. */
const written = (p: Pane) => calls.write.mock.calls.filter((c) => c[0] === p.sid).map((c) => c[1] as string)
const settle = async () => {
  for (let i = 0; i < 6; i++) await Promise.resolve()
  await nextTick()
}

describe('useBroadcast', () => {
  const s = useSessions()
  const b = useBroadcast()
  const ask = useAsk()
  let off: () => void

  /** A tab with a connected pane per server id. */
  function open(...ids: (string | ServerView)[]): Tab {
    const list = ids.map((x) => (typeof x === 'string' ? server(x) : x))
    s.openTab(list[0]!)
    const tab = s.active.value!
    for (const sv of list.slice(1)) s.split('right', sv)
    for (const p of tab.panes) emit('term:state', { id: p.sid, state: 'connected', message: '' })
    tab.activePane = tab.panes[0]!.key
    return tab
  }

  beforeEach(() => {
    localStorage.clear()
    i18n.global.locale.value = 'en'
    calls.write.mockClear()
    clearToasts()
    b.setAutoOff(true)
    off = s.listen()
    useServers().servers.value = []
  })

  afterEach(async () => {
    for (const tab of [...s.tabs.value]) s.closeTab(tab)
    ask.answer(null)
    await settle()
    off()
  })

  it('is off until turned on: typing goes to its own pane only', async () => {
    const tab = open('a', 'b')
    type(tab.panes[0]!, 'x')
    await settle()
    expect(written(tab.panes[0]!)).toEqual(['x'])
    expect(written(tab.panes[1]!)).toEqual([])
    expect(b.isOn(tab)).toBe(false)
  })

  it('repeats what is typed in every pane of the tab, in order', async () => {
    const tab = open('a', 'b', 'c')
    expect(await b.turnOn(tab)).toBe(true)
    expect(b.receivers(tab)).toHaveLength(3)
    for (const ch of ['l', 's', '\r', `${E}[A`, '\x03']) type(tab.panes[0]!, ch)
    await settle()
    for (const p of tab.panes) expect(written(p).join('')).toBe(`ls\r${E}[A\x03`)
  })

  it('needs two panes, and a second "on" changes nothing', async () => {
    const tab = open('a')
    expect(await b.turnOn(tab)).toBe(false)
    expect(b.isOn(tab)).toBe(false)
    s.split('right')
    expect(await b.turnOn(tab)).toBe(true)
    expect(await b.turnOn(tab)).toBe(false)
    await b.toggle(tab)
    expect(b.isOn(tab)).toBe(false)
  })

  it('only the pane with the keyboard broadcasts; the terminal\'s own answers never leave their pane', async () => {
    const tab = open('a', 'b')
    await b.turnOn(tab)
    // The program in the second pane asks where the cursor is; its terminal answers while the first has the focus.
    type(tab.panes[1]!, `${E}[12;40R`)
    // And an answer of the focused pane itself.
    type(tab.panes[0]!, `${E}[?1;2c`)
    type(tab.panes[0]!, `${E}[I`)
    // An answer in a form this program does not know, from the pane without the keyboard: still its own.
    type(tab.panes[1]!, `${E}[?99;1;2z`)
    await settle()
    expect(written(tab.panes[0]!)).toEqual([`${E}[?1;2c`, `${E}[I`])
    expect(written(tab.panes[1]!)).toEqual([`${E}[12;40R`, `${E}[?99;1;2z`])
  })

  it('skips a pane without a connection and never presses Enter in an ended one', async () => {
    const tab = open('a', 'b', 'c')
    await b.turnOn(tab)
    const lost = tab.panes[1]!
    const sid = lost.sid!
    emit('term:state', { id: sid, state: 'closed', message: '' })
    expect(lost.ended).toBe(true)
    type(tab.panes[0]!, '\r')
    await settle()
    expect(lost.sid).toBe(sid) // Enter in an ended pane would have reconnected it
    expect(b.receivers(tab).map((p) => p.key)).toEqual([tab.panes[0]!.key, tab.panes[2]!.key])
    expect(written(tab.panes[2]!)).toEqual(['\r'])
    expect(calls.write.mock.calls.some((c) => c[0] === sid)).toBe(false)
  })

  it('a pane left out neither gets the input nor sends its own to the others', async () => {
    const tab = open('a', 'b', 'c')
    await b.turnOn(tab)
    await b.setPane(tab, tab.panes[2]!, false)
    expect(b.takesPart(tab, tab.panes[2]!)).toBe(false)
    type(tab.panes[0]!, 'x')
    tab.activePane = tab.panes[2]!.key
    type(tab.panes[2]!, 'y')
    await settle()
    expect(written(tab.panes[0]!)).toEqual(['x'])
    expect(written(tab.panes[1]!)).toEqual(['x'])
    expect(written(tab.panes[2]!)).toEqual(['y'])
    // Leaving a second pane out leaves nothing to broadcast to.
    await b.setPane(tab, tab.panes[1]!, false)
    expect(b.isOn(tab)).toBe(false)
    expect(useToasts().toasts.value.at(-1)?.text).toBe(i18n.global.t('broadcast.offFew'))
  })

  it('a pane opened after the broadcast started does not join by itself', async () => {
    const tab = open('a', 'b')
    await b.turnOn(tab)
    s.split('right', server('c'))
    const added = tab.panes.find((p) => p.server.id === 'c')!
    emit('term:state', { id: added.sid, state: 'connected', message: '' })
    expect(b.isOn(tab)).toBe(true)
    expect(b.takesPart(tab, added)).toBe(false)
    tab.activePane = tab.panes[0]!.key
    type(tab.panes[0]!, 'x')
    await settle()
    expect(written(added)).toEqual([])
    await b.setPane(tab, added, true)
    type(tab.panes[0]!, 'y')
    await settle()
    expect(written(added)).toEqual(['y'])
  })

  it('asks before the input starts to reach a production server', async () => {
    useServers().servers.value = [server('db', true)]
    const tab = open('a', server('db', true))
    const turning = b.turnOn(tab)
    await settle()
    expect(ask.current.value).toMatchObject({ title: i18n.global.t('broadcast.prodTitle'), danger: true })
    expect(ask.current.value!.text).toContain('db')
    ask.answer(null)
    expect(await turning).toBe(false)
    expect(b.isOn(tab)).toBe(false)

    const again = b.turnOn(tab)
    await settle()
    ask.answer('')
    expect(await again).toBe(true)
    expect(b.isOn(tab)).toBe(true)
  })

  it('asks before a production pane is included later', async () => {
    useServers().servers.value = [server('db', true)]
    const tab = open('a', 'b')
    await b.turnOn(tab)
    s.split('right', server('db', true))
    const db = tab.panes.find((p) => p.server.id === 'db')!
    const including = b.setPane(tab, db, true)
    await settle()
    expect(ask.current.value?.title).toBe(i18n.global.t('broadcast.prodTitle'))
    ask.answer(null)
    await including
    expect(b.takesPart(tab, db)).toBe(false)
  })

  it('turns off when the user leaves the tab, and says so', async () => {
    const tab = open('a', 'b')
    await b.turnOn(tab)
    s.openTab(server('z'))
    await settle()
    expect(b.isOn(tab)).toBe(false)
    expect(useToasts().toasts.value.at(-1)).toMatchObject({ text: i18n.global.t('broadcast.offLeft'), kind: 'info' })
  })

  it('turns off when a pane closes', async () => {
    const tab = open('a', 'b', 'c')
    await b.turnOn(tab)
    s.closePane(tab, tab.panes[2]!)
    await settle()
    expect(b.isOn(tab)).toBe(false)
    expect(useToasts().toasts.value.at(-1)?.text).toBe(i18n.global.t('broadcast.offClosed'))
  })

  it('with "keep it on" a tab switch changes nothing and a closed pane is just left out', async () => {
    b.setAutoOff(false)
    expect(localStorage.getItem(AUTO_OFF_KEY)).toBe('0')
    const tab = open('a', 'b', 'c')
    await b.turnOn(tab)
    s.openTab(server('z'))
    await settle()
    expect(b.isOn(tab)).toBe(true)
    // Typing in the background tab's pane (it cannot have the keyboard) is not repeated.
    type(tab.panes[0]!, 'x')
    await settle()
    expect(written(tab.panes[1]!)).toEqual([])
    s.activate(tab)
    s.closePane(tab, tab.panes[2]!)
    await settle()
    expect(b.isOn(tab)).toBe(true)
    s.closePane(tab, tab.panes[1]!)
    await settle()
    expect(b.isOn(tab)).toBe(false)
  })

  it('forgets a closed tab', async () => {
    b.setAutoOff(false)
    const tab = open('a', 'b')
    await b.turnOn(tab)
    s.closeTab(tab)
    await settle()
    expect(b.isOn(tab)).toBe(false)
    expect(useToasts().toasts.value).toHaveLength(0)
  })

  describe('a paste with line breaks', () => {
    const text = `${E}[200~uptime\rreboot\r${E}[201~`

    it('waits for an answer, and "all" gives it to each pane in the form its program asked for', async () => {
      const tab = open('a', 'b', 'c')
      await b.turnOn(tab)
      fake(tab.panes[1]!).modes.bracketedPasteMode = true
      type(tab.panes[0]!, text)
      await settle()
      expect(calls.write).not.toHaveBeenCalled()
      expect(b.pasteQuestion.value).toMatchObject({ lines: 2, panes: 3 })
      b.answerPaste('all')
      await settle()
      expect(written(tab.panes[0]!)).toEqual([text])
      expect(written(tab.panes[1]!)).toEqual([text])
      expect(written(tab.panes[2]!)).toEqual(['uptime\rreboot\r']) // no paste marks where they were not asked for
      expect(b.pasteQuestion.value).toBeNull()
    })

    it('"only this pane" pastes where it was made, "cancel" nowhere', async () => {
      const tab = open('a', 'b')
      await b.turnOn(tab)
      type(tab.panes[0]!, 'ls\rpwd\r')
      b.answerPaste('here')
      await settle()
      expect(written(tab.panes[0]!)).toEqual(['ls\rpwd\r'])
      expect(written(tab.panes[1]!)).toEqual([])
      type(tab.panes[0]!, 'ls\rpwd\r')
      b.answerPaste('cancel')
      await settle()
      expect(calls.write).toHaveBeenCalledTimes(1)
    })

    it('is dropped when the broadcast ends before the answer', async () => {
      const tab = open('a', 'b')
      await b.turnOn(tab)
      type(tab.panes[0]!, 'ls\rpwd\r')
      b.turnOff(tab)
      expect(b.pasteQuestion.value).toBeNull()
      b.answerPaste('all')
      await settle()
      expect(calls.write).not.toHaveBeenCalled()
    })

    it('a paste of one line without a line break is repeated like typing', async () => {
      const tab = open('a', 'b')
      await b.turnOn(tab)
      type(tab.panes[0]!, 'uptime')
      await settle()
      expect(b.pasteQuestion.value).toBeNull()
      expect(written(tab.panes[1]!)).toEqual(['uptime'])
    })

    it('is not asked about without the broadcast', async () => {
      const tab = open('a', 'b')
      type(tab.panes[0]!, 'ls\rpwd\r')
      await settle()
      expect(b.pasteQuestion.value).toBeNull()
      expect(written(tab.panes[0]!)).toEqual(['ls\rpwd\r'])
    })
  })
})