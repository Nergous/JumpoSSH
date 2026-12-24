import { ref } from 'vue'
import { allowedEdges, dropPlan, edgeAt, type Edge } from '../models/paneDrop'
import { dragStarted } from '../models/tabDragModel'
import type { ServerView } from '../types'
import { MAX_PANES, useSessions } from './useSessions'

/** A server on its way from the sidebar to a pane. */
export interface ServerDrag {
  server: ServerView
  x: number
  y: number
  /** The pane under the pointer and the edge a drop would split it on; null when a drop does nothing. */
  target: { paneKey: string; edge: Edge } | null
  /** The pointer is over a pane of a tab that has no room for another one. */
  full: boolean
}

const drag = ref<ServerDrag | null>(null)
let press: { server: ServerView; id: number; x: number; y: number; el: HTMLElement } | null = null
let suppressClick = false

/**
 * Dragging a server from the sidebar onto an edge of a pane splits the tab there. Pointer events, not
 * HTML drag and drop: the window uses native file drops, and the tabs are dragged the same way. The row
 * captures the pointer only once the drag has started, so a plain click still reaches the row.
 *
 * The panes are found by their `data-pane-key` attribute (TabView.vue), which also draws the target.
 */
export function useServerDrag() {
  const sessions = useSessions()

  function down(e: PointerEvent, server: ServerView) {
    if (e.button !== 0 || !e.isPrimary || (e.target as HTMLElement).closest('button')) return
    press = { server, id: e.pointerId, x: e.clientX, y: e.clientY, el: e.currentTarget as HTMLElement }
  }

  function targetAt(x: number, y: number): Pick<ServerDrag, 'target' | 'full'> {
    const tab = sessions.active.value
    const el = document.elementFromPoint(x, y)?.closest<HTMLElement>('[data-pane-key]')
    const paneKey = el?.dataset.paneKey
    if (!tab || !el || !paneKey || !tab.panes.some((p) => p.key === paneKey)) return { target: null, full: false }
    const allowed = allowedEdges(tab.direction, tab.panes.length, MAX_PANES)
    const edge = edgeAt(el.getBoundingClientRect(), x, y, allowed)
    return { target: edge ? { paneKey, edge } : null, full: allowed.length === 0 }
  }

  function move(e: PointerEvent) {
    if (!press || e.pointerId !== press.id) return
    if (!drag.value) {
      if (!dragStarted(press.x, press.y, e.clientX, e.clientY)) return
      try {
        press.el.setPointerCapture(e.pointerId)
      } catch {
        /* the pointer is already gone */
      }
      window.addEventListener('keydown', onKey, true)
    }
    drag.value = { server: press.server, x: e.clientX, y: e.clientY, ...targetAt(e.clientX, e.clientY) }
  }

  function onKey(e: KeyboardEvent) {
    if (e.key !== 'Escape') return
    e.preventDefault()
    e.stopPropagation()
    abort()
  }

  function finish(e: PointerEvent, cancelled: boolean) {
    if (!press || e.pointerId !== press.id) return
    const current = drag.value
    press = null
    drag.value = null
    window.removeEventListener('keydown', onKey, true)
    if (!current) return
    // The click that may follow the release must not also open the server in a tab.
    suppressClick = true
    setTimeout(() => (suppressClick = false), 0)
    if (cancelled || !current.target) return
    const tab = sessions.active.value
    const index = tab?.panes.findIndex((p) => p.key === current.target!.paneKey) ?? -1
    if (!tab || index < 0) return
    const plan = dropPlan(current.target.edge, index)
    sessions.insertPane(tab, plan.index, plan.direction, current.server)
  }

  /** Escape while dragging gives the drag up: the release that follows does nothing. */
  function abort() {
    if (!drag.value) return
    press = null
    drag.value = null
    window.removeEventListener('keydown', onKey, true)
    suppressClick = true
    setTimeout(() => (suppressClick = false), 0)
  }

  /** True once for the click that ends a drag. */
  function swallowClick(): boolean {
    const was = suppressClick
    suppressClick = false
    return was
  }

  return { drag, down, move, up: (e: PointerEvent) => finish(e, false), cancel: (e: PointerEvent) => finish(e, true), abort, swallowClick }
}