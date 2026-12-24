import { ref } from 'vue'
import type { ServerView } from '../types'
import { useDragGesture } from './useDragGesture'
import { usePaneDrop, type Aim } from './usePaneDrop'
import { useSessions } from './useSessions'

/** A server on its way from the sidebar to a pane. */
export interface ServerDrag extends Aim {
  server: ServerView
  x: number
  y: number
}

const drag = ref<ServerDrag | null>(null)

/** Dragging a server from the sidebar onto a side of a pane opens it there. */
export function useServerDrag() {
  const sessions = useSessions()
  const panes = usePaneDrop()

  const gesture = useDragGesture<ServerView>({
    move(server, e) {
      drag.value = { server, x: e.clientX, y: e.clientY, ...panes.aim(e.clientX, e.clientY, { name: server.name, panes: 1, moves: false }) }
    },
    drop(server) {
      const target = drag.value?.target
      const tab = sessions.active.value
      drag.value = null
      panes.settle(!!tab && !!target && sessions.insertPane(tab, target.paneKey, target.edge, server))
    },
    cancel() {
      drag.value = null
      panes.settle(false)
    },
  })

  function down(e: PointerEvent, server: ServerView) {
    if (!(e.target as HTMLElement).closest('button')) gesture.down(e, server)
  }

  return { drag, down, swallowClick: gesture.swallowClick }
}
