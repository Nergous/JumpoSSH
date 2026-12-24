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

/** One context menu at a time, drawn by ContextMenu.vue (mounted once in App.vue). */
export function useContextMenu() {
  function open(x: number, y: number, entries: MenuEntry[], label = '') {
    opener = document.activeElement instanceof HTMLElement ? document.activeElement : null
    state.value = { x, y, label, entries }
  }

  /** Opens the menu below an element (the "+" button), aligned with its left edge. */
  function openBelow(el: HTMLElement, entries: MenuEntry[], label = '') {
    const r = el.getBoundingClientRect()
    open(r.left, r.bottom + 4, entries, label)
  }

  /** Swaps the list of the open menu (a sub-list); the position stays. */
  function replace(entries: MenuEntry[]) {
    if (state.value) state.value = { ...state.value, entries }
  }

  function close(refocus = false) {
    state.value = null
    if (refocus) opener?.focus()
    opener = null
  }

  return { state, open, openBelow, replace, close }
}
