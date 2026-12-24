import { onBeforeUnmount, onMounted } from 'vue'
import { findHotkey, type KeyLike } from '../models/hotkeys'
import { activeBindings } from './useHotkeyBindings'
import { isModalOpen } from './useModalStack'

export type HotkeyActions = Record<string, () => void>

/** The part of a keydown event the dispatcher needs; a real KeyboardEvent satisfies it. */
export interface HotkeyEvent extends KeyLike {
  repeat: boolean
  isComposing: boolean
  target: EventTarget | null
  preventDefault(): void
  stopPropagation(): void
}

/**
 * Runs the action bound to a pressed shortcut. Returns true when the event was a shortcut that
 * was handled (it must not reach the terminal). Nothing happens while a modal dialog is open.
 */
export function dispatchHotkey(e: HotkeyEvent, actions: HotkeyActions, modalOpen: boolean): boolean {
  if (e.isComposing || modalOpen) return false
  const def = findHotkey(e, activeBindings())
  if (!def || def.builtin) return false
  const run = actions[def.id]
  if (!run) return false
  if (def.ignoreIn && e.target instanceof Element && e.target.closest(def.ignoreIn)) return false
  e.preventDefault()
  e.stopPropagation()
  if (def.once && e.repeat) return true
  run()
  return true
}

/**
 * Binds the current application shortcuts (see useHotkeyBindings.ts) to actions for the lifetime
 * of the calling component. The listener sits on the window in the capture phase, so it runs before xterm sees
 * the key and the key is never sent to the shell.
 */
export function useHotkeys(actions: HotkeyActions) {
  const onKeydown = (e: KeyboardEvent) => {
    dispatchHotkey(e, actions, isModalOpen())
  }
  onMounted(() => window.addEventListener('keydown', onKeydown, true))
  onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown, true))
}
