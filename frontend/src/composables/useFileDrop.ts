import { onBeforeUnmount, onMounted, ref, type Ref } from 'vue'
import { onFileDrop } from '../api'

const HOVER_TIMEOUT_MS = 800

function hasFiles(e: DragEvent): boolean {
  return !!e.dataTransfer && Array.from(e.dataTransfer.types).includes('Files')
}

/**
 * Files dropped from the file manager onto an element. The framework delivers the dropped paths
 * (onFileDrop) only for elements with the attribute `data-file-drop-target` and sends no hover events, so
 * the DOM drag events are used just to draw the highlight (`dragging`).
 *
 * `accept` says whether the element takes drops right now; a hidden element never does, so a
 * panel in a background tab does not steal the drop meant for the visible one.
 */
export function useFileDrop(root: Ref<HTMLElement | undefined>, accept: () => boolean, onDrop: (paths: string[]) => void) {
  const dragging = ref(false)
  let depth = 0
  let timer: ReturnType<typeof setTimeout> | undefined
  let off: () => void = () => {}

  function stop() {
    depth = 0
    dragging.value = false
    clearTimeout(timer)
  }

  /** dragover repeats while the cursor stays on the element; when it stops, the drag has left. */
  function watchdog() {
    clearTimeout(timer)
    timer = setTimeout(stop, HOVER_TIMEOUT_MS)
  }

  function onDragEnter(e: DragEvent) {
    if (!hasFiles(e) || !accept()) return
    depth++
    dragging.value = true
    watchdog()
  }

  function onDragLeave(e: DragEvent) {
    if (!hasFiles(e)) return
    depth = Math.max(0, depth - 1)
    if (depth === 0) stop()
  }

  function onDragOver(e: DragEvent) {
    if (!hasFiles(e)) return
    e.preventDefault()
    if (e.dataTransfer) e.dataTransfer.dropEffect = 'copy'
    if (dragging.value) watchdog()
  }

  function onDomDrop(e: DragEvent) {
    if (hasFiles(e)) e.preventDefault() // never let the webview navigate to the dropped file
    stop()
  }

  onMounted(() => {
    off = onFileDrop((paths) => {
      stop()
      if (!(root.value?.checkVisibility?.() ?? true)) return false // not mine: let an older panel take it
      onDrop(paths)
    })
    window.addEventListener('drop', onDomDrop)
    window.addEventListener('dragend', stop)
  })

  onBeforeUnmount(() => {
    off()
    stop()
    window.removeEventListener('drop', onDomDrop)
    window.removeEventListener('dragend', stop)
  })

  return { dragging, handlers: { onDragenter: onDragEnter, onDragleave: onDragLeave, onDragover: onDragOver, onDrop: onDomDrop } }
}
