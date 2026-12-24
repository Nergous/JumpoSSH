import { dragStarted } from '../models/tabDragModel'

/** What a drag does; `item` is what is being dragged. */
export interface DragActions<T> {
  /** The pointer moved, once the press has become a drag. */
  move(item: T, e: PointerEvent): void
  drop(item: T, e: PointerEvent): void
  /** The drag was given up: Escape, or the system took the pointer away. */
  cancel(item: T): void
}

/**
 * Dragging with pointer events, not HTML drag and drop: the window uses native file drops. The moves are
 * followed on the window, so a quick flick that leaves the element at once still counts. The element captures
 * the pointer when the drag starts: it goes on outside the window, and a plain click is left alone.
 */
export function useDragGesture<T>(on: DragActions<T>) {
  let press: { item: T; id: number; x: number; y: number; el: HTMLElement } | null = null
  let dragging = false
  let suppressClick = false

  function down(e: PointerEvent, item: T) {
    if (e.button !== 0 || !e.isPrimary) return
    abort()
    press = { item, id: e.pointerId, x: e.clientX, y: e.clientY, el: e.currentTarget as HTMLElement }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', up)
    window.addEventListener('pointercancel', cancelled)
  }

  function move(e: PointerEvent) {
    if (!press || e.pointerId !== press.id) return
    if (!dragging) {
      if (!dragStarted(press.x, press.y, e.clientX, e.clientY)) return
      dragging = true
      try {
        press.el.setPointerCapture(e.pointerId)
      } catch {
        /* the pointer is already gone */
      }
      window.addEventListener('keydown', onKey, true)
    }
    on.move(press.item, e)
  }

  /** Forgets the press. Returns what was being dragged, or null when it was only a press. */
  function release(): { item: T } | null {
    const dragged = dragging && press ? { item: press.item } : null
    press = null
    dragging = false
    window.removeEventListener('pointermove', move)
    window.removeEventListener('pointerup', up)
    window.removeEventListener('pointercancel', cancelled)
    window.removeEventListener('keydown', onKey, true)
    if (dragged) {
      // The click that may follow the release is part of the drag.
      suppressClick = true
      setTimeout(() => (suppressClick = false), 0)
    }
    return dragged
  }

  function up(e: PointerEvent) {
    if (e.pointerId !== press?.id) return
    const dragged = release()
    if (dragged) on.drop(dragged.item, e)
  }

  function cancelled(e: PointerEvent) {
    if (e.pointerId === press?.id) abort()
  }

  function abort() {
    const dragged = release()
    if (dragged) on.cancel(dragged.item)
  }

  function onKey(e: KeyboardEvent) {
    if (e.key !== 'Escape') return
    e.preventDefault()
    e.stopPropagation()
    abort()
  }

  /** True once for the click that ends a drag. */
  function swallowClick(): boolean {
    const was = suppressClick
    suppressClick = false
    return was
  }

  return { down, abort, swallowClick }
}
