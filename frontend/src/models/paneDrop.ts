// Which side of a pane something dragged over it would open on. Pure geometry, free of the DOM.
import type { Edge } from './paneLayout'
import type { Box } from './tabDragModel'

/**
 * The edge nearest to the pointer, measured in parts of the pane's size so that a wide pane does not favour
 * its top and bottom. The whole pane is a target: null only outside it.
 */
export function edgeAt(box: Box, x: number, y: number): Edge | null {
  const w = box.right - box.left
  const h = box.bottom - box.top
  if (w <= 0 || h <= 0 || x < box.left || x > box.right || y < box.top || y > box.bottom) return null
  const distance: [Edge, number][] = [
    ['left', (x - box.left) / w],
    ['right', (box.right - x) / w],
    ['top', (y - box.top) / h],
    ['bottom', (box.bottom - y) / h],
  ]
  return distance.reduce((best, d) => (d[1] < best[1] ? d : best))[0]
}