import type { FailureInfo, ServerView, SessionState } from '../types'
import { arrange, readLayout, type LayoutNode } from './paneLayout'

/**
 * A tab on its way to another window. The SSH sessions stay in Go; what moves is the description of the tab and
 * the picture of each terminal, so the new window shows the same thing and goes on with the same sessions.
 */
export interface PanePayload {
  server: ServerView
  /** The Go session the pane shows; null when it has none (ended and not reconnected). */
  sid: string | null
  status: SessionState
  ended: boolean
  attempts: number
  auto: boolean
  /** Milliseconds until the next automatic attempt; null when none is scheduled. */
  retryIn: number | null
  endedSid: string | null
  failure: FailureInfo | null
  rows: number
  cols: number
  /** The terminal's screen and scrollback as escape sequences (xterm serialize add-on). */
  screen: string
  /** The folder of the shell and the host that reported it (see terminalDir.ts); null when unknown. */
  cwd: string | null
  cwdHost: string | null
}

export interface TabPayload {
  v: 1
  /** The panes are named by their index. */
  layout: LayoutNode
  /** Index of the focused pane. */
  activePane: number
  files: boolean
  panes: PanePayload[]
}

const STATES: readonly string[] = ['connecting', 'connected', 'failed', 'closed', 'lost']
const MAX_PANES = 4

const isObj = (x: unknown): x is Record<string, unknown> => typeof x === 'object' && x !== null && !Array.isArray(x)
const isSize = (x: unknown): x is number => typeof x === 'number' && Number.isInteger(x) && x >= 1 && x <= 1000

/** The sessions a tab holds (the ones Go has to hold back while the tab moves). */
export function sessionsOf(tab: { panes: ReadonlyArray<{ sid: string | null }> }): string[] {
  return tab.panes.flatMap((p) => (p.sid ? [p.sid] : []))
}

/** Reads what another window sent; null when it is not a usable tab description. */
export function parseTabPayload(text: string): TabPayload | null {
  let raw: unknown
  try {
    raw = JSON.parse(text)
  } catch {
    return null
  }
  if (!isObj(raw) || raw.v !== 1 || !Array.isArray(raw.panes)) return null
  if (raw.panes.length < 1 || raw.panes.length > MAX_PANES) return null
  const panes: PanePayload[] = []
  for (const p of raw.panes as unknown[]) {
    if (!isObj(p) || !isObj(p.server) || typeof p.server.id !== 'string' || typeof p.server.name !== 'string') return null
    if (typeof p.status !== 'string' || !STATES.includes(p.status)) return null
    if (!isSize(p.rows) || !isSize(p.cols)) return null
    panes.push({
      server: p.server as unknown as ServerView,
      sid: typeof p.sid === 'string' && p.sid ? p.sid : null,
      status: p.status as SessionState,
      ended: p.ended === true,
      attempts: typeof p.attempts === 'number' && p.attempts >= 0 ? Math.floor(p.attempts) : 0,
      auto: p.auto === true,
      retryIn: typeof p.retryIn === 'number' && p.retryIn >= 0 ? p.retryIn : null,
      endedSid: typeof p.endedSid === 'string' ? p.endedSid : null,
      failure: isObj(p.failure) ? (p.failure as unknown as FailureInfo) : null,
      rows: p.rows,
      cols: p.cols,
      screen: typeof p.screen === 'string' ? p.screen : '',
      cwd: typeof p.cwd === 'string' && p.cwd.startsWith('/') ? p.cwd : null,
      cwdHost: typeof p.cwdHost === 'string' ? p.cwdHost : null,
    })
  }
  const index = typeof raw.activePane === 'number' ? Math.floor(raw.activePane) : 0
  return {
    v: 1,
    layout: readLayout(raw.layout, panes.length) ?? arrange(panes.map((_, i) => String(i)), 'columns'),
    activePane: Math.min(Math.max(index, 0), panes.length - 1),
    files: raw.files === true,
    panes,
  }
}
