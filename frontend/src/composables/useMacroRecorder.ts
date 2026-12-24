import type { IMarker } from '@xterm/xterm'
import { ref, watch } from 'vue'
import { isTerminalReply, unwrapPaste } from '../models/broadcastModel'
import { expectStep, MAX_STEPS, promptText, recordedText, sendStep } from '../models/macroModel'
import type { MacroStep } from '../types'
import { paneTaps } from './sessions/connection'
import type { Pane } from './sessions/state'

// "Record": the lines the user types in one pane become the steps of a macro. A line that was not shown on
// the screen while it was typed is taken for a password: a variable is recorded in its place and the
// characters are forgotten.

/** The echo of a line may still be on its way when Enter is pressed: it is looked for once more after this. */
export const ECHO_MS = 500
/** A line begun this soon after the last one was typed ahead (or pasted): its prompt was not on the screen yet. */
const AHEAD_MS = 300

export interface Recording {
  paneKey: string
  /** Lines recorded so far. */
  lines: number
}
const recording = ref<Recording | null>(null)

/** The line being typed. */
interface Line {
  marker: IMarker | undefined
  x: number
  typed: string
  edited: boolean
  ahead: boolean
}

let finishNow: (() => Promise<void>) | null = null
let cancelNow: (() => void) | null = null

/** The text of the logical line that starts at a row of the buffer, from column `x` on. */
function readFrom(pane: Pane, row: number, x: number): string {
  const buffer = pane.term.buffer.active
  let text = buffer.getLine(row)?.translateToString(false, x) ?? ''
  for (let i = row + 1; buffer.getLine(i)?.isWrapped; i++) text += buffer.getLine(i)!.translateToString(false)
  return text.trimEnd()
}

function screenOf(pane: Pane, line: Line): string {
  const row = line.marker?.line ?? -1
  if (row < 0) return ''
  const text = readFrom(pane, row, line.x)
  if (!line.ahead || line.typed === '' || text.includes(line.typed)) return text
  // Typed ahead: the shell shows it later, after its next prompt, at the end of a line.
  const buffer = pane.term.buffer.active
  for (let i = row + 1; i < buffer.length; i++) if (readFrom(pane, i, 0).endsWith(line.typed)) return line.typed
  return text
}

/** Starts recording in a pane. `done` gets the steps when the user finishes, the connection ends or it is full. */
function start(pane: Pane, done: (steps: MacroStep[]) => void) {
  cancelNow?.()
  /** One entry per line, in order; a line waits here until it is known whether it was shown. */
  const lines: Promise<MacroStep[]>[] = []
  /** Prompt of a hidden line -> its variable: the same question gets the same answer. */
  const secrets = new Map<string, string>()
  let line: Line | null = null
  let lastEnter = 0
  recording.value = { paneKey: pane.key, lines: 0 }

  function secretSteps(l: Line, row: string): MacroStep[] {
    const prompt = promptText(row.slice(0, l.x))
    if (!secrets.has(prompt)) secrets.set(prompt, secrets.size === 0 ? 'password' : `password${secrets.size + 1}`)
    const send = sendStep(`{{${secrets.get(prompt)!}}}`)
    return prompt ? [expectStep(prompt), send] : [send]
  }

  async function judge(l: Line): Promise<MacroStep[]> {
    const row = l.marker && l.marker.line >= 0 ? readFrom(pane, l.marker.line, 0) : ''
    let text = recordedText({ typed: l.typed, edited: l.edited, screen: screenOf(pane, l) })
    if (text === null) {
      await new Promise((r) => setTimeout(r, ECHO_MS))
      text = recordedText({ typed: l.typed, edited: l.edited, screen: screenOf(pane, l) })
    }
    l.typed = ''
    l.marker?.dispose()
    return text === null ? secretSteps(l, row) : [sendStep(text)]
  }

  function begin(): Line {
    line ??= {
      marker: pane.term.registerMarker(0), x: pane.term.buffer.active.cursorX, typed: '', edited: false, ahead: Date.now() - lastEnter < AHEAD_MS,
    }
    return line
  }

  function onInput(p: Pane, data: string) {
    if (p.key !== pane.key || isTerminalReply(data)) return
    // The keys of an editor or a pager are not lines.
    if (pane.term.buffer.active.type === 'alternate') return
    const { text } = unwrapPaste(data)
    if (text.startsWith('\x1b')) {
      begin().edited = true
      return
    }
    for (const ch of text) {
      if (ch === '\r' || ch === '\n') {
        lines.push(judge(begin()))
        line = null
        lastEnter = Date.now()
        recording.value = { paneKey: pane.key, lines: lines.length }
      } else if (ch === '\x03') line = null // Ctrl+C: the line was given up
      else if (ch === '\x7f' || ch === '\b') begin().typed = [...begin().typed].slice(0, -1).join('')
      else if (ch < ' ') begin().edited = true
      else begin().typed += ch
    }
    if (lines.length >= MAX_STEPS) void finish()
  }

  function close() {
    paneTaps.input.delete(onInput)
    unwatch()
    line = null
    recording.value = null
    finishNow = null
    cancelNow = null
  }
  async function finish() {
    close()
    done((await Promise.all(lines)).flat().slice(0, MAX_STEPS))
  }
  // The end of the connection (typing "exit" is a natural last line) is the end of the recording.
  const unwatch = watch(() => pane.ended || pane.disposed, (gone) => gone && void finish())
  paneTaps.input.add(onInput)
  finishNow = finish
  cancelNow = close
}

/** Recording of a macro; one at a time in a window. Shared state. */
export function useMacroRecorder() {
  return { recording, start, finish: () => finishNow?.(), cancel: () => cancelNow?.() }
}
