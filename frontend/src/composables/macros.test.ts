// Running and recording macros in a pane with the real terminal; Go is a fake.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { MacroStep, ServerView } from '../types'

const mocks = vi.hoisted(() => ({ write: vi.fn(async (..._a: unknown[]) => {}) }))
vi.mock('../api', () => ({
  api: { connect: async () => {}, close: async () => {}, resize: async () => {}, ack: async () => {}, write: mocks.write },
  errorText: (e: unknown) => String(e),
  onEvent: () => () => {},
}))

import { i18n } from '../i18n'
import { expectStep, sendStep, waitStep } from '../models/macroModel'
import { applyState, connect, disposePane, makePane, paneTaps, reconnect } from './sessions/connection'
import type { Pane } from './sessions/state'
import { ECHO_MS, useMacroRecorder } from './useMacroRecorder'
import { useMacros } from './useMacros'
import { clearToasts, useToasts } from './useToasts'

const E = '\x1b'
const server: ServerView = {
  id: 'quick:1', name: 'web', host: 'h', user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false,
}
const { runs, run, stop } = useMacros()
const recorder = useMacroRecorder()
let pane: Pane

const sent = () => mocks.write.mock.calls.map((c) => c[1]).join('')
const output = (text: string) => {
  for (const tap of [...paneTaps.output]) tap(pane, new TextEncoder().encode(text))
}
const show = async (text: string) => {
  pane.term.write(text)
  await vi.advanceTimersByTimeAsync(20) // xterm writes in a timer
}
const press = (data: string) => pane.term.input(data, true)

beforeEach(() => {
  vi.useFakeTimers()
  i18n.global.locale.value = 'en'
  mocks.write.mockClear()
  clearToasts()
  pane = makePane(server)
  connect(pane)
  applyState(pane, pane.sid!, 'connected', '')
})
afterEach(async () => {
  recorder.cancel()
  disposePane(pane)
  await vi.advanceTimersByTimeAsync(1000)
  vi.useRealTimers()
  expect(paneTaps.input.size + paneTaps.output.size).toBe(0) // nothing listens on after the end
})

describe('running a macro', () => {
  const LOGIN: MacroStep[] = [sendStep('sudo -v'), expectStep('password', 5), sendStep('hunter2'), waitStep(2), sendStep('ls', false)]

  it('types, waits for the text and pauses', async () => {
    expect(run(pane, 'm', LOGIN)).toBe(true)
    await vi.advanceTimersByTimeAsync(0)
    expect(sent()).toBe('sudo -v\r')
    expect(runs.get(pane.key)).toEqual({ name: 'm', step: 2, total: 5 })
    expect(run(pane, 'second', LOGIN)).toBe(false)
    output('[sudo] Passw')
    output(`${E}[0mord for u: `)
    await vi.advanceTimersByTimeAsync(1900)
    expect(sent()).toBe('sudo -v\rhunter2\r')
    await vi.advanceTimersByTimeAsync(200)
    expect(sent()).toBe('sudo -v\rhunter2\rls')
    expect(runs.size).toBe(0)
    expect(useToasts().toasts.value).toHaveLength(0)
  })

  it('stops when the text does not come, and says where without the values', async () => {
    run(pane, 'm', [sendStep('x'), expectStep('hunter2', 5), sendStep('danger')], [sendStep('x'), expectStep('{{password}}', 5), sendStep('danger')])
    await vi.advanceTimersByTimeAsync(4900)
    expect(runs.size).toBe(1)
    await vi.advanceTimersByTimeAsync(200)
    expect(runs.size).toBe(0)
    expect(sent()).toBe('x\r')
    const text = useToasts().toasts.value.at(-1)!.text
    expect(text).toContain('{{password}}')
    expect(text).not.toContain('hunter2')
  })

  it('never types into the connection that follows', async () => {
    run(pane, 'm', [sendStep('x'), waitStep(5), sendStep('danger')])
    await vi.advanceTimersByTimeAsync(100)
    applyState(pane, pane.sid!, 'closed', '')
    reconnect(pane)
    applyState(pane, pane.sid!, 'connected', '')
    await vi.advanceTimersByTimeAsync(10_000)
    expect(sent()).toBe('x\r')
    expect(runs.size).toBe(0)
  })

  it('stops on Ctrl+C and with the button; other keys do not stop it', async () => {
    const steps = [waitStep(5), sendStep('danger')]
    run(pane, 'm', steps)
    press('a')
    await vi.advanceTimersByTimeAsync(10)
    expect(runs.size).toBe(1)
    press('\x03')
    await vi.advanceTimersByTimeAsync(10)
    expect(runs.size).toBe(0)
    run(pane, 'm', steps)
    stop(pane)
    await vi.advanceTimersByTimeAsync(10_000)
    expect(sent()).toBe('a\x03')
  })
})

describe('recording a macro', () => {
  let steps: MacroStep[] | null
  beforeEach(async () => {
    steps = null
    await vi.advanceTimersByTimeAsync(20)
    await show(`${E}[2J${E}[H$ `)
    recorder.start(pane, (x) => (steps = x))
  })
  const finish = async () => {
    recorder.finish()
    await vi.advanceTimersByTimeAsync(ECHO_MS + 100)
  }
  /** Types a line the way a shell shows it, with time to read between the keys. */
  async function line(text: string, after = '\r\n$ ') {
    await vi.advanceTimersByTimeAsync(400)
    for (const ch of text) {
      press(ch)
      await show(ch)
    }
    press('\r')
    await show(after)
  }

  it('takes the lines as typed, with corrections', async () => {
    await line('ls -la')
    await vi.advanceTimersByTimeAsync(400)
    for (const [key, echo] of [['p', 'p'], ['x', 'x'], ['\x7f', '\b \b'], ['w', 'w'], ['d', 'd']] as const) {
      press(key)
      await show(echo)
    }
    press('\r')
    await show('\r\n/root\r\n$ ')
    expect(recorder.recording.value).toEqual({ paneKey: pane.key, lines: 2 })
    await finish()
    expect(steps).toEqual([sendStep('ls -la'), sendStep('pwd')])
    expect(recorder.recording.value).toBeNull()
  })

  it('never keeps a password: a variable and its prompt instead', async () => {
    await line('sudo -i', '\r\n[sudo] password for u: ')
    await vi.advanceTimersByTimeAsync(400)
    for (const ch of 'hunter2') press(ch) // no echo
    press('\r')
    await show('\r\n# ')
    await line('id', '\r\n# ')
    await finish()
    expect(steps).toEqual([sendStep('sudo -i'), expectStep('password'), sendStep('{{password}}'), sendStep('id')])
    expect(JSON.stringify(steps)).not.toContain('hunter2')
  })

  it('takes a completed line and one from the history from the screen', async () => {
    await vi.advanceTimersByTimeAsync(400)
    for (const ch of 'cd /v') {
      press(ch)
      await show(ch)
    }
    press('\t')
    await show('ar/')
    press('\r')
    await show('\r\n$ ')
    await vi.advanceTimersByTimeAsync(400)
    press(`${E}[A`)
    await show('make test')
    press('\r')
    await show('\r\n$ ')
    await finish()
    expect(steps).toEqual([sendStep('cd /var/'), sendStep('make test')])
  })

  it('waits for an echo that is late', async () => {
    await vi.advanceTimersByTimeAsync(400)
    press('uptime')
    press('\r')
    await show('uptime\r\n up 3 days\r\n$ ')
    await finish()
    expect(steps).toEqual([sendStep('uptime')])
  })

  it('takes lines pasted in one go', async () => {
    await vi.advanceTimersByTimeAsync(400)
    press('date\rid\r')
    await show('date\r\nToday\r\n$ id\r\nuid=0\r\n$ ')
    await finish()
    expect(steps).toEqual([sendStep('date'), sendStep('id')])
  })

  it('leaves out a line given up with Ctrl+C, answers of the terminal and the keys of an editor', async () => {
    await vi.advanceTimersByTimeAsync(400)
    press('rm')
    press('\x03')
    press(`${E}[?1;2c`)
    await show(`${E}[?1049h`)
    press(':q\r')
    await show(`${E}[?1049l`)
    await finish()
    expect(steps).toEqual([])
  })

  it('ends with the connection, and gives nothing when cancelled', async () => {
    await line('exit', '\r\nlogout\r\n')
    applyState(pane, pane.sid!, 'closed', '')
    await vi.advanceTimersByTimeAsync(ECHO_MS + 100)
    expect(steps).toEqual([sendStep('exit')])
    steps = null
    recorder.start(pane, (x) => (steps = x))
    recorder.cancel()
    await vi.advanceTimersByTimeAsync(ECHO_MS + 100)
    expect(steps).toBeNull()
  })
})
