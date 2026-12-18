// The framework shows the resize cursor of a frameless window by setting body.style.cursor, but every
// element with its own `cursor` (the terminal, buttons, tabs) hides it, so on the right and bottom edges
// there was no resize cursor. This copies the cursor into a variable and lets one rule override the elements.
const RESIZE = /-resize$/

/** Starts watching the body; returns the stop function. */
export function watchEdgeCursor(root: HTMLElement = document.documentElement, body: HTMLElement = document.body): () => void {
  const update = () => {
    const c = body.style.cursor
    if (RESIZE.test(c)) {
      root.style.setProperty('--edge-cursor', c)
      root.dataset.edge = ''
    } else {
      root.style.removeProperty('--edge-cursor')
      delete root.dataset.edge
    }
  }
  const observer = new MutationObserver(update)
  observer.observe(body, { attributes: true, attributeFilter: ['style'] })
  update()
  return () => {
    observer.disconnect()
    root.style.removeProperty('--edge-cursor')
    delete root.dataset.edge
  }
}
