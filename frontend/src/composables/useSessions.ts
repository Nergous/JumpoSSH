import type { FitAddon } from '@xterm/addon-fit'
import type { Terminal } from '@xterm/xterm'
import { computed, markRaw, reactive, ref, watch } from 'vue'
import { api, errorText, onEvent } from '../api'
import { failureFrom, retryableFailure } from '../models/failureModel'
import { neighborPane, type Arrow } from '../models/hotkeys'
import { t } from '../i18n'
import { createInputQueue } from '../terminal/inputQueue'
import { setSessionOwner } from '../lib/ownership'
import { isQuickId } from '../models/quickModel'
import type { SavedLayout } from '../models/sessionLayout'
import type { PanePayload, TabPayload } from '../models/tabTransfer'
import { attachTerminalKeys, createTerminal, serializeTerminal } from '../terminal/terminal'
import type { FailureInfo, ServerView, SessionState, TermStateEvent } from '../types'
import { base64ToBytes, newSessionId, paint } from '../lib/utils'
import { safe } from './useToasts'
import { setSessionResolver } from './useTransfers'
import { useServers } from './useServers'
import { useTheme } from './useTheme'

/** One SSH connection with its terminal. A tab holds one or more panes (split view). */
export interface Pane {
  /** UI identity; stays the same across reconnects. */
  key: string
  server: ServerView
  /** Id of the current Go session; changes on every (re)connect. */
  sid: string | null
  status: SessionState
  /** The session is over (or waiting for an automatic retry); Enter in the terminal reconnects. */
  ended: boolean
  term: Terminal
  fit: FitAddon
  input: ReturnType<typeof createInputQueue>
  /** Automatic reconnect attempts since the last successful connection. */
  attempts: number
  /** The current connection attempt was started automatically. */
  auto: boolean
  retryTimer: number | null
  /** When the next automatic attempt starts (epoch ms); null while none is scheduled. */
  retryAt: number | null
  /** Session id whose end was already handled: a second report of the same end does nothing. */
  endedSid: string | null
  /** The pane was closed; late results of its calls are ignored. */
  disposed: boolean
  /** Why the last connection attempt failed; null while connecting, connected, or when it did not fail. */
  failure: FailureInfo | null
}

export type SplitDirection = 'row' | 'column'

export interface Tab {
  key: string
  panes: Pane[]
  direction: SplitDirection
  activePane: string
  /** The file manager is open. */
  files: boolean
}

export const MAX_PANES = 4
export const MAX_RETRIES = 8

const tabs = ref<Tab[]>([])
const activeKey = ref<string | null>(null)
const bySid = new Map<string, Pane>()
const active = computed(() => tabs.value.find((x) => x.key === activeKey.value) ?? null)
const activePane = computed(() => active.value?.panes.find((p) => p.key === active.value?.activePane) ?? null)
/** Panes with a live connection right now. */
const connectedCount = computed(() => tabs.value.reduce((n, tab) => n + tab.panes.filter((p) => p.status === 'connected').length, 0))

const { termTheme } = useTheme()
watch(termTheme, (theme) => {
  for (const tab of tabs.value) for (const p of tab.panes) p.term.options.theme = theme
})

const { settings, servers, loaded: serversLoaded } = useServers()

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

export function safeFit(pane: Pane) {
  try {
    pane.fit.fit()
  } catch {
    /* hidden or not laid out yet */
  }
}

/** Session the file manager of a pane rides on: only a connected pane has one. */
export function connectedSid(pane: Pane | null | undefined): string | null {
  return pane?.status === 'connected' ? pane.sid : null
}

/** Seconds to wait before automatic attempt number n (1-based): 2, 4, 8, 16, then 30. */
export function retryDelay(n: number): number {
  return Math.min(30, 2 ** n)
}

/** Whole seconds until `retryAt` (never below 0); null when no attempt is scheduled. */
export function secondsUntil(retryAt: number | null, now: number): number | null {
  return retryAt === null ? null : Math.max(0, Math.ceil((retryAt - now) / 1000))
}

function clearRetry(pane: Pane) {
  if (pane.retryTimer !== null) {
    clearTimeout(pane.retryTimer)
    pane.retryTimer = null
  }
  pane.retryAt = null
}

function connect(pane: Pane) {
  if (pane.disposed) return
  clearRetry(pane)
  if (pane.sid) {
    bySid.delete(pane.sid)
    pane.input.clear()
  }
  const { name, user, host, port, id } = pane.server
  if (!isQuickId(id) && serversLoaded.value && !servers.value.some((s) => s.id === id)) {
    // The server was deleted in the editor while this pane was open.
    pane.sid = null
    pane.attempts = 0
    pane.auto = false
    pane.status = 'failed'
    pane.failure = null
    endPane(pane, 'red', t('term.serverMissing', { name }))
    return
  }
  const sid = newSessionId()
  pane.sid = sid
  pane.ended = false
  pane.endedSid = null
  pane.failure = null
  pane.status = 'connecting'
  bySid.set(sid, pane)
  pane.term.writeln(paint('cyan', t('term.connecting', { name, target: `${user}@${host}:${port}` })))
  let call: Promise<void>
  try {
    call = api.connect(sid, id, pane.term.rows, pane.term.cols, pane.auto)
  } catch (e) {
    call = Promise.reject(e)
  }
  call.catch((e) => {
    // The pane may have reconnected or been closed meanwhile; Go may also have reported the failure by event.
    if (pane.disposed || pane.sid !== sid) return
    applyState(pane, sid, 'failed', errorText(e))
  })
}

/** Reconnects at once (Enter, the overlay button): forgets the retry counter and any pending wait. */
function reconnect(pane: Pane) {
  if (pane.disposed) return
  pane.term.writeln('')
  pane.attempts = 0
  pane.auto = false
  connect(pane)
}

/** Cancels the pending automatic attempt; the pane then waits for a manual reconnect. */
function stopRetry(pane: Pane) {
  if (pane.retryTimer === null) return
  clearRetry(pane)
  pane.auto = false
  pane.term.write(`${paint('yellow', t('term.retryStopped'))}\r\n${paint('gray', t('term.reconnect'))}\r\n`)
}

/** Waits (with growing pauses) and connects again; gives up after MAX_RETRIES attempts. */
function scheduleRetry(pane: Pane): boolean {
  if (!settings.value.autoReconnect || pane.attempts >= MAX_RETRIES) return false
  pane.attempts++
  pane.auto = true
  pane.ended = true // Enter reconnects at once
  const seconds = retryDelay(pane.attempts)
  pane.term.write(`${paint('yellow', t('term.retry', { seconds, n: pane.attempts, max: MAX_RETRIES }))}\r\n`)
  pane.retryAt = Date.now() + seconds * 1000
  pane.retryTimer = window.setTimeout(() => {
    pane.retryTimer = null
    pane.retryAt = null
    connect(pane)
  }, seconds * 1000)
  return true
}

function endPane(pane: Pane, color: 'red' | 'yellow', message: string) {
  pane.ended = true
  pane.auto = false
  clearRetry(pane)
  pane.term.write(`\r\n${paint(color, message || t('term.ended'))}\r\n`)
  pane.term.write(`${paint('gray', t('term.reconnect'))}\r\n`)
}

function giveUp(pane: Pane) {
  if (settings.value.autoReconnect) pane.term.write(`${paint('yellow', t('term.gaveUp', { max: MAX_RETRIES }))}\r\n`)
  endPane(pane, 'red', '')
}

/**
 * The single place where a session changes state. The end of a session (lost, failed, closed) is
 * handled once per session id, however many times Go reports it or the connect call rejects.
 */
function applyState(pane: Pane, sid: string, state: SessionState, message: string, event?: Partial<TermStateEvent>) {
  if (pane.disposed || pane.sid !== sid) return
  if (state === 'connected') {
    pane.status = state
    pane.attempts = 0
    pane.auto = false
    pane.failure = null
    safeFit(pane)
    void safe(() => api.resize(sid, pane.term.rows, pane.term.cols), '', { quiet: true })
    return
  }
  if (state === 'connecting') {
    pane.status = state
    return
  }
  if (pane.endedSid === sid) return
  pane.endedSid = sid
  pane.status = state
  switch (state) {
    case 'lost':
      pane.term.write(`\r\n${paint('red', message || t('term.lost'))}\r\n`)
      if (!scheduleRetry(pane)) giveUp(pane)
      break
    case 'failed':
      pane.failure = failureFrom(message, event)
      if (pane.auto && retryableFailure(event?.kind)) {
        // A retry that failed again (network still down): keep trying, show why once.
        pane.term.write(`${paint('red', message)}\r\n`)
        if (!scheduleRetry(pane)) giveUp(pane)
      } else {
        // A manual attempt, or an automatic one that no waiting will fix (wrong password, changed
        // host key, a question that needs an answer): stop here. Enter reconnects as a manual attempt.
        endPane(pane, 'red', message)
      }
      break
    case 'closed':
      endPane(pane, 'yellow', message)
      break
  }
}

function makePane(server: ServerView): Pane {
  const { term, fit } = createTerminal(termTheme.value)
  const pane = reactive({
    key: newSessionId(),
    server,
    sid: null,
    status: 'connecting',
    ended: false,
    term,
    fit,
    input: markRaw(createInputQueue((data) => (pane.sid ? api.write(pane.sid, data) : Promise.resolve()))),
    attempts: 0,
    auto: false,
    retryTimer: null,
    retryAt: null,
    endedSid: null,
    disposed: false,
    failure: null,
  }) as Pane

  term.onData((data) => {
    if (pane.ended) {
      if (data === '\r') reconnect(pane)
      return
    }
    pane.input.push(data)
  })
  term.onResize(({ rows, cols }) => {
    const sid = pane.sid
    if (sid && !pane.ended) void safe(() => api.resize(sid, rows, cols), '', { quiet: true })
  })
  attachTerminalKeys(term)
  return pane
}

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
  const pane = makePane(server ?? base.server)
  if (tab.panes.length === 1) tab.direction = direction
  tab.panes.push(pane)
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

function disposePane(pane: Pane) {
  pane.disposed = true
  clearRetry(pane)
  pane.input.clear()
  if (pane.sid) {
    const sid = pane.sid
    void safe(() => api.close(sid), '', { quiet: true })
    bySid.delete(sid)
  }
  pane.term.dispose()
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

/** A pane's connection: nothing is being asked of the user, so the tab can move to another window. */
export function movable(tab: Tab): boolean {
  return tab.panes.length > 0 && tab.panes.every((p) => p.status !== 'connecting')
}

/** Describes a tab for another window: its panes, their sessions and what their terminals show. */
function exportTab(tab: Tab): TabPayload {
  const panes: PanePayload[] = tab.panes.map((p) => ({
    server: JSON.parse(JSON.stringify(p.server)) as ServerView,
    sid: p.sid,
    status: p.status,
    ended: p.ended,
    attempts: p.attempts,
    auto: p.auto,
    retryIn: p.retryAt === null ? null : Math.max(0, p.retryAt - Date.now()),
    endedSid: p.endedSid,
    failure: p.failure ? (JSON.parse(JSON.stringify(p.failure)) as FailureInfo) : null,
    rows: p.term.rows,
    cols: p.term.cols,
    screen: serializeTerminal(p.term),
  }))
  return {
    v: 1,
    direction: tab.direction,
    activePane: Math.max(0, tab.panes.findIndex((p) => p.key === tab.activePane)),
    files: tab.files,
    panes,
  }
}

/** Opens a tab that another window sent: same sessions, terminals redrawn as they were. Nothing is connected anew. */
function importTab(payload: TabPayload): Tab {
  const panes = payload.panes.map((pp) => {
    const pane = makePane(pp.server)
    pane.term.resize(pp.cols, pp.rows) // before the session is attached: the resize must not reach Go
    if (pp.screen) pane.term.write(pp.screen)
    pane.sid = pp.sid
    pane.status = pp.status
    pane.ended = pp.ended
    pane.attempts = pp.attempts
    pane.auto = pp.auto
    pane.endedSid = pp.endedSid
    pane.failure = pp.failure
    if (pp.sid) bySid.set(pp.sid, pane)
    if (pp.retryIn !== null) {
      pane.retryAt = Date.now() + pp.retryIn
      pane.retryTimer = window.setTimeout(() => {
        pane.retryTimer = null
        pane.retryAt = null
        connect(pane)
      }, pp.retryIn)
    }
    return pane
  })
  const tab = reactive({
    key: newSessionId(),
    panes,
    direction: payload.direction,
    activePane: panes[payload.activePane]!.key,
    files: payload.files,
  }) as Tab
  tabs.value.push(tab)
  activeKey.value = tab.key
  return tab
}

/** Removes a tab that moved to another window. Its sessions go on: only the terminals here are thrown away. */
function forgetTab(tab: Tab) {
  const i = tabs.value.findIndex((x) => x.key === tab.key)
  if (i < 0) return
  for (const p of tab.panes) {
    p.disposed = true
    clearRetry(p)
    p.input.clear()
    if (p.sid) bySid.delete(p.sid)
    p.term.dispose()
  }
  tabs.value.splice(i, 1)
  if (activeKey.value === tab.key) activeKey.value = tabs.value[Math.min(i, tabs.value.length - 1)]?.key ?? null
}

/** Whether a Go session is shown by a terminal of this window. */
export function ownsSession(sid: string): boolean {
  return bySid.has(sid)
}
setSessionOwner(ownsSession)

/** The pane and tab of a Go session id, or null when it is gone. */
function findSession(sid: string): { tab: Tab; pane: Pane } | null {
  const pane = bySid.get(sid)
  const tab = pane ? tabs.value.find((x) => x.panes.some((p) => p.key === pane.key)) : undefined
  return pane && tab ? { tab, pane } : null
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
    openTab, openInSplit, split, activate, activateNumber, cycleTab, focusPane, focusNeighbor,
    closeTab, closePane, toggleFiles, reconnect, stopRetry, restoreLayout, findSession, listen,
    exportTab, importTab, forgetTab,
  }
}
