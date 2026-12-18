import { describe, expect, it } from 'vitest'
import {
  compileBindings,
  displayCombo,
  expandCombo,
  findHotkey,
  formatCombo,
  HOTKEYS,
  isHotkey,
  keyName,
  matchCombo,
  neighborPane,
  parseCombo,
  tryParseCombo,
  type KeyLike,
} from './hotkeys'

const ev = (code: string, mods: Partial<KeyLike> = {}, key = ''): KeyLike => ({
  code,
  key,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
  ...mods,
})

describe('parseCombo', () => {
  it('turns letters, digits and names into physical key codes', () => {
    expect(parseCombo('Ctrl+Shift+T')).toMatchObject({ code: 'KeyT', ctrl: true, shift: true, alt: false })
    expect(parseCombo('Alt+9')).toMatchObject({ code: 'Digit9', alt: true, ctrl: false })
    expect(parseCombo('Ctrl+,')).toMatchObject({ code: 'Comma', ctrl: true })
    expect(parseCombo('Alt+Left')).toMatchObject({ code: 'ArrowLeft' })
    expect(parseCombo('Ctrl+PageDown')).toMatchObject({ code: 'PageDown' })
    expect(parseCombo('F1')).toMatchObject({ code: 'F1', ctrl: false, shift: false, alt: false })
    expect(parseCombo('Ctrl+Alt+F12')).toMatchObject({ code: 'F12', ctrl: true, alt: true })
  })

  it('rejects a key or modifier it does not know', () => {
    expect(() => parseCombo('Ctrl+Foo')).toThrow()
    expect(tryParseCombo('Meta+T')).toBeNull()
    expect(tryParseCombo('Ctrl+Ctrl+T')).toBeNull()
    expect(tryParseCombo('F13')).toBeNull()
    expect(tryParseCombo('')).toBeNull()
    expect(tryParseCombo('Ctrl+')).toBeNull()
  })
})

describe('formatCombo', () => {
  it('writes the canonical text, modifiers first in the order Ctrl, Alt, Shift', () => {
    expect(formatCombo(parseCombo('Shift+Alt+Ctrl+x'))).toBe('Ctrl+Alt+Shift+X')
    expect(formatCombo(parseCombo('Alt+Up'))).toBe('Alt+Up')
    expect(formatCombo(parseCombo('Ctrl+,'))).toBe('Ctrl+,')
  })

  it('round-trips every supported key', () => {
    for (const name of ['A', 'Z', '0', '9', 'F1', 'F12', 'Tab', 'Enter', 'Space', 'Backspace', 'Delete', 'Insert', 'Home', 'End', 'PageUp', 'PageDown', 'Left', 'Right', 'Up', 'Down', ',', '.', '/', ';', "'", '[', ']', '\\', '-', '=', '`']) {
      const combo = parseCombo(`Ctrl+${name}`)
      expect(formatCombo(combo), name).toBe(`Ctrl+${name}`)
      expect(keyName(combo.code), name).toBe(name)
    }
  })

  it('has no name for an unsupported key', () => {
    expect(keyName('Escape')).toBeNull()
    expect(keyName('F13')).toBeNull()
  })
})

describe('matchCombo', () => {
  const ctrlShiftT = parseCombo('Ctrl+Shift+T')

  it('matches by the physical key, so another keyboard layout still works', () => {
    // Russian layout: `key` is a Cyrillic letter, but the physical key is still KeyT
    expect(matchCombo(ev('KeyT', { ctrlKey: true, shiftKey: true }, 'Е'), ctrlShiftT)).toBe(true)
  })

  it('needs exactly the same modifiers', () => {
    expect(matchCombo(ev('KeyT', { ctrlKey: true }), ctrlShiftT)).toBe(false)
    expect(matchCombo(ev('KeyT', { ctrlKey: true, shiftKey: true, altKey: true }), ctrlShiftT)).toBe(false)
    expect(matchCombo(ev('KeyT', { ctrlKey: true, shiftKey: true, metaKey: true }), ctrlShiftT)).toBe(false)
  })

  it('falls back to the key text when the event has no code', () => {
    expect(matchCombo(ev('', { ctrlKey: true, shiftKey: true }, 'T'), ctrlShiftT)).toBe(true)
    expect(matchCombo(ev('', { ctrlKey: true, shiftKey: true }, 'x'), ctrlShiftT)).toBe(false)
  })

  it('matches a function key without modifiers', () => {
    expect(matchCombo(ev('F1'), parseCombo('F1'))).toBe(true)
    expect(matchCombo(ev('F1', { ctrlKey: true }), parseCombo('F1'))).toBe(false)
  })
})

describe('registry', () => {
  it('finds the action of every default shortcut and ids are unique', () => {
    expect(new Set(HOTKEYS.map((d) => d.id)).size).toBe(HOTKEYS.length)
    expect(findHotkey(ev('Digit3', { altKey: true }))?.id).toBe('tab.goto.3')
    expect(findHotkey(ev('Digit9', { altKey: true }))?.id).toBe('tab.goto.9')
    expect(findHotkey(ev('Tab', { ctrlKey: true }))?.id).toBe('tab.next')
    expect(findHotkey(ev('PageDown', { ctrlKey: true }))?.id).toBe('tab.next.alt')
    expect(findHotkey(ev('Tab', { ctrlKey: true, shiftKey: true }))?.id).toBe('tab.prev')
    expect(findHotkey(ev('PageUp', { ctrlKey: true }))?.id).toBe('tab.prev.alt')
    expect(findHotkey(ev('KeyW', { ctrlKey: true, shiftKey: true }))?.id).toBe('tab.close')
    expect(findHotkey(ev('KeyE', { ctrlKey: true, shiftKey: true }))?.id).toBe('split.right')
    expect(findHotkey(ev('KeyO', { ctrlKey: true, shiftKey: true }))?.id).toBe('split.down')
    expect(findHotkey(ev('KeyF', { ctrlKey: true, shiftKey: true }))?.id).toBe('files.toggle')
    expect(findHotkey(ev('Comma', { ctrlKey: true }))?.id).toBe('settings.open')
    expect(findHotkey(ev('ArrowUp', { altKey: true }))?.id).toBe('pane.up')
    expect(findHotkey(ev('F1'))?.id).toBe('help.open')
  })

  it('registers the terminal search shortcut, on the physical key and without touching Ctrl+F', () => {
    const search = HOTKEYS.find((d) => d.id === 'terminal.search')!
    expect(search.defaultCombo).toBe('Ctrl+Shift+S')
    expect(search.label).toBe('keys.actions.terminalSearch')
    expect(findHotkey(ev('KeyS', { ctrlKey: true, shiftKey: true }, 'Ы'))?.id).toBe('terminal.search') // Russian layout
    expect(isHotkey(ev('KeyS', { ctrlKey: true, shiftKey: true }))).toBe(true) // never sent to the shell
    expect(findHotkey(ev('KeyF', { ctrlKey: true }))).toBeNull() // Ctrl+F stays with the shell
    expect(findHotkey(ev('KeyS', { ctrlKey: true }))).toBeNull() // Ctrl+S (XOFF) too
  })

  it('has no clashes between two default shortcuts', () => {
    const seen = new Map<string, string>()
    for (const b of compileBindings()) {
      const id = formatCombo(b.combo)
      expect(seen.get(id), `${id} is used twice`).toBeUndefined()
      seen.set(id, b.def.id)
    }
  })

  it('leaves ordinary typing and the shell alone', () => {
    expect(findHotkey(ev('KeyT'))).toBeNull()
    expect(findHotkey(ev('KeyC', { ctrlKey: true }))).toBeNull() // Ctrl+C reaches the shell
    expect(findHotkey(ev('KeyA', { altKey: true }))).toBeNull()
    expect(findHotkey(ev('Tab'))).toBeNull()
  })

  it('reserves the shortcuts for the terminal, but not the built-in clipboard keys', () => {
    expect(isHotkey(ev('KeyW', { ctrlKey: true, shiftKey: true }))).toBe(true)
    expect(isHotkey(ev('F1'))).toBe(true)
    expect(isHotkey(ev('KeyC', { ctrlKey: true, shiftKey: true }))).toBe(false)
    expect(findHotkey(ev('KeyC', { ctrlKey: true, shiftKey: true }))?.id).toBe('clipboard.copy')
  })
})

describe('bindings with overrides', () => {
  it('expands the "go to tab" row to nine digit combinations that follow its modifiers', () => {
    const def = HOTKEYS.find((d) => d.id === 'tab.goto')!
    expect(expandCombo(def, parseCombo('Ctrl+Alt+1')).map((c) => c.code)).toEqual(['Digit1', 'Digit2', 'Digit3', 'Digit4', 'Digit5', 'Digit6', 'Digit7', 'Digit8', 'Digit9'])
    expect(expandCombo(def, parseCombo('Alt+Left'))).toEqual([])
    const bindings = compileBindings({ 'tab.goto': 'Ctrl+Alt+1' })
    expect(findHotkey(ev('Digit4', { ctrlKey: true, altKey: true }), bindings)?.id).toBe('tab.goto.4')
    expect(findHotkey(ev('Digit4', { altKey: true }), bindings)).toBeNull()
  })

  it('uses the user combination instead of the default, and none when removed', () => {
    const bindings = compileBindings({ 'tab.close': 'Ctrl+Alt+W', 'help.open': null })
    expect(findHotkey(ev('KeyW', { ctrlKey: true, altKey: true }), bindings)?.id).toBe('tab.close')
    expect(findHotkey(ev('KeyW', { ctrlKey: true, shiftKey: true }), bindings)).toBeNull()
    expect(findHotkey(ev('F1'), bindings)).toBeNull()
  })

  it('shows combinations the way people write them', () => {
    const goto = HOTKEYS.find((d) => d.id === 'tab.goto')!
    const search = HOTKEYS.find((d) => d.id === 'terminal.search')!
    expect(displayCombo(goto, {})).toBe('Alt+1…9')
    expect(displayCombo(goto, { 'tab.goto': 'Ctrl+Alt+1' })).toBe('Ctrl+Alt+1…9')
    expect(displayCombo(search, {})).toBe('Ctrl+Shift+S')
    expect(displayCombo(search, { 'terminal.search': null })).toBe('')
  })
})

describe('neighborPane', () => {
  it('moves along the split direction only and stops at the ends', () => {
    expect(neighborPane('row', 3, 1, 'left')).toBe(0)
    expect(neighborPane('row', 3, 1, 'right')).toBe(2)
    expect(neighborPane('row', 3, 2, 'right')).toBeNull()
    expect(neighborPane('row', 3, 1, 'up')).toBeNull()
    expect(neighborPane('column', 2, 0, 'down')).toBe(1)
    expect(neighborPane('column', 2, 0, 'up')).toBeNull()
    expect(neighborPane('column', 2, 0, 'left')).toBeNull()
  })
})
