// Where a server dragged from the sidebar lands in a tab. A tab is one row or one column of panes (no
// nesting), so with two or more panes only the edges along that direction can take a new pane; a single
// pane can be split on any side. Pure geometry, free of the DOM.

import type { Box } from './tabDragModel'

export type Edge = 'left' | 'right' | 'top' | 'bottom'
export type Direction = 'row' | 'column'

/** The edges of a pane a server can be dropped on; none when the tab is full. */
export function allowedEdges(direction: Direction, panes: number, maxPanes: number): Edge[] {
  if (panes >= maxPanes) return []
  if (panes <= 1) return ['left', 'right', 'top', 'bottom']
  return direction === 'row' ? ['left', 'right'] : ['top', 'bottom']
}

/**
 * The allowed edge nearest to the pointer, measured in parts of the pane's size so that a wide pane does
 * not favour its top and bottom. The whole pane is a target: null only outside it or when nothing is allowed.
 */
export function edgeAt(box: Box, x: number, y: number, allowed: readonly Edge[]): Edge | null {
  const w = box.right - box.left
  const h = box.bottom - box.top
  if (w <= 0 || h <= 0 || x < box.left || x > box.right || y < box.top || y > box.bottom) return null
  const distance: Record<Edge, number> = {
    left: (x - box.left) / w,
    right: (box.right - x) / w,
    top: (y - box.top) / h,
    bottom: (box.bottom - y) / h,
  }
  let best: Edge | null = null
  for (const edge of allowed) if (best === null || distance[edge] < distance[best]) best = edge
  return best
}

/** What a drop on an edge of pane number `index` does: the direction of the tab and where the new pane goes. */
export function dropPlan(edge: Edge, index: number): { direction: Direction; index: number } {
  return {
    direction: edge === 'left' || edge === 'right' ? 'row' : 'column',
    index: edge === 'left' || edge === 'top' ? index : index + 1,
  }
}