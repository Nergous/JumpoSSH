import { markRaw, reactive, watch } from 'vue'
import { api, onEvent } from '../api'
import type { Arrow } from '../models/hotkeys'
import { arrange, insertAt, neighborOf, outerDirection, removePane, renamePanes, type Edge, type LayoutNode } from '../models/paneLayout'
import type { SavedLayout } from '../models/sessionLayout'
import type { ServerView } from '../types'
import { base64ToBytes, newSessionId } from '../lib/utils'
import { applyState, connect, disposePane, makePane, paneTaps, reconnect, stopRetry } from './sessions/connection'
import { active, activeKey, activePane, bySid, connectedCount, dropTab, findSession, MAX_PANES, setLayout, tabs, type Pane, type Tab } from './sessions/state'
import { exportTab, forgetTab, importTab } from './sessions/windowMove'
import { applyTheme } from '../terminal/terminal'
import { safe } from './useToasts'
import { setSessionResolver } from './useTransfers'
import { useServers } from './useServers'
import { useAppearance } from './useAppearance'

// The tabs of this window and what the user does with them. The parts live in composables/sessions/:
// state.ts (the tabs and panes), connection.ts (connecting and retrying) and windowMove.ts (moving a tab
// to another window). A new feature of the terminal area gets a composable of its own and uses these
// instead of growing this file.
export { MAX_RETRIES, retryDelay, secondsUntil } from './sessions/connection'
export { connectedSid, MAX_PANES, movable, ownsSession, safeFit, type Pane, type Tab } from './sessions/state'

const { termTheme } = useAppearance()
watch(termTheme, (theme) => {
  for (const tab of tabs.value) for (const p of tab.panes) applyTheme(p.term, theme)
})

const { servers } = useServers()

// A saved server may be renamed or deleted in the editor: panes follow the reloaded list. Quick
// servers (id "quick:...") are not in the list at all: a pane keeps its own copy.
watch(servers, (list) => {
  const byId = new Map(list.map((s) => [s.id, s]))
  for (const tab of tabs.value) {
    for (const pane of tab.panes) {
      const fresh = byId.get(pane.server.id)
      if (fresh) pane.server = fresh
    }
  }
})

/** A new tab with these panes, behind the tab `after` or at the end; it is shown at once. */
function addTab(panes: Pane[], layout: LayoutNode, after?: Tab): Tab {
  const tab = reactive({ key: newSessionId(), panes, layout: markRaw(layout), activePane: panes[0]!.key, files: false }) as Tab
  const i = after ? tabs.value.findIndex((x) => x.key === after.key) : -1
  tabs.value.splice(i < 0 ? tabs.value.length : i + 1, 0, tab)
  activeKey.value = tab.key
  return tab
}

function openTab(server: ServerView) {
  const pane = makePane(server)
  addTab([pane], { pane: pane.key })
  connect(pane)
}

/** Splits the focused pane of the visible tab (same server unless another one is given). Returns false when full or no tab. */
function split(edge: Edge, server?: ServerView): boolean {
  const base = activePane.value
  return !!active.value && !!base && insertPane(active.value, base.key, edge, server ?? base.server)
}

/** Room for `n` more panes, and the pane they are to be put next to is there. */
const fits = (tab: Tab, n: number, target: string) => tab.panes.length + n <= MAX_PANES && tab.panes.some((p) => p.key === target)

/** Opens a server on one side of the pane `target` and connects it. Returns false when the tab is full. */
function insertPane(tab: Tab, target: string, edge: Edge, server: ServerView): boolean {
  if (!fits(tab, 1, target)) return false
  const pane = makePane(server)
  tab.panes.push(pane)
  setLayout(tab, insertAt(tab.layout, target, edge, { pane: pane.key }))
  tab.activePane = pane.key
  connect(pane)
  return true
}

/** Takes a pane out of its tab without closing it; an empty tab goes away. */
function takePane(tab: Tab, pane: Pane) {
  const rest = removePane(tab.layout, pane.key)
  const i = tab.panes.findIndex((p) => p.key === pane.key)
  if (i >= 0) tab.panes.splice(i, 1)
  if (!rest) return dropTab(tab)
  setLayout(tab, rest)
  if (tab.activePane === pane.key) tab.activePane = tab.panes[Math.min(i, tab.panes.length - 1)]!.key
}

/** Moves a pane to one side of another pane, of its own tab or of tab `to`. Its connection goes on. */
function movePane(tab: Tab, pane: Pane, to: Tab, target: string, edge: Edge): boolean {
  if (pane.key === target || !fits(to, tab.key === to.key ? 0 : 1, target)) return false
  if (tab.key === to.key) {
    setLayout(tab, insertAt(removePane(tab.layout, pane.key)!, target, edge, { pane: pane.key }))
  } else {
    takePane(tab, pane)
    to.panes.push(pane)
    setLayout(to, insertAt(to.layout, target, edge, { pane: pane.key }))
  }
  to.activePane = pane.key
  activate(to)
  return true
}

/** Puts all panes of a tab on one side of a pane of tab `to`. The connections go on. */
function mergeTab(tab: Tab, to: Tab, target: string, edge: Edge): boolean {
  if (tab.key === to.key || !fits(to, tab.panes.length, target)) return false
  dropTab(tab)
  to.panes.push(...tab.panes)
  setLayout(to, insertAt(to.layout, target, edge, tab.layout))
  to.activePane = tab.activePane
  activate(to)
  return true
}

/** Gives a pane a tab of its own, next to the one it was in. Returns the tab the pane is in now. */
function detachPane(tab: Tab, pane: Pane): Tab {
  if (tab.panes.length <= 1) return tab
  takePane(tab, pane)
  return addTab([pane], { pane: pane.key }, tab)
}

/** Opens a server in the visible tab as a new pane, or in a new tab when there is none (or it is full). */
function openInSplit(server: ServerView) {
  const along = active.value && outerDirection(active.value.layout) === 'column' ? 'bottom' : 'right'
  if (!split(along, server)) openTab(server)
}

function activate(tab: Tab) {
  activeKey.value = tab.key
}

/** Shows tab number `n` (1-based); 9 or more means the last one, like in browsers. */
function activateNumber(n: number) {
  const list = tabs.value
  const tab = n >= 9 ? list[list.length - 1] : list[n - 1]
  if (tab) activate(tab)
}

/** Next (+1) or previous (-1) tab, wrapping around. */
function cycleTab(delta: 1 | -1) {
  const list = tabs.value
  if (list.length < 2) return
  const i = Math.max(0, list.findIndex((x) => x.key === activeKey.value))
  activate(list[(i + delta + list.length) % list.length]!)
}

function focusPane(tab: Tab, pane: Pane) {
  tab.activePane = pane.key
}

/** Alt+arrow: moves the focus to the neighbouring pane of the visible tab; false when there is none that way. */
function focusNeighbor(arrow: Arrow): boolean {
  const tab = active.value
  if (!tab) return false
  const to = neighborOf(tab.layout, tab.activePane, arrow)
  if (to === null) return false
  tab.activePane = to
  return true
}

function closeTab(tab: Tab) {
  if (!tabs.value.some((x) => x.key === tab.key)) return // already closed
  for (const p of tab.panes) disposePane(p)
  dropTab(tab)
}

function closePane(tab: Tab, pane: Pane) {
  if (tab.panes.length <= 1) return closeTab(tab)
  if (!tab.panes.some((p) => p.key === pane.key)) return // already closed
  disposePane(pane)
  takePane(tab, pane)
}

function toggleFiles(tab: Tab) {
  tab.files = !tab.files
}

/** Opens the tabs of a saved layout (its servers must exist: see resolveLayout) and connects every pane. */
function restoreLayout(layout: SavedLayout, list: readonly ServerView[]) {
  const byId = new Map(list.map((s) => [s.id, s]))
  const created: Tab[] = []
  for (const saved of layout.tabs) {
    const panes = saved.panes.map((id) => byId.get(id)).filter((s): s is ServerView => !!s).map(makePane)
    if (panes.length === 0) continue
    const keys = panes.map((p) => p.key)
    const whole = saved.layout && panes.length === saved.panes.length
    const tab = addTab(panes, whole ? renamePanes(saved.layout!, (i) => keys[Number(i)]!) : arrange(keys, saved.direction === 'column' ? 'rows' : 'columns'))
    tab.files = saved.files
    tab.activePane = panes[Math.min(saved.activePane, panes.length - 1)]!.key
    panes.forEach((p) => connect(p))
    created.push(tab)
  }
  const target = created[layout.activeTab] ?? created[0]
  if (target) activate(target)
}

setSessionResolver((sid) => {
  const found = findSession(sid)
  return found ? { tabKey: found.tab.key, title: found.pane.server.name, alive: found.pane.status === 'connected' } : null
})

/** Subscribes to terminal output and state events from Go; returns the function that unsubscribes. */
function listen(): () => void {
  const offs = [
    onEvent('term:data', (m) => {
      const pane = bySid.get(m.id)
      if (!pane) return
      const bytes = base64ToBytes(m.data)
      const sid = m.id
      for (const tap of [...paneTaps.output]) tap(pane, bytes)
      // Acknowledge once xterm has drawn the bytes: Go pauses reading when the page falls behind.
      pane.term.write(bytes, () => {
        void safe(() => api.ack(sid, m.size ?? bytes.length), '', { quiet: true })
      })
    }),
    onEvent('term:state', (m) => {
      const pane = bySid.get(m.id)
      if (pane) applyState(pane, m.id, m.state, m.message, m)
    }),
  ]
  return () => offs.forEach((off) => off())
}

/** Open SSH tabs and their terminals. Shared state: every component sees the same tabs. */
export function useSessions() {
  return {
    tabs, active, activeKey, activePane, connectedCount,
    openTab, openInSplit, split, insertPane, movePane, mergeTab, detachPane, setLayout, activate, activateNumber, cycleTab, focusPane, focusNeighbor,
    closeTab, closePane, toggleFiles, reconnect, stopRetry, restoreLayout, findSession, listen,
    exportTab, importTab, forgetTab,
  }
}
