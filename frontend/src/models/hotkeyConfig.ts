// Rules for user-defined hotkeys, kept free of Vue and storage so they can be tested on their own:
// which combinations are allowed, conflicts and swaps between actions, and how the saved overrides
// are validated. The state and the saving live in composables/useHotkeyBindings.ts.

import {
  compileBindings,
  comboTextOf,
  expandCombo,
  formatCombo,
  HOTKEYS,
  keyName,
  parseCombo,
  tryParseCombo,
  type Combo,
  type HotkeyDef,
  type KeyLike,
  type Overrides,
} from './hotkeys'

/** localStorage key of the saved overrides: `{ "<action id>": "Ctrl+Alt+W" | null }`. */
export const HOTKEYS_KEY = 'jumpossh.hotkeys'

/**
 * Why a combination cannot be used:
 * - modifier: needs Ctrl or Alt (only the function keys may stand alone);
 * - terminal: the shell or a program in it needs this key (Ctrl+C, Alt+B, Ctrl+Left ...);
 * - reserved: the system or the web view uses it (Alt+F4, F5, F11, F12, zoom, developer tools ...);
 * - altgr: Ctrl+Alt+character is how many layouts type AltGr characters;
 * - meta: the Windows / Command key is not supported;
 * - unsupported: a key that cannot be named (Escape, Caps Lock, media keys ...);
 * - digit: the "go to tab" row needs a digit key 1-9.
 */
export type Problem = 'modifier' | 'terminal' | 'reserved' | 'altgr' | 'meta' | 'unsupported' | 'digit'

const LETTER = /^Key[A-Z]$/
const DIGIT = /^Digit[0-9]$/
const FUNCTION_KEY = /^F([1-9]|1[0-2])$/
const MODIFIER_KEY = /^(Control|Shift|Alt|Meta|OS)(Left|Right)$/
const PUNCTUATION = new Set(['Comma', 'Period', 'Slash', 'Semicolon', 'Quote', 'BracketLeft', 'BracketRight', 'Backslash', 'Minus', 'Equal', 'Backquote'])

/** Keys that stay free for the application with Ctrl alone; every other Ctrl+key is a shell or editing key. */
const CTRL_FREE = new Set(['Comma', 'Period', 'Semicolon', 'Quote', 'Backquote', 'Tab', 'PageUp', 'PageDown'])
/** Function keys the web view or the system acts on (reload, caret browsing, menu, full screen, developer tools). */
const RESERVED_FUNCTION_KEYS = new Set(['F5', 'F7', 'F10', 'F11', 'F12'])
/** Ctrl+Shift combinations of the web view (developer tools, hard reload, new window, clear data). */
const RESERVED_CTRL_SHIFT = new Set(['KeyI', 'KeyJ', 'KeyR', 'KeyN', 'Delete'])

/** Why a physical combination is not allowed, or null when it is. */
export function checkCombo(c: Combo): Problem | null {
  if (keyName(c.code) === null) return 'unsupported'

  if (FUNCTION_KEY.test(c.code)) {
    if (c.code === 'F4' && c.alt) return 'reserved' // closes the window
    if (RESERVED_FUNCTION_KEYS.has(c.code) && !c.alt) return 'reserved'
    return null
  }

  if (!c.ctrl && !c.alt) return 'modifier'
  const typing = LETTER.test(c.code) || DIGIT.test(c.code) || PUNCTUATION.has(c.code)

  if (c.ctrl && c.alt) {
    if (c.code === 'Delete') return 'reserved'
    return typing ? 'altgr' : null
  }

  if (c.ctrl) {
    if (c.shift) return RESERVED_CTRL_SHIFT.has(c.code) ? 'reserved' : null
    if (c.code === 'Minus' || c.code === 'Equal') return 'reserved' // zoom
    return CTRL_FREE.has(c.code) ? null : 'terminal'
  }

  // Alt without Ctrl: the shell reads Alt+key as Meta+key (word movement, history arguments ...).
  if (c.code === 'Tab' || c.code === 'Space') return 'reserved' // window switcher, window menu
  if (c.code === 'Backspace' || LETTER.test(c.code) || PUNCTUATION.has(c.code)) return 'terminal'
  if (DIGIT.test(c.code)) return c.shift ? 'terminal' : null
  return null
}

/** Like checkCombo, plus what this particular action needs. */
export function checkForAction(def: HotkeyDef, c: Combo): Problem | null {
  if (def.family === 'digits' && !/^Digit[1-9]$/.test(c.code)) return 'digit'
  return checkCombo(c)
}

/** The combination as it is stored for the action: a family keeps the digit 1 (the other digits follow). */
export function normalizeForAction(def: HotkeyDef, c: Combo): Combo {
  const canonical = parseCombo(formatCombo(c))
  return def.family === 'digits' ? { ...canonical, code: 'Digit1', key: '1' } : canonical
}

/** What a key press means while a new hotkey is being captured: nothing yet (only modifiers held), a usable combination, or a problem. */
export type Captured = { combo: Combo } | { problem: Problem } | null

/** Reads a key press as a new combination. Only modifiers held gives null (keep waiting). */
export function captureFromEvent(e: KeyLike): Captured {
  const code = e.code ?? ''
  if (MODIFIER_KEY.test(code)) return null
  if (e.metaKey) return { problem: 'meta' }
  if (!code || keyName(code) === null) return { problem: 'unsupported' }
  const combo = parseCombo(formatCombo({ code, key: '', ctrl: e.ctrlKey, shift: e.shiftKey, alt: e.altKey }))
  const problem = checkCombo(combo)
  return problem ? { problem } : { combo }
}

/** The modifiers held in an event as text ("Ctrl+Shift+"), to preview a combination while it is typed. */
export function heldModifiers(e: KeyLike): string {
  return `${e.ctrlKey ? 'Ctrl+' : ''}${e.altKey ? 'Alt+' : ''}${e.shiftKey ? 'Shift+' : ''}`
}

function defaultText(def: HotkeyDef): string {
  return formatCombo(parseCombo(def.defaultCombo))
}

/** Combinations that more than one action uses (should never happen with the defaults or after normalizeOverrides). */
export function findCollisions(overrides: Overrides, defs: readonly HotkeyDef[] = HOTKEYS): Array<{ combo: string; actions: string[] }> {
  const used = new Map<string, string[]>()
  for (const b of compileBindings(overrides, defs)) {
    const key = formatCombo(b.combo)
    const list = used.get(key) ?? []
    if (!list.includes(b.action)) list.push(b.action)
    used.set(key, list)
  }
  return [...used].filter(([, actions]) => actions.length > 1).map(([combo, actions]) => ({ combo, actions }))
}

/** The other actions that already use `combo` (any of the nine digit variants for a family row). */
export function findConflicts(def: HotkeyDef, combo: Combo, overrides: Overrides, defs: readonly HotkeyDef[] = HOTKEYS): HotkeyDef[] {
  const mine = new Set(expandCombo(def, combo).map(formatCombo))
  const found = new Map<string, HotkeyDef>()
  for (const b of compileBindings(overrides, defs)) {
    if (b.action === def.id || !mine.has(formatCombo(b.combo))) continue
    const owner = defs.find((d) => d.id === b.action)
    if (owner) found.set(owner.id, owner)
  }
  return [...found.values()]
}

/** New overrides with this action set to `combo` (null = no hotkey). A combination equal to the default removes the override. */
export function setBinding(overrides: Overrides, def: HotkeyDef, combo: Combo | null): Overrides {
  const next: Record<string, string | null> = { ...overrides }
  if (combo === null) next[def.id] = null
  else {
    const text = formatCombo(combo)
    if (text === defaultText(def)) delete next[def.id]
    else next[def.id] = text
  }
  return next
}

/**
 * Gives `combo` to `def` and hands the combination `def` has now to the one action that
 * used `combo` (it becomes unbound when `def` had none). Null when that is not possible:
 * several actions use `combo`, or the old combination is not allowed for the other action.
 */
export function swapBindings(overrides: Overrides, def: HotkeyDef, combo: Combo, defs: readonly HotkeyDef[] = HOTKEYS): Overrides | null {
  const conflicts = findConflicts(def, combo, overrides, defs)
  if (conflicts.length !== 1) return null
  const other = conflicts[0]!
  const mineText = comboTextOf(def, overrides)
  const mine = mineText ? tryParseCombo(mineText) : null
  if (mine && checkForAction(other, mine)) return null
  const next = setBinding(setBinding(overrides, other, mine ? normalizeForAction(other, mine) : null), def, combo)
  return findCollisions(next, defs).length === 0 ? next : null
}

export type AssignResult =
  | { status: 'ok' }
  | { status: 'invalid'; problem: Problem }
  | { status: 'conflict'; others: HotkeyDef[]; canSwap: boolean }

/** Tries to give an action a combination (null = remove its hotkey). Returns the verdict and the overrides to keep. */
export function assignBinding(
  overrides: Overrides,
  id: string,
  combo: Combo | null,
  defs: readonly HotkeyDef[] = HOTKEYS,
): { result: AssignResult; overrides: Overrides } {
  const def = defs.find((d) => d.id === id)
  if (!def) return { result: { status: 'invalid', problem: 'unsupported' }, overrides }
  if (combo === null) return { result: { status: 'ok' }, overrides: setBinding(overrides, def, null) }
  const problem = checkForAction(def, combo)
  if (problem) return { result: { status: 'invalid', problem }, overrides }
  const wanted = normalizeForAction(def, combo)
  const others = findConflicts(def, wanted, overrides, defs)
  if (others.length > 0) {
    return { result: { status: 'conflict', others, canSwap: swapBindings(overrides, def, wanted, defs) !== null }, overrides }
  }
  return { result: { status: 'ok' }, overrides: setBinding(overrides, def, wanted) }
}

/**
 * Turns whatever was read from storage into valid overrides: unknown actions, unreadable or
 * disallowed combinations and anything that is not an object are dropped, an override equal to
 * the default is dropped, and when two actions would share a combination the later override loses.
 */
export function normalizeOverrides(raw: unknown, defs: readonly HotkeyDef[] = HOTKEYS): Overrides {
  if (raw === null || typeof raw !== 'object' || Array.isArray(raw)) return {}
  const source = raw as Record<string, unknown>
  const out: Record<string, string | null> = {}
  for (const def of defs) {
    if (!Object.prototype.hasOwnProperty.call(source, def.id)) continue
    const value = source[def.id]
    if (value === null) {
      out[def.id] = null
      continue
    }
    if (typeof value !== 'string') continue
    const combo = tryParseCombo(value)
    if (!combo || checkForAction(def, combo)) continue
    const text = formatCombo(normalizeForAction(def, combo))
    if (text !== defaultText(def)) out[def.id] = text
  }
  for (let guard = defs.length; guard > 0; guard--) {
    const clash = findCollisions(out, defs)[0]
    if (!clash) break
    const loser = [...clash.actions].reverse().find((id) => Object.prototype.hasOwnProperty.call(out, id))
    if (!loser) break
    delete out[loser]
  }
  return out
}

/** True when the user changed this action (a custom combination or "none"). */
export function isCustomized(def: HotkeyDef, overrides: Overrides): boolean {
  return Object.prototype.hasOwnProperty.call(overrides, def.id)
}
