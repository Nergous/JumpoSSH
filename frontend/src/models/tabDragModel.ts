/** How far (px) the pointer must move before a press on a tab counts as a drag, not a click. */
export const DRAG_START = 6
/** How far (px) the pointer may leave the tab bar, up or down, before the tab is torn out. */
export const TEAR_DISTANCE = 28

export interface Box {
  left: number
  top: number
  right: number
  bottom: number
}

/** The pointer moved far enough from where it was pressed to start a drag. */
export function dragStarted(startX: number, startY: number, x: number, y: number): boolean {
  return Math.hypot(x - startX, y - startY) >= DRAG_START
}

/**
 * The tab is torn out when the pointer is clearly away from the tab bar: above or below it, or outside the window
 * (the pointer stays captured while the button is held, so it can be anywhere on the screen).
 */
export function isTornOff(bar: Box, x: number, y: number, viewWidth: number, viewHeight: number): boolean {
  if (x < 0 || y < 0 || x > viewWidth || y > viewHeight) return true
  return y < bar.top - TEAR_DISTANCE || y > bar.bottom + TEAR_DISTANCE
}
