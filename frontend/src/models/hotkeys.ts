// Registry of the application's keyboard shortcuts (the actions and their default combinations),
// the combination text format and the event matcher. The user's changes live in hotkeyConfig.ts
// (rules, conflicts, persistence format) and composables/useHotkeyBindings.ts (state).
//
// Combinations are matched by the physical key (KeyboardEvent.code), so a shortcut works the same
// on the Russian layout as on the English one; `key` is only the fallback for events that carry
// no code.

export interface Combo {
  /** KeyboardEvent.code, e.g. "KeyT", "Digit1", "Tab", "ArrowLeft", "Comma", "F1". */
  code: string
  ctrl: boolean
  shift: boolean
  alt: boolean
  /** Lower-case `key` used when an event has no `code`. */
  key: string
}

/** The fields of a KeyboardEvent the matcher reads (lets tests pass plain objects). */
export interface KeyLike {
  code?: string
  key: string
  ctrlKey: boolean
  shiftKey: boolean
  altKey: boolean
  metaKey: boolean
}

interface KeyDef {
  code: string
  key: string
}

/** Names of the keys that are neither a letter, a digit nor a function key, as written in combination text. */
const NAMED_KEYS: Record<string, KeyDef> = {
  Tab: { code: 'Tab', key: 'tab' },
  Enter: { code: 'Enter', key: 'enter' },
  Space: { code: 'Space', key: ' ' },
  Backspace: { code: 'Backspace', key: 'backspace' },
  Delete: { code: 'Delete', key: 'delete' },
  Insert: { code: 'Insert', key: 'insert' },
  Home: { code: 'Home', key: 'home' },
  End: { code: 'End', key: 'end' },
  PageUp: { code: 'PageUp', key: 'pageup' },
  PageDown: { code: 'PageDown', key: 'pagedown' },
  Left: { code: 'ArrowLeft', key: 'arrowleft' },
  Right: { code: 'ArrowRight', key: 'arrowright' },
  Up: { code: 'ArrowUp', key: 'arrowup' },
  Down: { code: 'ArrowDown', key: 'arrowdown' },
  ',': { code: 'Comma', key: ',' },
  '.': { code: 'Period', key: '.' },
  '/': { code: 'Slash', key: '/' },
  ';': { code: 'Semicolon', key: ';' },
  "'": { code: 'Quote', key: "'" },
  '[': { code: 'BracketLeft', key: '[' },
  ']': { code: 'BracketRight', key: ']' },
  '\\': { code: 'Backslash', key: '\\' },
  '-': { code: 'Minus', key: '-' },
  '=': { code: 'Equal', key: '=' },
  '`': { code: 'Backquote', key: '`' },
}

const NAME_BY_CODE = new Map(Object.entries(NAMED_KEYS).map(([name, def]) => [def.code, name]))

function keyDefOf(name: string): KeyDef | null {
  if (/^[A-Za-z]$/.test(name)) return { code: `Key${name.toUpperCase()}`, key: name.toLowerCase() }
  if (/^[0-9]$/.test(name)) return { code: `Digit${name}`, key: name }
  const f = /^F([1-9]|1[0-2])$/.exec(name)
  if (f) return { code: name, key: name.toLowerCase() }
  return Object.prototype.hasOwnProperty.call(NAMED_KEYS, name) ? NAMED_KEYS[name]! : null
}

/** The readable name of a key code ("KeyT" -> "T", "ArrowLeft" -> "Left"), or null when the code is not supported. */
export function keyName(code: string): string | null {
  const letter = /^Key([A-Z])$/.exec(code)
  if (letter) return letter[1]!
  const digit = /^Digit([0-9])$/.exec(code)
  if (digit) return digit[1]!
  if (/^F([1-9]|1[0-2])$/.test(code)) return code
  return NAME_BY_CODE.get(code) ?? null
}

/** "Ctrl+Shift+T" / "Alt+1" / "Ctrl+," / "F1" -> Combo, or null when the text is not a valid combination. */
export function tryParseCombo(text: string): Combo | null {
  const parts = text.split('+')
  const main = parts.pop() ?? ''
  const key = keyDefOf(main)
  if (!key) return null
  const combo: Combo = { code: key.code, key: key.key, ctrl: false, shift: false, alt: false }
  for (const part of parts.map((p) => p.toLowerCase())) {
    if (part === 'ctrl' && !combo.ctrl) combo.ctrl = true
    else if (part === 'shift' && !combo.shift) combo.shift = true
    else if (part === 'alt' && !combo.alt) combo.alt = true
    else return null
  }
  return combo
}

/** Like tryParseCombo, but throws on a bad text (a bug in the registry below). */
export function parseCombo(text: string): Combo {
  const combo = tryParseCombo(text)
  if (!combo) throw new Error(`unknown key or modifier in shortcut "${text}"`)
  return combo
}

/** The canonical text of a combination: modifiers in the order Ctrl, Alt, Shift, then the key ("Ctrl+Shift+S"). */
export function formatCombo(c: Combo): string {
  const mods = [c.ctrl && 'Ctrl', c.alt && 'Alt', c.shift && 'Shift'].filter((m): m is string => !!m)
  return [...mods, keyName(c.code) ?? c.code].join('+')
}

/** True when the event is exactly this combination (no extra modifiers). */
export function matchCombo(e: KeyLike, combo: Combo): boolean {
  if (e.metaKey || e.ctrlKey !== combo.ctrl || e.shiftKey !== combo.shift || e.altKey !== combo.alt) return false
  if (e.code) return e.code === combo.code
  return e.key.toLowerCase() === combo.key
}

/** The user's changes: action id -> combination text, or null for "no hotkey". Only differences from the defaults. */
export type Overrides = Readonly<Record<string, string | null>>

export interface HotkeyDef {
  /** Action id used by useHotkeys. */
  id: string
  /** Default combination as written for people: "Ctrl+Shift+T". */
  defaultCombo: string
  /** i18n key of the description. */
  label: string
  /** One row stands for nine actions (`<id>.1` ... `<id>.9`): the combination is the one of the digit 1, the other digits follow. */
  family?: 'digits'
  /** The terminal or a dialog handles it; the hotkey layer only reserves it. */
  builtin?: boolean
  /** Skip the shortcut when the event comes from inside this CSS selector (the panel has its own meaning for it). */
  ignoreIn?: string
  /** Do not repeat while the key is held. */
  once?: boolean
}

/** Every action that has a hotkey, in the order the Settings and the help list them. */
export const HOTKEYS: readonly HotkeyDef[] = [
  { id: 'tab.goto', defaultCombo: 'Alt+1', label: 'keys.actions.gotoTab', family: 'digits' },
  { id: 'tab.next', defaultCombo: 'Ctrl+Tab', label: 'keys.actions.nextTab' },
  { id: 'tab.next.alt', defaultCombo: 'Ctrl+PageDown', label: 'keys.actions.nextTabAlt' },
  { id: 'tab.prev', defaultCombo: 'Ctrl+Shift+Tab', label: 'keys.actions.prevTab' },
  { id: 'tab.prev.alt', defaultCombo: 'Ctrl+PageUp', label: 'keys.actions.prevTabAlt' },
  { id: 'search.focus', defaultCombo: 'Ctrl+Shift+T', label: 'keys.actions.newConnection', once: true },
  { id: 'tab.close', defaultCombo: 'Ctrl+Shift+W', label: 'keys.actions.closeTab', once: true },
  { id: 'pane.left', defaultCombo: 'Alt+Left', label: 'keys.actions.paneLeft', ignoreIn: '.sftp' },
  { id: 'pane.right', defaultCombo: 'Alt+Right', label: 'keys.actions.paneRight', ignoreIn: '.sftp' },
  { id: 'pane.up', defaultCombo: 'Alt+Up', label: 'keys.actions.paneUp' },
  { id: 'pane.down', defaultCombo: 'Alt+Down', label: 'keys.actions.paneDown' },
  { id: 'split.right', defaultCombo: 'Ctrl+Shift+E', label: 'keys.actions.splitRight', once: true },
  { id: 'split.down', defaultCombo: 'Ctrl+Shift+O', label: 'keys.actions.splitDown', once: true },
  { id: 'split.pick', defaultCombo: 'Ctrl+Shift+P', label: 'keys.actions.splitPick', once: true },
  { id: 'broadcast.toggle', defaultCombo: 'Ctrl+Shift+B', label: 'keys.actions.broadcast', once: true },
  { id: 'files.toggle', defaultCombo: 'Ctrl+Shift+F', label: 'keys.actions.toggleFiles', once: true },
  { id: 'files.follow', defaultCombo: 'Ctrl+Shift+D', label: 'keys.actions.followFiles', once: true },
  { id: 'snippets.open', defaultCombo: 'Ctrl+Shift+X', label: 'keys.actions.snippets', once: true },
  { id: 'map.open', defaultCombo: 'Ctrl+Shift+M', label: 'keys.actions.map', once: true },
  { id: 'terminal.search', defaultCombo: 'Ctrl+Shift+S', label: 'keys.actions.terminalSearch', once: true },
  { id: 'settings.open', defaultCombo: 'Ctrl+,', label: 'keys.actions.openSettings', once: true },
  { id: 'help.open', defaultCombo: 'F1', label: 'keys.actions.openHelp', once: true },
  { id: 'clipboard.copy', defaultCombo: 'Ctrl+Shift+C', label: 'keys.actions.copy', builtin: true },
  { id: 'clipboard.paste', defaultCombo: 'Ctrl+Shift+V', label: 'keys.actions.paste', builtin: true },
]

export const DIGITS = [1, 2, 3, 4, 5, 6, 7, 8, 9] as const

/** The combination text of an action: the user's choice (null = none) or the default. */
export function comboTextOf(def: HotkeyDef, overrides: Overrides): string | null {
  if (Object.prototype.hasOwnProperty.call(overrides, def.id)) return overrides[def.id] ?? null
  return def.defaultCombo
}

/** The combinations an action occupies: one, or the nine digit variants of a family. */
export function expandCombo(def: HotkeyDef, combo: Combo): Combo[] {
  if (def.family !== 'digits') return [combo]
  if (!/^Digit[1-9]$/.test(combo.code)) return []
  return DIGITS.map((n) => ({ ...combo, code: `Digit${n}`, key: String(n) }))
}

/** One live combination: `def.id` is the id the dispatcher runs (`tab.goto.3` for a family), `action` the registry row it came from. */
export interface Binding {
  def: HotkeyDef
  combo: Combo
  action: string
}

/** The live combinations for these overrides. A text that does not parse is skipped. */
export function compileBindings(overrides: Overrides = {}, defs: readonly HotkeyDef[] = HOTKEYS): Binding[] {
  const out: Binding[] = []
  for (const def of defs) {
    const text = comboTextOf(def, overrides)
    const base = text ? tryParseCombo(text) : null
    if (!base) continue
    const all = expandCombo(def, base)
    all.forEach((combo, i) => {
      const dispatch: HotkeyDef = def.family ? { ...def, id: `${def.id}.${i + 1}` } : def
      out.push({ def: dispatch, combo, action: def.id })
    })
  }
  return out
}

/** A combination of this action as shown to people: "Ctrl+Shift+S", or "Alt+1…9" for the digit family. */
export function displayComboFor(def: HotkeyDef, combo: Combo): string {
  const shown = formatCombo(combo)
  return def.family === 'digits' ? shown.replace(/1$/, '1…9') : shown
}

/** How an action's current combination is shown to people; "" when it has none. */
export function displayCombo(def: HotkeyDef, overrides: Overrides): string {
  const text = comboTextOf(def, overrides)
  const base = text ? tryParseCombo(text) : null
  return base ? displayComboFor(def, base) : ''
}

const DEFAULT_BINDINGS = compileBindings()

/** The shortcut an event triggers, or null. */
export function findHotkey(e: KeyLike, bindings: readonly Binding[] = DEFAULT_BINDINGS): HotkeyDef | null {
  for (const b of bindings) if (matchCombo(e, b.combo)) return b.def
  return null
}

/** True for any registered shortcut that the hotkey layer handles: the terminal must not swallow it or send it to the shell. */
export function isHotkey(e: KeyLike, bindings: readonly Binding[] = DEFAULT_BINDINGS): boolean {
  const def = findHotkey(e, bindings)
  return def !== null && !def.builtin
}

export type Arrow = 'left' | 'right' | 'up' | 'down'

const ARROW_DELTAS: Record<'row' | 'column', Partial<Record<Arrow, number>>> = {
  row: { left: -1, right: 1 },
  column: { up: -1, down: 1 },
}

/** Index of the pane to focus after an Alt+arrow, or null when the arrow does not point along the split. */
export function neighborPane(direction: 'row' | 'column', count: number, index: number, arrow: Arrow): number | null {
  const delta = ARROW_DELTAS[direction][arrow]
  if (delta === undefined) return null
  const next = index + delta
  return next >= 0 && next < count ? next : null
}
