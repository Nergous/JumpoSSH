import { ref } from 'vue'
import type { Edge } from '../models/paneLayout'

/** The side of the focused pane the "split with another server" picker is open for; null while it is closed. */
const open = ref<Edge | null>(null)

/** The picker of the tab bar (components/tabs/SplitPicker.vue): opened by its button, a split button's menu or a hotkey. */
export function useSplitPicker() {
  return {
    open,
    show: (edge: Edge = 'right') => (open.value = edge),
    close: () => (open.value = null),
  }
}