import { nextTick, ref, type Ref } from 'vue'
import { isTornOff } from '../models/tabDragModel'
import { useDragGesture } from './useDragGesture'
import { usePaneDrop, type Aim } from './usePaneDrop'
import { useSessions, type Tab } from './useSessions'

/** A tab being dragged: where the pointer is, and whether letting go would open a window. */
export interface TabDrag extends Aim {
  tab: Tab
  x: number
  y: number
  torn: boolean
}

/**
 * Dragging a tab out of the tab bar. Onto a side of a pane of another tab its panes join that tab; the visible
 * tab makes room for the one shown before it, so it can be dropped there too. Anywhere else away from the bar
 * `drop` is called with the pointer relative to the corner of this window (it may be beyond the window).
 */
export function useTabDrag(bar: Ref<HTMLElement | undefined>, drop: (tab: Tab, dx: number, dy: number) => void) {
  const drag = ref<TabDrag | null>(null)
  const sessions = useSessions()
  const panes = usePaneDrop()

  const gesture = useDragGesture<Tab>({
    move(tab, e) {
      const { clientX: x, clientY: y } = e
      const rect = bar.value?.getBoundingClientRect()
      const away = rect ? isTornOff(rect, x, y, window.innerWidth, window.innerHeight) : false
      const what = { name: tab.panes[0]?.server.name ?? '', panes: tab.panes.length, moves: true, from: tab }
      const inside = x >= 0 && x <= window.innerWidth && y <= window.innerHeight
      if (away && inside && rect && y > rect.bottom) panes.reveal(what)
      const aim = panes.aim(x, y, what)
      drag.value = { tab, x, y, torn: away && !aim.target && !aim.full, ...aim }
    },
    drop(tab, e) {
      const now = drag.value
      const to = sessions.active.value
      drag.value = null
      if (now?.target && to) {
        const done = sessions.mergeTab(tab, to, now.target.paneKey, now.target.edge)
        panes.settle(done)
        if (done) void nextTick(() => sessions.activePane.value?.term.focus())
        return
      }
      panes.settle(false)
      if (now?.torn) drop(tab, e.screenX - window.screenX, e.screenY - window.screenY)
    },
    cancel() {
      drag.value = null
      panes.settle(false)
    },
  })

  return { drag, down: gesture.down, swallowClick: gesture.swallowClick }
}
