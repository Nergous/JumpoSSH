// What may be repeated in other panes when input is broadcast, and how. Pure functions: the terminal and
// the panes are in composables/useBroadcast.ts.
//
// xterm hands over everything that goes to the server through one callback: the keys the user presses, a
// paste, but also the answers of the terminal itself to questions of the program on the other side
// ("where is the cursor?", "what colours do you have?") and its mouse and focus reports. Only the first
// two are the user's input. An answer repeated in another pane would be typed into its shell as garbage.

const ESC = '\x1b'
const PASTE_START = `${ESC}[200~`
const PASTE_END = `${ESC}[201~`

const REPLIES: readonly RegExp[] = [
  /^\x1b\[[?>]?[\d;]*c$/, // device attributes
  /^\x1b\[\??\d+(;\d+)*n$/, // device status
  // The cursor position. Shift+F3 and its relatives are written the same way (ESC [ 1 ; 2 R): they are
  // taken for an answer and go to their own pane only, which is the safe side of the doubt.
  /^\x1b\[\??\d+;\d+(;\d+)?R$/,
  /^\x1b\[\??[\d;]+\$y$/, // the state of a mode
  /^\x1b\[\d+(;\d+)*t$/, // the size of the window
  /^\x1b\[[IO]$/, // the terminal got or lost the focus
  /^\x1b\[<\d+;\d+;\d+[Mm]$/, // the mouse (SGR)
  /^\x1b\[\d+;\d+;\d+M$/, // the mouse (urxvt)
  /^\x1b\[M[\s\S]{3}$/, // the mouse (X10)
  /^\x1b\][\s\S]*(\x07|\x1b\\)$/, // an OSC answer (colours)
  /^\x1bP[\s\S]*\x1b\\$/, // a DCS answer
]

/** The terminal's own answer or report, not something the user typed or pasted. */
export function isTerminalReply(data: string): boolean {
  return data.startsWith(ESC) && REPLIES.some((re) => re.test(data))
}

export interface Paste {
  /** The text without the bracketed-paste marks. */
  text: string
  /** The pane it came from had bracketed paste on. */
  bracketed: boolean
}

/** Takes the bracketed-paste marks off a chunk of input, if it has them. */
export function unwrapPaste(data: string): Paste {
  if (data.startsWith(PASTE_START) && data.endsWith(PASTE_END) && data.length >= PASTE_START.length + PASTE_END.length) {
    return { text: data.slice(PASTE_START.length, data.length - PASTE_END.length), bracketed: true }
  }
  return { text: data, bracketed: false }
}

/**
 * The same input for another pane. A paste is marked as one only where the program in that pane asked
 * for the marks; anything else is passed as it is.
 */
export function inputFor(data: string, receiverBracketed: boolean): string {
  const paste = unwrapPaste(data)
  if (!paste.bracketed) return data
  // The end mark inside the text would close the paste early and let the rest run as typed commands.
  return receiverBracketed ? PASTE_START + paste.text.split(PASTE_END).join('') + PASTE_END : paste.text
}

/**
 * How many lines a chunk of input would run when it is a paste with line breaks; 0 for anything typed.
 * Keys arrive one at a time (Enter is a lone carriage return, Alt+Enter is ESC and a carriage return),
 * so a longer chunk with a line break in it is a paste.
 */
export function pastedLines(data: string): number {
  const { text } = unwrapPaste(data)
  if (text.length <= 2 || !/[\r\n]/.test(text) || isTerminalReply(data)) return 0
  return Math.max(1, text.split(/\r\n|\r|\n/).filter((line) => line.trim() !== '').length)
}