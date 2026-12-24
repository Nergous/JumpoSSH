// Pure helpers of the custom select (components/ui/SelectBox.vue): keyboard moves, type-ahead and where
// the popup opens. Kept free of the DOM so that they can be unit-tested.

export interface SelectOption {
  value: string
  label: string
}

/** The option after moving `delta` steps from `current`, kept inside the list (no wrap-around); -1 for an empty list. */
export function moveIndex(current: number, delta: number, length: number): number {
  if (length <= 0) return -1
  const from = current < 0 ? (delta > 0 ? -1 : length) : current
  return Math.min(length - 1, Math.max(0, from + delta))
}

/**
 * Type-ahead: the index of the first option whose label starts with `typed` (case-insensitive).
 * The search starts after `from`, so repeating one letter walks through the options with that letter;
 * a longer string keeps the current option when it still matches.
 */
export function typeaheadIndex(options: readonly SelectOption[], typed: string, from: number): number {
  const needle = typed.toLowerCase()
  if (!needle || options.length === 0) return -1
  const n = options.length
  const same = needle.length > 1 && [...needle].every((c) => c === needle[0])
  const key = same ? needle[0]! : needle
  // One repeated letter cycles; anything else first tries the current option.
  const start = same || needle.length === 1 ? from + 1 : Math.max(from, 0)
  for (let k = 0; k < n; k++) {
    const i = (((start + k) % n) + n) % n
    if (options[i]!.label.toLowerCase().startsWith(key)) return i
  }
  return -1
}

export interface Placement {
  above: boolean
  /** Height available for the list on the chosen side. */
  maxHeight: number
}

/**
 * Where the list opens: below the button when it fits (or when there is more room below than above),
 * otherwise above. `wanted` is the height the whole list would like to have.
 */
export function placePopup(rect: { top: number; bottom: number }, viewportHeight: number, wanted: number, margin = 8, gap = 4): Placement {
  const below = viewportHeight - rect.bottom - margin - gap
  const above = rect.top - margin - gap
  const useAbove = below < wanted && above > below
  const room = useAbove ? above : below
  return { above: useAbove, maxHeight: Math.max(80, Math.min(wanted, room)) }
}
