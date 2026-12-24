import { reactive, watch } from 'vue'
import { api, onEvent } from '../api'
import { neighborPane, type Arrow } from '../models/hotkeys'
import type { SavedLayout } from '../models/sessionLayout'
import type { ServerView } from '../types'
import { base64ToBytes, newSessionId } from '../lib/utils'
import { applyState, connect, disposePane, makePane, paneTaps, reconnect, stopRetry } from './sessions/connection'
import { active, activeKey, activePane, bySid, connectedCount, findSession, MAX_PANES, tabs, type Pane, type SplitDirection, type Tab } from './sessions/state'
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
export { connectedSid, MAX_PANES, movable, ownsSession, safeFit, type Pane, type SplitDirection, type Tab } from './sessions/state'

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

function openTab(server: ServerView) {
  const pane = makePane(server)
  const tab = reactive({ key: newSessionId(), panes: [pane], direction: 'row', activePane: pane.key, files: false }) as Tab
  tabs.value.push(tab)
  activeKey.value = tab.key
  connect(pane)
}

/** Adds a pane to the visible tab (same server unless another one is given). Returns false when full or no tab. */
function split(direction: SplitDirection, server?: ServerView): boolean {
  const tab = active.value
  const base = activePane.value
  if (!tab || !base || tab.panes.length >= MAX_PANES) return false
  // A tab that is already split keeps its direction: the new pane joins the row or the column.
  return insertPane(tab, tab.panes.length, tab.panes.length === 1 ? direction : tab.direction, server ?? base.server)
}

/**
 * Puts a new pane with `server` at position `index` of a tab and connects it. A tab is one row or one
 * column: a single pane takes the direction asked for, a split tab only accepts its own. Returns false
 * when the tab is full or the direction does not fit.
 */
function insertPane(tab: Tab, index: number, direction: SplitDirection, server: ServerView): boolean {
  if (tab.panes.length >= MAX_PANES) return false
  if (tab.panes.length > 1 && tab.direction !== direction) return false
  const pane = makePane(server)
  tab.direction = direction
  tab.panes.splice(Math.min(Math.max(index, 0), tab.panes.length), 0, pane)
  tab.activePane = pane.key
  connect(pane)
  return true
}

/** Opens a server in the visible tab as a new pane, or in a new tab when there is none (or it is full). */
function openInSplit(server: ServerView) {
  if (!split(active.value?.direction ?? 'row', server)) openTab(server)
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
  const i = tab.panes.findIndex((p) => p.key === tab.activePane)
  const to = neighborPane(tab.direction, tab.panes.length, Math.max(0, i), arrow)
  if (to === null) return false
  tab.activePane = tab.panes[to]!.key
  return true
}

function closeTab(tab: Tab) {
  const i = tabs.value.findIndex((x) => x.key === tab.key)
  if (i < 0) return // already closed
  for (const p of tab.panes) disposePane(p)
  tabs.value.splice(i, 1)
  if (activeKey.value === tab.key) activeKey.value = tabs.value[Math.min(i, tabs.value.length - 1)]?.key ?? null
}

function closePane(tab: Tab, pane: Pane) {
  if (tab.panes.length <= 1) return closeTab(tab)
  const i = tab.panes.findIndex((p) => p.key === pane.key)
  if (i < 0) return // already closed
  disposePane(pane)
  tab.panes.splice(i, 1)
  if (tab.activePane === pane.key) tab.activePane = tab.panes[Math.min(i, tab.panes.length - 1)]!.key
}

function toggleFiles(tab: Tab) {
  tab.files = !tab.files
}

/** Opens the tabs of a saved layout (its servers must exist: see resolveLayout) and connects every pane. */
function restoreLayout(layout: SavedLayout, list: readonly ServerView[]) {
  const byId = new Map(list.map((s) => [s.id, s]))
  const created: Tab[] = []
  for (const saved of layout.tabs) {
    const first = byId.get(saved.panes[0] ?? '')
    if (!first) continue
    openTab(first)
    const tab = active.value!
    for (const id of saved.panes.slice(1)) {
      const server = byId.get(id)
      if (server) split(saved.direction, server)
    }
    tab.direction = saved.direction
    tab.files = saved.files
    tab.activePane = tab.panes[Math.min(saved.activePane, tab.panes.length - 1)]!.key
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
    openTab, openInSplit, split, insertPane, activate, activateNumber, cycleTab, focusPane, focusNeighbor,
    closeTab, closePane, toggleFiles, reconnect, stopRetry, restoreLayout, findSession, listen,
    exportTab, importTab, forgetTab,
  }
}
