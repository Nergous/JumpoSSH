import { onBeforeUnmount, onMounted } from 'vue'

interface Entry {
  onEscape: () => void
}

const stack: Entry[] = []
let listening = false

function onKeydown(e: KeyboardEvent) {
  if (e.key !== 'Escape' || stack.length === 0) return
  e.preventDefault()
  stack[stack.length - 1]!.onEscape()
}

/** True while any modal dialog is open (global hotkeys stay quiet then). */
export function isModalOpen(): boolean {
  return stack.length > 0
}

/** Escape closes only the topmost open modal; modals are ordered by when they were mounted. */
export function useModalEscape(onEscape: () => void) {
  const entry: Entry = { onEscape }
  onMounted(() => {
    if (!listening) {
      document.addEventListener('keydown', onKeydown)
      listening = true
    }
    stack.push(entry)
  })
  onBeforeUnmount(() => {
    const i = stack.indexOf(entry)
    if (i >= 0) stack.splice(i, 1)
  })
}
