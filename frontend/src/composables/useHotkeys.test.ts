import { describe, expect, it, vi } from 'vitest'
import { isHotkey, parseCombo } from '../models/hotkeys'
import { activeBindings, useHotkeyBindings } from './useHotkeyBindings'
import { dispatchHotkey, type HotkeyEvent } from './useHotkeys'

function event(code: string, mods: Partial<HotkeyEvent> = {}): HotkeyEvent & { prevented: boolean; stopped: boolean } {
  const e = {
    code,
    key: '',
    ctrlKey: false,
    shiftKey: false,
    altKey: false,
    metaKey: false,
    repeat: false,
    isComposing: false,
    target: null as EventTarget | null,
    prevented: false,
    stopped: false,
    preventDefault() {
      e.prevented = true
    },
    stopPropagation() {
      e.stopped = true
    },
    ...mods,
  }
  return e
}

describe('dispatchHotkey', () => {
  it('runs the bound action and keeps the key away from the terminal', () => {
    const close = vi.fn()
    const e = event('KeyW', { ctrlKey: true, shiftKey: true })
    expect(dispatchHotkey(e, { 'tab.close': close }, false)).toBe(true)
    expect(close).toHaveBeenCalledTimes(1)
    expect(e.prevented && e.stopped).toBe(true)
  })

  it('does nothing while a modal is open', () => {
    const close = vi.fn()
    const e = event('KeyW', { ctrlKey: true, shiftKey: true })
    expect(dispatchHotkey(e, { 'tab.close': close }, true)).toBe(false)
    expect(close).not.toHaveBeenCalled()
    expect(e.prevented).toBe(false)
  })

  it('ignores keys without a bound action and the built-in clipboard keys', () => {
    expect(dispatchHotkey(event('KeyW', { ctrlKey: true, shiftKey: true }), {}, false)).toBe(false)
    expect(dispatchHotkey(event('KeyC', { ctrlKey: true, shiftKey: true }), { 'clipboard.copy': vi.fn() }, false)).toBe(false)
    expect(dispatchHotkey(event('KeyA'), {}, false)).toBe(false)
  })

  it('does not repeat one-shot shortcuts while the key is held, but cycling tabs repeats', () => {
    const close = vi.fn()
    const next = vi.fn()
    dispatchHotkey(event('KeyW', { ctrlKey: true, shiftKey: true, repeat: true }), { 'tab.close': close }, false)
    dispatchHotkey(event('Tab', { ctrlKey: true, repeat: true }), { 'tab.next': next }, false)
    expect(close).not.toHaveBeenCalled()
    expect(next).toHaveBeenCalledTimes(1)
  })

  it('leaves Alt+arrows to the file panel when the key comes from inside it', () => {
    const panel = document.createElement('section')
    panel.className = 'sftp'
    const inner = document.createElement('div')
    panel.append(inner)
    const left = vi.fn()
    expect(dispatchHotkey(event('ArrowLeft', { altKey: true, target: inner }), { 'pane.left': left }, false)).toBe(false)
    expect(left).not.toHaveBeenCalled()
    expect(dispatchHotkey(event('ArrowLeft', { altKey: true, target: document.body }), { 'pane.left': left }, false)).toBe(true)
  })

  it('follows the user\'s bindings: the new combination works, the old one does not', () => {
    const hk = useHotkeyBindings()
    const close = vi.fn()
    try {
      hk.assign('tab.close', parseCombo('Ctrl+Alt+Left'))
      expect(dispatchHotkey(event('ArrowLeft', { ctrlKey: true, altKey: true }), { 'tab.close': close }, false)).toBe(true)
      expect(close).toHaveBeenCalledTimes(1)
      const old = event('KeyW', { ctrlKey: true, shiftKey: true })
      expect(dispatchHotkey(old, { 'tab.close': close }, false)).toBe(false)
      expect(old.prevented).toBe(false) // the key now belongs to the terminal again
    } finally {
      hk.resetAll()
    }
  })

  it('opens the help on F1 and keeps it away from the terminal', () => {
    const help = vi.fn()
    const e = event('F1')
    expect(dispatchHotkey(e, { 'help.open': help }, false)).toBe(true)
    expect(help).toHaveBeenCalledTimes(1)
    expect(e.prevented && e.stopped).toBe(true)
    expect(isHotkey(event('F1'), activeBindings())).toBe(true)
  })

  it('skips input method composition', () => {
    const f = vi.fn()
    expect(dispatchHotkey(event('Comma', { ctrlKey: true, isComposing: true }), { 'settings.open': f }, false)).toBe(false)
  })
})
