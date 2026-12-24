// Macros: what their steps look for in the output, and how a recorded line becomes a step.
// Pure functions; running is in composables/useMacros.ts, recording in composables/useMacroRecorder.ts.
import type { MacroStep } from '../types'

export const MAX_STEPS = 100
/** Output kept for the next "wait for a text": the text looked for is near its end. */
const KEEP = 64 * 1024

/**
 * The plain text of terminal output, without escape sequences (a coloured prompt must match its words).
 * Fed with chunks as they arrive: a sequence or a character may be cut in two anywhere.
 */
export function createPlainText(): (bytes: Uint8Array) => string {
  const decoder = new TextDecoder()
  let mode: 'text' | 'esc' | 'csi' | 'string' = 'text'
  return (bytes) => {
    let out = ''
    for (const ch of decoder.decode(bytes, { stream: true })) {
      const code = ch.charCodeAt(0)
      if (mode === 'string') {
        // OSC, DCS and the like end with BEL or ESC \ (the "\" is then eaten as a plain two-character sequence).
        if (code === 0x07) mode = 'text'
        else if (code === 0x1b) mode = 'esc'
      } else if (code === 0x1b) mode = 'esc'
      else if (mode === 'esc') {
        if (ch === '[') mode = 'csi'
        else if (']PX^_'.includes(ch)) mode = 'string'
        else if (code >= 0x30) mode = 'text' // else an intermediate byte: ESC ( B
      } else if (mode === 'csi') {
        if (code >= 0x40 && code <= 0x7e) mode = 'text'
      } else if (ch === '\n' || ch === '\t' || (code >= 0x20 && code !== 0x7f)) out += ch
    }
    return out
  }
}

/** Collects output and finds texts in it, in any letter case. What was found, and all before it, is used up. */
export function createExpecter() {
  const plain = createPlainText()
  let seen = ''
  return {
    feed(bytes: Uint8Array) {
      seen = (seen + plain(bytes).toLowerCase()).slice(-KEEP)
    },
    take(text: string): boolean {
      const wanted = text.toLowerCase()
      const at = seen.indexOf(wanted)
      if (at < 0) return false
      seen = seen.slice(at + wanted.length)
      return true
    },
  }
}

const MASK = /^[*•●]+$/

/** One line the user finished with Enter while a macro was recorded. */
export interface TypedLine {
  /** The characters as they were pressed (Backspace applied). */
  typed: string
  /** Keys were used that change the line in ways only the shell knows: Tab, arrows, history. */
  edited: boolean
  /** The screen from where the line began to its end. */
  screen: string
}

/**
 * The text of a recorded line, or null when it was not shown while it was typed: then it is a password (or
 * the like) and must not be kept. When in doubt it is null: a variable in the draft is easy to replace, a
 * password in it is easy to miss.
 */
export function recordedText(line: TypedLine): string | null {
  const screen = line.screen.trim()
  if (MASK.test(screen)) return null
  if (line.edited) return screen !== '' ? screen : line.typed === '' ? '' : null
  return line.typed === '' || line.screen.includes(line.typed) ? line.typed : null
}

/** The part of a prompt that is the same on another server: "bob@web's password:" is matched by "password". */
export function promptText(before: string): string {
  const word = /passphrase|password|пароль|passcode|token|\bpin\b/i.exec(before)
  return word ? word[0].toLowerCase() : before.trim().slice(-40).trim()
}

export const sendStep = (text: string, run = true): MacroStep => ({ kind: 'send', text, run, seconds: 0 })
export const expectStep = (text: string, seconds = 30): MacroStep => ({ kind: 'expect', text, run: false, seconds })
export const waitStep = (seconds = 1): MacroStep => ({ kind: 'wait', text: '', run: false, seconds })
