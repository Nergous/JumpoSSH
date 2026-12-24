import { nextTick, ref } from 'vue'
import { useDragGesture } from './useDragGesture'
import { usePaneDrop, type Aim } from './usePaneDrop'
import { useSessions, type Pane, type Tab } from './useSessions'
import { useTabWindows } from './useTabWindows'

export interface PaneDrag extends Aim {
  pane: Pane
  x: number
  y: number
  /** Where the pane goes when it is not dropped on another one: a tab or a window of its own. */
  way: 'tab' | 'window' | null
}

const drag = ref<PaneDrag | null>(null)

const outside = (x: number, y: number) => x < 0 || y < 0 || x > window.innerWidth || y > window.innerHeight

/**
 * Dragging a pane by its header: onto a side of another pane it moves there, onto the tab bar it gets a tab
 * of its own, out of the window a window of its own. Its connection goes on.
 */
export function usePaneDrag() {
  const sessions = useSessions()
  const windows = useTabWindows()
  const panes = usePaneDrop()

  const gesture = useDragGesture<{ tab: Tab; pane: Pane }>({
    move({ tab, pane }, e) {
      const { clientX: x, clientY: y } = e
      const aim = panes.aim(x, y, { name: pane.server.name, panes: 1, moves: true, pane: pane.key, from: tab })
      const way = outside(x, y) ? 'window' : document.elementsFromPoint(x, y).some((el) => el.closest('[data-tab-bar]')) ? 'tab' : null
      drag.value = { pane, x, y, way, ...aim }
    },
    drop({ tab, pane }, e) {
      const now = drag.value
      const to = sessions.active.value
      drag.value = null
      // The pane may have been closed or moved meanwhile.
      if (!now || !tab.panes.some((p) => p.key === pane.key)) return panes.settle(false)
      if (now.target) {
        panes.settle(!!to && sessions.movePane(tab, pane, to, now.target.paneKey, now.target.edge))
      } else {
        panes.settle(false)
        if (now.way) {
          const own = sessions.detachPane(tab, pane)
          if (now.way === 'window') void windows.dropTab(own, e.screenX - window.screenX, e.screenY - window.screenY)
        }
      }
      void nextTick(() => {
        if (!pane.disposed) pane.term.focus()
      })
    },
    cancel() {
      drag.value = null
      panes.settle(false)
    },
  })

  function down(e: PointerEvent, tab: Tab, pane: Pane) {
    if (!(e.target as HTMLElement).closest('button')) gesture.down(e, { tab, pane })
  }

  return { drag, down }
}
