let searchEl: HTMLInputElement | null = null

/** The sidebar search box registers itself here so a global shortcut can focus it. */
export function registerSearch(el: HTMLInputElement | null) {
  searchEl = el
}

/** Focuses and selects the server search box ("new connection" = type a name and press Enter). */
export function focusSearch(): boolean {
  if (!searchEl) return false
  searchEl.focus()
  searchEl.select()
  return true
}
