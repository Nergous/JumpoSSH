import { ref } from 'vue'
import { edgeAt } from '../models/paneDrop'
import type { Edge } from '../models/paneLayout'
import { activeKey, previousKey } from './sessions/state'
import { MAX_PANES, useSessions, type Tab } from './useSessions'

/** What is being dragged over the panes. */
export interface Dragged {
  /** Its name, for the highlighted place. */
  name: string
  /** How many panes it brings. */
  panes: number
  /** An open pane or tab that moves, with its connection; otherwise a server that will be opened. */
  moves: boolean
  /** The pane itself, when a pane is dragged. */
  pane?: string
  /** The tab it comes from, when a pane or a whole tab is dragged. */
  from?: Tab
}

export interface DropTarget {
  paneKey: string
  edge: Edge
}

export interface Aim {
  /** The pane under the pointer and the side a drop would open on; null when a drop does nothing. */
  target: DropTarget | null
  /** The pointer is over a pane of a tab that has no room. */
  full: boolean
}

/** How long (ms) something is held over a tab before that tab is shown. */
export const TAB_HOVER_MS = 450

/** The place that is highlighted now (TabView.vue draws it). */
const hover = ref<(DropTarget & { name: string; moves: boolean }) | null>(null)
/** The tab that was shown when the drag began: it comes back when nothing is dropped. */
let origin: string | null = null
let tabTimer: { key: string; id: ReturnType<typeof setTimeout> } | null = null

/**
 * The panes as a place to drop something: a server from the sidebar, a tab or another pane. They are found by
 * their `data-pane-key` attribute, the tabs by `data-tab-key`.
 */
export function usePaneDrop() {
  const sessions = useSessions()

  /** A pane that only changes its place in its tab needs no room. */
  const hasRoom = (what: Dragged, tab: Tab) => tab.panes.length + (what.pane && what.from?.key === tab.key ? 0 : what.panes) <= MAX_PANES

  function overTab(key: string | undefined) {
    if (key === tabTimer?.key) return
    if (tabTimer) clearTimeout(tabTimer.id)
    tabTimer = key && key !== activeKey.value ? { key, id: setTimeout(() => (activeKey.value = key), TAB_HOVER_MS) } : null
  }

  /** The pointer moved: finds and highlights the place under it. */
  function aim(x: number, y: number, what: Dragged): Aim {
    origin ??= activeKey.value
    hover.value = null
    const under = document.elementsFromPoint(x, y)
    const find = (attr: string) => under.map((el) => el.closest<HTMLElement>(`[${attr}]`)).find((el) => el) ?? null
    const wholeTab = what.pane ? undefined : what.from?.key
    const tabKey = find('data-tab-key')?.dataset.tabKey
    // A whole tab over itself: showing it would only hide the place it can go to.
    overTab(tabKey === wholeTab ? undefined : tabKey)
    const tab = sessions.active.value
    const el = find('data-pane-key')
    const paneKey = el?.dataset.paneKey
    if (!tab || !el || !paneKey || !tab.panes.some((p) => p.key === paneKey)) return { target: null, full: false }
    if (paneKey === what.pane || tab.key === wholeTab) return { target: null, full: false }
    if (!hasRoom(what, tab)) return { target: null, full: true }
    const edge = edgeAt(el.getBoundingClientRect(), x, y)
    if (!edge) return { target: null, full: false }
    hover.value = { paneKey, edge, name: what.name, moves: what.moves }
    return { target: { paneKey, edge }, full: false }
  }

  /** Shows a tab that the dragged, visible tab can be dropped on: the one shown before, or any with room. */
  function reveal(what: Dragged) {
    if (!what.from || activeKey.value !== what.from.key) return
    const others = sessions.tabs.value.filter((x) => x.key !== what.from!.key && hasRoom(what, x))
    const next = others.find((x) => x.key === previousKey.value) ?? others[0]
    origin ??= activeKey.value
    if (next) activeKey.value = next.key
  }

  /** The drag is over. Unless something was dropped on a pane, the tab from before is shown again. */
  function settle(dropped: boolean) {
    overTab(undefined)
    hover.value = null
    if (!dropped && origin && sessions.tabs.value.some((x) => x.key === origin)) activeKey.value = origin
    origin = null
  }

  return { hover, aim, reveal, settle }
}
