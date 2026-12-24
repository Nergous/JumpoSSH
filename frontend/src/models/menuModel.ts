// Pure helpers of the context menu (components/ui/ContextMenu.vue): which entry a key moves to and where
// the menu opens. Free of the DOM so that they can be unit-tested.

export interface MenuEntry {
  /** Stable name, also used by tests. */
  id: string
  label: string
  /** Small grey text at the right (a key or a click hint). */
  hint?: string
  danger?: boolean
  disabled?: boolean
  /** A toggle that is on (shown with a check mark). */
  checked?: boolean
  /** A colour of models/hostColors.ts drawn as a dot before the label ('' draws an empty one). */
  swatch?: string
  /** The entry does not close the menu (it opens a sub-list through useContextMenu().replace). */
  keepOpen?: boolean
  /** A thin line instead of an entry (label is ignored). */
  separator?: boolean
  run?: () => void
}

const selectable = (e: MenuEntry | undefined): boolean => !!e && !e.separator && !e.disabled

/**
 * The next entry in the direction of `delta` (1 or -1), skipping separators and disabled entries and wrapping
 * around at the ends. `from` is the current index (-1: none yet). Returns -1 when nothing can be chosen.
 */
export function nextSelectable(entries: readonly MenuEntry[], from: number, delta: 1 | -1): number {
  const n = entries.length
  if (n === 0) return -1
  let i = from < 0 ? (delta > 0 ? -1 : n) : from
  for (let step = 0; step < n; step++) {
    i = (((i + delta) % n) + n) % n
    if (selectable(entries[i])) return i
  }
  return -1
}

export function firstSelectable(entries: readonly MenuEntry[]): number {
  return nextSelectable(entries, -1, 1)
}

export function lastSelectable(entries: readonly MenuEntry[]): number {
  return nextSelectable(entries, -1, -1)
}

/**
 * Top-left corner for a menu of `width` x `height` that wants to open at (x, y): it stays fully inside the
 * window; near the right or bottom edge it opens towards the left or upwards, like a native menu.
 */
export function placeMenu(x: number, y: number, width: number, height: number, viewW: number, viewH: number, margin = 6): { left: number; top: number } {
  const left = x + width + margin > viewW ? x - width : x
  const top = y + height + margin > viewH ? y - height : y
  return {
    left: Math.max(margin, Math.min(left, viewW - width - margin)),
    top: Math.max(margin, Math.min(top, viewH - height - margin)),
  }
}
