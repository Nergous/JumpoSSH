import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import {
  assignBinding,
  captureFromEvent,
  checkCombo,
  findCollisions,
  findConflicts,
  HOTKEYS_KEY,
  normalizeOverrides,
  setBinding,
  swapBindings,
} from './hotkeyConfig'
import { compileBindings, findHotkey, formatCombo, HOTKEYS, parseCombo, type KeyLike, type Overrides } from './hotkeys'
import { loadOverrides, reloadHotkeys, useHotkeyBindings } from '../composables/useHotkeyBindings'

const def = (id: string) => HOTKEYS.find((d) => d.id === id)!

const ev = (code: string, mods: Partial<KeyLike> = {}): KeyLike => ({
  code,
  key: '',
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
  ...mods,
})

describe('checkCombo', () => {
  const problem = (text: string) => checkCombo(parseCombo(text))

  it('accepts the defaults of every action', () => {
    for (const d of HOTKEYS) expect(problem(d.defaultCombo), d.id).toBeNull()
  })

  it('needs Ctrl or Alt, except for function keys', () => {
    expect(problem('T')).toBe('modifier')
    expect(problem('Shift+T')).toBe('modifier')
    expect(problem('Tab')).toBe('modifier')
    expect(problem('Shift+Tab')).toBe('modifier')
    expect(problem('F1')).toBeNull()
    expect(problem('F9')).toBeNull()
    expect(problem('Shift+F2')).toBeNull()
  })

  it('refuses what the shell needs', () => {
    for (const text of ['Ctrl+C', 'Ctrl+D', 'Ctrl+Z', 'Ctrl+L', 'Ctrl+R', 'Ctrl+A', 'Ctrl+E', 'Ctrl+W', 'Ctrl+U', 'Ctrl+S', 'Ctrl+F', 'Ctrl+Left', 'Ctrl+Backspace', 'Ctrl+Enter', 'Ctrl+5']) {
      expect(problem(text), text).toBe('terminal')
    }
    for (const text of ['Alt+B', 'Alt+F', 'Alt+D', 'Alt+.', 'Alt+Backspace', 'Alt+Shift+9']) {
      expect(problem(text), text).toBe('terminal')
    }
  })

  it('leaves free what is not a shell key', () => {
    for (const text of ['Ctrl+,', 'Ctrl+.', 'Ctrl+;', 'Ctrl+Tab', 'Ctrl+PageDown', 'Ctrl+Shift+S', 'Ctrl+Shift+Left', 'Alt+1', 'Alt+Left', 'Alt+Enter', 'Alt+Shift+Up', 'Alt+F1', 'Ctrl+F1']) {
      expect(problem(text), text).toBeNull()
    }
  })

  it('refuses what the window or the system uses', () => {
    for (const text of ['F5', 'F11', 'F12', 'F10', 'F7', 'Alt+F4', 'Ctrl+-', 'Ctrl+=', 'Alt+Tab', 'Alt+Space', 'Ctrl+Shift+I', 'Ctrl+Shift+J', 'Ctrl+Shift+R', 'Ctrl+Shift+N', 'Ctrl+Alt+Delete']) {
      expect(problem(text), text).toBe('reserved')
    }
  })

  it('refuses Ctrl+Alt with a typing key (AltGr), but not with a navigation key', () => {
    expect(problem('Ctrl+Alt+Q')).toBe('altgr')
    expect(problem('Ctrl+Alt+7')).toBe('altgr')
    expect(problem('Ctrl+Alt+,')).toBe('altgr')
    expect(problem('Ctrl+Alt+Left')).toBeNull()
    expect(problem('Ctrl+Alt+F3')).toBeNull()
  })
})

describe('captureFromEvent', () => {
  it('waits while only modifiers are held', () => {
    expect(captureFromEvent(ev('ControlLeft', { ctrlKey: true }))).toBeNull()
    expect(captureFromEvent(ev('ShiftRight', { shiftKey: true }))).toBeNull()
    expect(captureFromEvent(ev('AltLeft', { altKey: true }))).toBeNull()
    expect(captureFromEvent(ev('MetaLeft', { metaKey: true }))).toBeNull()
  })

  it('turns a press into a combination by the physical key', () => {
    // `key` is a Cyrillic letter (Russian layout), the physical key is still KeyK
    const c = captureFromEvent({ ...ev('KeyK', { ctrlKey: true, shiftKey: true }), key: 'Л' })
    expect(c && 'combo' in c && formatCombo(c.combo)).toBe('Ctrl+Shift+K')
    const f = captureFromEvent(ev('F2'))
    expect(f && 'combo' in f && formatCombo(f.combo)).toBe('F2')
  })

  it('reports why a press cannot be used', () => {
    expect(captureFromEvent(ev('KeyK'))).toEqual({ problem: 'modifier' })
    expect(captureFromEvent(ev('KeyC', { ctrlKey: true }))).toEqual({ problem: 'terminal' })
    expect(captureFromEvent(ev('F5'))).toEqual({ problem: 'reserved' })
    expect(captureFromEvent(ev('KeyK', { ctrlKey: true, metaKey: true }))).toEqual({ problem: 'meta' })
    expect(captureFromEvent(ev('CapsLock', { ctrlKey: true }))).toEqual({ problem: 'unsupported' })
    expect(captureFromEvent(ev('', { ctrlKey: true }))).toEqual({ problem: 'unsupported' })
  })
})

describe('conflicts', () => {
  it('names the other action that uses a combination', () => {
    expect(findConflicts(def('tab.close'), parseCombo('Ctrl+Shift+F'), {}).map((d) => d.id)).toEqual(['files.toggle'])
    expect(findConflicts(def('tab.close'), parseCombo('Ctrl+Shift+K'), {})).toEqual([])
  })

  it('does not count the action itself', () => {
    expect(findConflicts(def('tab.close'), parseCombo('Ctrl+Shift+W'), {})).toEqual([])
  })

  it('sees a combination the user moved to another action, and not one that was given up', () => {
    const overrides: Overrides = { 'files.toggle': 'Ctrl+Shift+K' }
    expect(findConflicts(def('tab.close'), parseCombo('Ctrl+Shift+K'), overrides).map((d) => d.id)).toEqual(['files.toggle'])
    expect(findConflicts(def('tab.close'), parseCombo('Ctrl+Shift+F'), overrides)).toEqual([])
  })

  it('checks all nine digits of the go-to-tab row', () => {
    const overrides: Overrides = { 'pane.left': 'Ctrl+Alt+Left' }
    expect(findConflicts(def('tab.goto'), parseCombo('Alt+1'), overrides)).toEqual([])
    const taken: Overrides = { 'terminal.search': 'Alt+5' }
    expect(findConflicts(def('tab.goto'), parseCombo('Alt+1'), taken).map((d) => d.id)).toEqual(['terminal.search'])
    // and the other way round: a single action cannot take one digit of an occupied family
    expect(assignBinding({}, 'terminal.search', parseCombo('Alt+5')).result).toMatchObject({ status: 'conflict' })
  })

  it('finds no collisions among the defaults', () => {
    expect(findCollisions({})).toEqual([])
  })
})

describe('assignBinding', () => {
  it('stores a valid combination as an override', () => {
    const { result, overrides } = assignBinding({}, 'tab.close', parseCombo('ctrl+alt+Left')) // modifier names are case-insensitive
    expect(result.status).toBe('ok')
    expect(overrides).toEqual({ 'tab.close': 'Ctrl+Alt+Left' })
  })

  it('drops the override when the new combination equals the default', () => {
    const first = assignBinding({}, 'tab.close', parseCombo('Ctrl+Shift+K')).overrides
    expect(first).toEqual({ 'tab.close': 'Ctrl+Shift+K' })
    expect(assignBinding(first, 'tab.close', parseCombo('Ctrl+Shift+W')).overrides).toEqual({})
  })

  it('removes a hotkey with null and remembers it as an explicit "none"', () => {
    expect(assignBinding({}, 'help.open', null)).toMatchObject({ result: { status: 'ok' }, overrides: { 'help.open': null } })
  })

  it('refuses a combination the rules do not allow and keeps the overrides', () => {
    const before: Overrides = { 'tab.close': 'Ctrl+Alt+Left' }
    const { result, overrides } = assignBinding(before, 'split.down', parseCombo('Ctrl+C'))
    expect(result).toEqual({ status: 'invalid', problem: 'terminal' })
    expect(overrides).toBe(before)
  })

  it('reports a conflict without changing anything', () => {
    const { result, overrides } = assignBinding({}, 'tab.close', parseCombo('Ctrl+Shift+F'))
    expect(result.status).toBe('conflict')
    if (result.status === 'conflict') {
      expect(result.others.map((d) => d.id)).toEqual(['files.toggle'])
      expect(result.canSwap).toBe(true)
    }
    expect(overrides).toEqual({})
  })

  it('needs a digit for the go-to-tab row, and keeps the digit 1 as its base', () => {
    expect(assignBinding({}, 'tab.goto', parseCombo('Ctrl+Alt+Left')).result).toEqual({ status: 'invalid', problem: 'digit' })
    expect(assignBinding({}, 'tab.goto', parseCombo('Ctrl+Shift+7')).overrides).toEqual({ 'tab.goto': 'Ctrl+Shift+1' })
  })

  it('ignores an unknown action', () => {
    expect(assignBinding({}, 'nope', parseCombo('Ctrl+Alt+K')).result.status).toBe('invalid')
  })
})

describe('swapBindings', () => {
  it('gives each action the combination of the other', () => {
    const next = swapBindings({}, def('tab.close'), parseCombo('Ctrl+Shift+F'))!
    expect(next).toEqual({ 'tab.close': 'Ctrl+Shift+F', 'files.toggle': 'Ctrl+Shift+W' })
    expect(findCollisions(next)).toEqual([])
    const bindings = compileBindings(next)
    expect(findHotkey(ev('KeyF', { ctrlKey: true, shiftKey: true }), bindings)?.id).toBe('tab.close')
    expect(findHotkey(ev('KeyW', { ctrlKey: true, shiftKey: true }), bindings)?.id).toBe('files.toggle')
  })

  it('leaves the other action without a hotkey when this one had none', () => {
    const next = swapBindings({ 'tab.close': null }, def('tab.close'), parseCombo('Ctrl+Shift+F'))!
    expect(next).toEqual({ 'tab.close': 'Ctrl+Shift+F', 'files.toggle': null })
  })

  it('refuses when the old combination does not suit the other action', () => {
    // "go to tab" needs a digit, but Ctrl+Shift+E is not one
    expect(swapBindings({}, def('split.right'), parseCombo('Alt+1'))).toBeNull()
  })

  it('refuses when there is no single owner', () => {
    expect(swapBindings({}, def('tab.close'), parseCombo('Ctrl+Shift+K'))).toBeNull()
  })
})

describe('setBinding', () => {
  it('does not change its input', () => {
    const before: Overrides = { 'tab.close': 'Ctrl+Alt+Left' }
    setBinding(before, def('tab.close'), null)
    expect(before).toEqual({ 'tab.close': 'Ctrl+Alt+Left' })
  })
})

describe('normalizeOverrides', () => {
  it('keeps valid entries in canonical form', () => {
    expect(normalizeOverrides({ 'tab.close': 'shift+ctrl+k', 'help.open': null })).toEqual({ 'tab.close': 'Ctrl+Shift+K', 'help.open': null })
  })

  it('drops unknown actions, wrong types and unreadable combinations', () => {
    expect(
      normalizeOverrides({ 'no.such': 'Ctrl+Alt+K', 'tab.close': 42, 'split.right': 'Ctrl+Foo', 'split.down': '', 'files.toggle': ['Ctrl+Alt+K'] }),
    ).toEqual({})
  })

  it('drops combinations that are not allowed', () => {
    expect(normalizeOverrides({ 'tab.close': 'Ctrl+C', 'split.right': 'K', 'files.toggle': 'F5', 'tab.goto': 'Ctrl+Alt+Left' })).toEqual({})
  })

  it('drops an override equal to the default', () => {
    expect(normalizeOverrides({ 'tab.close': 'Ctrl+Shift+W' })).toEqual({})
  })

  it('resolves two actions that claim one combination: the first in registry order wins', () => {
    const fixed = normalizeOverrides({ 'tab.close': 'Ctrl+Alt+Left', 'split.right': 'Ctrl+Alt+Left' })
    expect(findCollisions(fixed)).toEqual([])
    expect(Object.keys(fixed)).toHaveLength(1)
  })

  it('drops an override that takes the default combination of an untouched action', () => {
    expect(normalizeOverrides({ 'tab.close': 'Ctrl+Shift+F' })).toEqual({})
  })

  it('accepts only plain objects', () => {
    for (const raw of [null, undefined, 5, 'text', ['tab.close'], true]) expect(normalizeOverrides(raw)).toEqual({})
  })

  it('ignores inherited property names', () => {
    expect(normalizeOverrides(JSON.parse('{"__proto__": "Ctrl+Alt+K", "constructor": null}'))).toEqual({})
  })
})

describe('persistence', () => {
  beforeEach(() => {
    localStorage.clear()
    reloadHotkeys()
  })
  afterEach(() => {
    localStorage.clear()
    reloadHotkeys()
  })

  it('saves only the overrides and survives a reload', () => {
    const hk = useHotkeyBindings()
    expect(hk.assign('tab.close', parseCombo('Ctrl+Alt+Left')).status).toBe('ok')
    expect(hk.assign('help.open', null).status).toBe('ok')
    expect(JSON.parse(localStorage.getItem(HOTKEYS_KEY)!)).toEqual({ 'tab.close': 'Ctrl+Alt+Left', 'help.open': null })
    expect(loadOverrides()).toEqual({ 'tab.close': 'Ctrl+Alt+Left', 'help.open': null })
    reloadHotkeys()
    expect(hk.keyText('tab.close')).toBe('Ctrl+Alt+Left')
    expect(hk.keyText('help.open')).toBe('')
    expect(hk.keyText('settings.open')).toBe('Ctrl+,')
  })

  it('does not store anything while everything is at its default', () => {
    const hk = useHotkeyBindings()
    hk.assign('tab.close', parseCombo('Ctrl+Alt+Left'))
    hk.reset('tab.close')
    expect(localStorage.getItem(HOTKEYS_KEY)).toBeNull()
    expect(hk.keyText('tab.close')).toBe('Ctrl+Shift+W')
  })

  it('swaps through the state and keeps the result', () => {
    const hk = useHotkeyBindings()
    const verdict = hk.assign('tab.close', parseCombo('Ctrl+Shift+F'))
    expect(verdict.status).toBe('conflict')
    expect(hk.keyText('tab.close')).toBe('Ctrl+Shift+W')
    expect(hk.swap('tab.close', parseCombo('Ctrl+Shift+F'))).toBe(true)
    expect(hk.keyText('tab.close')).toBe('Ctrl+Shift+F')
    expect(hk.keyText('files.toggle')).toBe('Ctrl+Shift+W')
    expect(loadOverrides()).toEqual({ 'tab.close': 'Ctrl+Shift+F', 'files.toggle': 'Ctrl+Shift+W' })
  })

  it('resets one action and all of them', () => {
    const hk = useHotkeyBindings()
    hk.assign('tab.close', parseCombo('Ctrl+Alt+Left'))
    hk.assign('split.right', null)
    expect(hk.rows.value.filter((r) => r.customized).map((r) => r.id)).toEqual(['tab.close', 'split.right'])
    expect(hk.reset('split.right').status).toBe('ok')
    expect(hk.keyText('split.right')).toBe('Ctrl+Shift+E')
    hk.resetAll()
    expect(hk.rows.value.some((r) => r.customized)).toBe(false)
    expect(localStorage.getItem(HOTKEYS_KEY)).toBeNull()
  })

  it('reports a conflict when resetting an action whose default was taken meanwhile', () => {
    const hk = useHotkeyBindings()
    hk.assign('tab.close', parseCombo('Ctrl+Alt+Left'))
    hk.assign('files.toggle', parseCombo('Ctrl+Shift+W'))
    const verdict = hk.reset('tab.close')
    expect(verdict.status).toBe('conflict')
    expect(hk.keyText('tab.close')).toBe('Ctrl+Alt+Left')
  })

  it('quotes the current hotkey in a tooltip', () => {
    const hk = useHotkeyBindings()
    expect(hk.titleWith('Settings', 'settings.open')).toBe('Settings (Ctrl+,)')
    hk.assign('settings.open', null)
    expect(hk.titleWith('Settings', 'settings.open')).toBe('Settings')
  })

  it('starts from the defaults when the stored value is corrupt', () => {
    for (const raw of ['{not json', 'null', '[]', '"text"', '{"tab.close":"Ctrl+C","ghost":"Ctrl+Alt+K"}']) {
      localStorage.setItem(HOTKEYS_KEY, raw)
      reloadHotkeys()
      const hk = useHotkeyBindings()
      expect(hk.rows.value.every((r) => !r.customized), raw).toBe(true)
      expect(hk.keyText('tab.close'), raw).toBe('Ctrl+Shift+W')
    }
  })

  it('keeps the valid part of a partly valid store', () => {
    localStorage.setItem(HOTKEYS_KEY, JSON.stringify({ 'tab.close': 'Ctrl+Alt+Left', 'split.right': 'Ctrl+C', ghost: 'Ctrl+Alt+K' }))
    reloadHotkeys()
    const hk = useHotkeyBindings()
    expect(hk.keyText('tab.close')).toBe('Ctrl+Alt+Left')
    expect(hk.keyText('split.right')).toBe('Ctrl+Shift+E')
  })
})
