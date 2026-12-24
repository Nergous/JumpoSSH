// The open tabs of this window and their panes: the shared state behind useSessions. The connection of a
// pane lives in connection.ts, moving a tab to another window in windowMove.ts.
import type { FitAddon } from '@xterm/addon-fit'
import type { Terminal } from '@xterm/xterm'
import { computed, ref } from 'vue'
import { setSessionOwner } from '../../lib/ownership'
import type { createInputQueue } from '../../terminal/inputQueue'
import type { FailureInfo, ServerView, SessionState } from '../../types'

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
  /** The folder of the shell, when the shell reports it (OSC 7, models/terminalDir.ts); null while unknown. */
  cwd: string | null
  /** The host name in the first such report of this connection. */
  cwdHost: string | null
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

export const tabs = ref<Tab[]>([])
export const activeKey = ref<string | null>(null)
/** The pane that shows a Go session, by session id. */
export const bySid = new Map<string, Pane>()
export const active = computed(() => tabs.value.find((x) => x.key === activeKey.value) ?? null)
export const activePane = computed(() => active.value?.panes.find((p) => p.key === active.value?.activePane) ?? null)
/** Panes with a live connection right now. */
export const connectedCount = computed(() => tabs.value.reduce((n, tab) => n + tab.panes.filter((p) => p.status === 'connected').length, 0))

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

/** A pane's connection: nothing is being asked of the user, so the tab can move to another window. */
export function movable(tab: Tab): boolean {
  return tab.panes.length > 0 && tab.panes.every((p) => p.status !== 'connecting')
}

/** Whether a Go session is shown by a terminal of this window. */
export function ownsSession(sid: string): boolean {
  return bySid.has(sid)
}
setSessionOwner(ownsSession)

/** The pane and tab of a Go session id, or null when it is gone. */
export function findSession(sid: string): { tab: Tab; pane: Pane } | null {
  const pane = bySid.get(sid)
  const tab = pane ? tabs.value.find((x) => x.panes.some((p) => p.key === pane.key)) : undefined
  return pane && tab ? { tab, pane } : null
}
