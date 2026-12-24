import { ref } from 'vue'
import type { MenuEntry } from '../models/menuModel'

export interface OpenMenu {
  x: number
  y: number
  label: string
  entries: MenuEntry[]
}

const state = ref<OpenMenu | null>(null)
/** What had the focus when the menu opened: it gets it back when the menu closes by keyboard. */
let opener: HTMLElement | null = null
/** The element the open menu belongs to (openBelow). */
let anchor: HTMLElement | null = null
/** The press that is going on closed the menu of this element: the click it ends with must not open it again. */
let dismissed: HTMLElement | null = null

/** One context menu at a time, drawn by ContextMenu.vue (mounted once in App.vue). */
export function useContextMenu() {
  function open(x: number, y: number, entries: MenuEntry[], label = '') {
    opener = document.activeElement instanceof HTMLElement ? document.activeElement : null
    anchor = null
    state.value = { x, y, label, entries }
  }

  /** Opens the menu below an element (the "+" button), aligned with its left edge; closes it when it is open there. */
  function openBelow(el: HTMLElement, entries: MenuEntry[], label = '') {
    const again = dismissed === el || (state.value !== null && anchor === el)
    dismissed = null
    if (again) return close()
    const r = el.getBoundingClientRect()
    open(r.left, r.bottom + 4, entries, label)
    anchor = el
  }

  /** A press of the mouse outside the menu: closes the menu and remembers whose it was. */
  function pressOutside(target: Node | null) {
    dismissed = state.value && anchor?.contains(target) ? anchor : null
    if (dismissed) window.addEventListener('keydown', () => (dismissed = null), { capture: true, once: true }) // a key is a new request
    close()
  }

  /** Swaps the list of the open menu (a sub-list); the position stays. */
  function replace(entries: MenuEntry[]) {
    if (state.value) state.value = { ...state.value, entries }
  }

  function close(refocus = false) {
    state.value = null
    if (refocus) opener?.focus()
    opener = null
    anchor = null
  }

  return { state, open, openBelow, pressOutside, replace, close }
}
