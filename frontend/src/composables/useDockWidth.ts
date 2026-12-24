import { onBeforeUnmount, ref } from 'vue'
import { readText, writeText } from '../lib/storage'

export const DOCK_KEY = 'jumpossh.dockWidth'
export const MIN_DOCK = 340
export const DEFAULT_DOCK = 440
/** Room kept for the terminals next to the dock. */
const MIN_TERMINAL = 420
/** Pixels per arrow key press; Shift makes it bigger. */
export const KEY_STEP = 20
export const KEY_STEP_BIG = 80

/** Keeps a dock width between its minimum and what the window leaves after the terminals' share. */
export function clampDock(width: number, viewport: number): number {
  return Math.max(MIN_DOCK, Math.min(Math.max(MIN_DOCK, viewport - MIN_TERMINAL), width))
}

function loadWidth(): number {
  const v = Number(readText(DOCK_KEY))
  return v >= MIN_DOCK ? v : DEFAULT_DOCK
}

/** New width after a key press on the separator, or null when the key does nothing. */
export function dockWidthForKey(key: string, shift: boolean, width: number, viewport: number): number | null {
  const step = shift ? KEY_STEP_BIG : KEY_STEP
  // The dock sits on the right: moving the separator left makes it wider.
  if (key === 'ArrowLeft') return clampDock(width + step, viewport)
  if (key === 'ArrowRight') return clampDock(width - step, viewport)
  if (key === 'Home') return clampDock(DEFAULT_DOCK, viewport)
  if (key === 'End') return clampDock(Number.MAX_SAFE_INTEGER, viewport)
  return null
}

/** Width of the file dock with a draggable and keyboard-operable separator. */
export function useDockWidth() {
  const width = ref(loadWidth())
  let stopDrag: (() => void) | null = null

  const persist = () => writeText(DOCK_KEY, String(width.value))

  function startResize(e: PointerEvent) {
    stopDrag?.()
    const startX = e.clientX
    const startW = width.value
    const el = e.currentTarget as HTMLElement
    el.setPointerCapture?.(e.pointerId)
    const move = (ev: PointerEvent) => {
      width.value = clampDock(startW + (startX - ev.clientX), window.innerWidth)
    }
    // pointerup, pointercancel (touch, system gesture) and lostpointercapture all end the drag.
    const end = () => {
      el.removeEventListener('pointermove', move)
      el.removeEventListener('pointerup', end)
      el.removeEventListener('pointercancel', end)
      el.removeEventListener('lostpointercapture', end)
      stopDrag = null
      persist()
    }
    el.addEventListener('pointermove', move)
    el.addEventListener('pointerup', end)
    el.addEventListener('pointercancel', end)
    el.addEventListener('lostpointercapture', end)
    stopDrag = end
  }

  function onKeydown(e: KeyboardEvent) {
    const next = dockWidthForKey(e.key, e.shiftKey, width.value, window.innerWidth)
    if (next === null) return
    e.preventDefault()
    width.value = next
    persist()
  }

  onBeforeUnmount(() => stopDrag?.())

  return { width, startResize, onKeydown }
}
