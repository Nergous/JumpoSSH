import { ref } from 'vue'
import type { SplitDirection } from './useSessions'

/** The direction the "split with another server" picker is open for; null while it is closed. */
const open = ref<SplitDirection | null>(null)

/** The picker of the tab bar (components/tabs/SplitPicker.vue): opened by its button, a split button's menu or a hotkey. */
export function useSplitPicker() {
  return {
    open,
    show: (direction: SplitDirection = 'row') => (open.value = direction),
    close: () => (open.value = null),
  }
}