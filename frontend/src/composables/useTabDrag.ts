import { ref, type Ref } from 'vue'
import { dragStarted, isTornOff } from '../models/tabDragModel'
import type { Tab } from './useSessions'

/** A tab being dragged: where the pointer is, and whether it is far enough from the bar to be torn out. */
export interface TabDrag {
  tab: Tab
  x: number
  y: number
  torn: boolean
}

/**
 * Dragging a tab out of the tab bar. While the button is held the tab's button captures the pointer, so the moves and
 * the release arrive even when the pointer is outside the window. Letting go away from the bar calls `drop` with the
 * pointer relative to the corner of this window (it may be negative or beyond the window).
 */
export function useTabDrag(bar: Ref<HTMLElement | undefined>, drop: (tab: Tab, dx: number, dy: number) => void) {
  const drag = ref<TabDrag | null>(null)
  let press: { tab: Tab; id: number; x: number; y: number } | null = null
  let suppressClick = false

  function down(e: PointerEvent, tab: Tab) {
    if (e.button !== 0 || !e.isPrimary) return
    press = { tab, id: e.pointerId, x: e.clientX, y: e.clientY }
    try {
      ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    } catch {
      /* the pointer is already gone */
    }
  }

  function move(e: PointerEvent) {
    if (!press || e.pointerId !== press.id) return
    if (!drag.value && !dragStarted(press.x, press.y, e.clientX, e.clientY)) return
    const rect = bar.value?.getBoundingClientRect()
    const torn = rect ? isTornOff(rect, e.clientX, e.clientY, window.innerWidth, window.innerHeight) : false
    drag.value = { tab: press.tab, x: e.clientX, y: e.clientY, torn }
  }

  function finish(e: PointerEvent, cancelled: boolean) {
    if (!press || e.pointerId !== press.id) return
    const current = drag.value
    const tab = press.tab
    press = null
    drag.value = null
    if (!current) return
    // The click that follows the release must not also select the tab.
    suppressClick = true
    setTimeout(() => (suppressClick = false), 0)
    if (!cancelled && current.torn) drop(tab, e.screenX - window.screenX, e.screenY - window.screenY)
  }

  /** True once for the click that ends a drag (so the tab is not selected by it). */
  function swallowClick(): boolean {
    const was = suppressClick
    suppressClick = false
    return was
  }

  return { drag, down, move, up: (e: PointerEvent) => finish(e, false), cancel: (e: PointerEvent) => finish(e, true), swallowClick }
}
