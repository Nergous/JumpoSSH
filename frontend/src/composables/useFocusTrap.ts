import { onBeforeUnmount, onMounted, type Ref } from 'vue'

const FOCUSABLE = [
  'a[href]',
  'button:not([disabled])',
  'input:not([disabled]):not([type="hidden"])',
  'select:not([disabled])',
  'textarea:not([disabled])',
  '[tabindex]:not([tabindex="-1"])',
].join(',')

/** What Tab reaches inside `root`, in document order (positive tabindex is not used here). A button with tabindex -1, such as a tab that is not selected, is not a stop. */
export function focusableIn(root: HTMLElement): HTMLElement[] {
  return [...root.querySelectorAll<HTMLElement>(FOCUSABLE)].filter((el) => el.tabIndex >= 0 && !el.hidden && el.closest('[inert]') === null)
}

/** Where Tab goes from `current` inside `list`: wraps around at both ends, enters the list when outside. */
export function nextFocusIndex(list: readonly HTMLElement[], current: Element | null, backwards: boolean): number {
  const i = current ? list.indexOf(current as HTMLElement) : -1
  if (i < 0) return backwards ? list.length - 1 : 0
  return (i + (backwards ? -1 : 1) + list.length) % list.length
}

const traps: HTMLElement[] = []
let listening = false

function onKeydown(e: KeyboardEvent) {
  const root = traps[traps.length - 1]
  if (!root || e.key !== 'Tab' || e.ctrlKey || e.altKey || e.metaKey) return
  const list = focusableIn(root)
  if (list.length === 0) {
    e.preventDefault()
    root.focus()
    return
  }
  const active = document.activeElement
  const at = active ? list.indexOf(active as HTMLElement) : -1
  // Only the ends need help: inside the dialog the browser tabs normally.
  const wrap = at < 0 || (e.shiftKey ? at === 0 : at === list.length - 1)
  if (!wrap) return
  e.preventDefault()
  list[nextFocusIndex(list, active, e.shiftKey)]!.focus()
}

function onFocusIn(e: FocusEvent) {
  const root = traps[traps.length - 1]
  if (!root || !(e.target instanceof Node) || root.contains(e.target)) return
  // Focus escaped (a click on the terminal behind the scrim): bring it back.
  const list = focusableIn(root)
  ;(list[0] ?? root).focus()
}

function listen() {
  if (listening) return
  listening = true
  document.addEventListener('keydown', onKeydown, true)
  document.addEventListener('focusin', onFocusIn)
}

function unlisten() {
  if (!listening || traps.length) return
  listening = false
  document.removeEventListener('keydown', onKeydown, true)
  document.removeEventListener('focusin', onFocusIn)
}

/**
 * Keeps keyboard focus inside a modal: Tab and Shift+Tab cycle through it, focus that escapes is
 * pulled back, and on close the previously focused element (usually the terminal) gets the focus
 * again. Call it in setup, before any onMounted that moves the focus itself.
 */
export function useFocusTrap(root: Ref<HTMLElement | undefined | null>) {
  const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null

  onMounted(() => {
    const el = root.value
    if (!el) return
    if (!el.hasAttribute('tabindex')) el.tabIndex = -1
    traps.push(el)
    listen()
    if (!el.contains(document.activeElement)) (focusableIn(el)[0] ?? el).focus()
  })

  onBeforeUnmount(() => {
    const el = root.value
    const i = el ? traps.indexOf(el) : -1
    if (i >= 0) traps.splice(i, 1)
    unlisten()
    // Hand the focus back only when nothing else (a newer dialog) took it meanwhile.
    if (previous?.isConnected && traps.length === 0) previous.focus()
  })
}
