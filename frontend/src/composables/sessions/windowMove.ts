// Moving a tab to another window of the program: the tab is described here, opened there with the same
// sessions, and forgotten here. Nothing is connected anew.
import { markRaw, reactive } from 'vue'
import { newSessionId } from '../../lib/utils'
import { renamePanes } from '../../models/paneLayout'
import type { PanePayload, TabPayload } from '../../models/tabTransfer'
import { serializeTerminal } from '../../terminal/terminal'
import type { FailureInfo, ServerView } from '../../types'
import { clearRetry, connect, makePane } from './connection'
import { activeKey, bySid, dropTab, tabs, type Tab } from './state'

/** Describes a tab for another window: its panes, their sessions and what their terminals show. */
export function exportTab(tab: Tab): TabPayload {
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
    cwd: p.cwd,
    cwdHost: p.cwdHost,
  }))
  return {
    v: 1,
    layout: renamePanes(tab.layout, (key) => String(tab.panes.findIndex((p) => p.key === key))),
    activePane: Math.max(0, tab.panes.findIndex((p) => p.key === tab.activePane)),
    files: tab.files,
    panes,
  }
}

/** Opens a tab that another window sent: same sessions, terminals redrawn as they were. Nothing is connected anew. */
export function importTab(payload: TabPayload): Tab {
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
    pane.cwd = pp.cwd
    pane.cwdHost = pp.cwdHost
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
    layout: markRaw(renamePanes(payload.layout, (i) => panes[Number(i)]!.key)),
    activePane: panes[payload.activePane]!.key,
    files: payload.files,
  }) as Tab
  tabs.value.push(tab)
  activeKey.value = tab.key
  return tab
}

/** Removes a tab that moved to another window. Its sessions go on: only the terminals here are thrown away. */
export function forgetTab(tab: Tab) {
  if (!tabs.value.some((x) => x.key === tab.key)) return
  for (const p of tab.panes) {
    p.disposed = true
    clearRetry(p)
    p.input.clear()
    if (p.sid) bySid.delete(p.sid)
    p.term.dispose()
  }
  dropTab(tab)
}
