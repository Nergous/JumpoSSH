import { reactive, watch } from 'vue'
import { t } from '../i18n'
import { createExpecter } from '../models/macroModel'
import type { MacroStep } from '../types'
import { paneTaps } from './sessions/connection'
import type { Pane } from './sessions/state'
import { pushToast } from './useToasts'

// Running macros: the steps of one after another in a pane. It belongs to the session it was started in:
// when that ends, the macro ends, and nothing is ever typed into the next connection.

export interface MacroRun {
  name: string
  /** The step being done, from 1. */
  step: number
  total: number
}

/** Pane key -> what runs there; at most one macro per pane. */
const runs = reactive(new Map<string, MacroRun>())
const stops = new Map<string, () => void>()

/**
 * Runs `steps` in a pane. `shown` are the same steps before their variables were filled in: messages use
 * those, so that a secret never shows up in one. Returns false when a macro runs there already.
 */
function run(pane: Pane, name: string, steps: readonly MacroStep[], shown: readonly MacroStep[] = steps): boolean {
  if (runs.has(pane.key) || steps.length === 0) return false
  const sid = pane.sid
  const output = createExpecter()
  let stopped = false
  let wake: (() => void) | null = null
  runs.set(pane.key, { name, step: 1, total: steps.length })

  const stop = () => {
    stopped = true
    wake?.()
  }
  const onOutput = (p: Pane, bytes: Uint8Array) => {
    if (p.key !== pane.key) return
    output.feed(bytes)
    wake?.()
  }
  // Ctrl+C means "stop" to the user, whatever is running: the program there and the macro.
  const onInput = (p: Pane, data: string) => {
    if (p.key === pane.key && data === '\x03') stop()
  }
  paneTaps.output.add(onOutput)
  paneTaps.input.add(onInput)
  // At once ("sync"): not a character may go to the connection that follows.
  const unwatch = watch(() => pane.sid !== sid || pane.ended || pane.disposed, (gone) => gone && stop(), { flush: 'sync' })
  stops.set(pane.key, stop)

  /** Waits for the time, for output or for the stop, whichever is first. */
  const pause = (ms: number) =>
    new Promise<void>((resolve) => {
      const done = () => {
        clearTimeout(timer)
        wake = null
        resolve()
      }
      const timer = setTimeout(done, ms)
      wake = done
    })
  async function until(ms: number, ready: () => boolean): Promise<boolean> {
    const end = Date.now() + ms
    while (!stopped && !ready()) {
      const left = end - Date.now()
      if (left <= 0) return false
      await pause(left)
    }
    return !stopped
  }

  async function play() {
    for (const [i, step] of steps.entries()) {
      if (stopped) return
      runs.get(pane.key)!.step = i + 1
      if (step.kind === 'send') pane.input.push(step.run ? `${step.text}\r` : step.text)
      else if (step.kind === 'wait') await until(step.seconds * 1000, () => false)
      else if (!(await until(step.seconds * 1000, () => output.take(step.text)))) {
        if (!stopped) pushToast(t('macros.timeout', { name, server: pane.server.name, step: i + 1, text: shown[i]?.text ?? '', seconds: step.seconds }))
        return
      }
    }
  }

  void play().finally(() => {
    paneTaps.output.delete(onOutput)
    paneTaps.input.delete(onInput)
    unwatch()
    stops.delete(pane.key)
    runs.delete(pane.key)
    if (stopped && !pane.disposed) pushToast(t('macros.stopped', { name, server: pane.server.name }), 'info')
  })
  return true
}

/** The macros that run in the panes of this window. Shared state. */
export function useMacros() {
  return { runs, run, stop: (pane: Pick<Pane, 'key'>) => stops.get(pane.key)?.() }
}
