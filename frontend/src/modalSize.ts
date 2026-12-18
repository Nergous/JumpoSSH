/** Free space (px) kept between a dialog and the edge of the window, on every side. Mirrored in ModalPanel's CSS. */
export const MODAL_MARGIN = 16
export const MIN_WIDTH = 320
export const MIN_HEIGHT = 200

export interface ModalSize {
  w: number
  h: number
}

export type Edge = 'n' | 's' | 'e' | 'w' | 'ne' | 'nw' | 'se' | 'sw'

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v))

/**
 * The size after an edge or corner was dragged by (dx, dy) from `start`. A dialog is centred, so it grows on both sides
 * at once: the edge follows the pointer only if the size changes by twice the distance. `max` is the room there is.
 */
export function resizeBy(start: ModalSize, edge: Edge, dx: number, dy: number, max: ModalSize): ModalSize {
  let w = start.w
  let h = start.h
  if (edge.includes('e')) w += 2 * dx
  if (edge.includes('w')) w -= 2 * dx
  if (edge.includes('s')) h += 2 * dy
  if (edge.includes('n')) h -= 2 * dy
  return {
    w: Math.round(clamp(w, Math.min(MIN_WIDTH, max.w), max.w)),
    h: Math.round(clamp(h, Math.min(MIN_HEIGHT, max.h), max.h)),
  }
}

/** A remembered size read back from storage; null when it is not a plausible size. */
export function sanitizeSize(raw: unknown): ModalSize | null {
  if (typeof raw !== 'object' || raw === null) return null
  const { w, h } = raw as Record<string, unknown>
  if (typeof w !== 'number' || typeof h !== 'number' || !Number.isFinite(w) || !Number.isFinite(h)) return null
  if (w < MIN_WIDTH || h < MIN_HEIGHT || w > 8000 || h > 8000) return null
  return { w: Math.round(w), h: Math.round(h) }
}
