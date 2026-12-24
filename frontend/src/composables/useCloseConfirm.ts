import { ref } from 'vue'
import { readFlag, writeFlag } from '../lib/storage'
import { useSessions, type Pane, type Tab } from './useSessions'
import { useTransfers } from './useTransfers'

/** localStorage flag: "1" (the default) = ask before closing a tab or pane that has a live connection. */
export const CONFIRM_CLOSE_KEY = 'jumpossh.confirmClose'

export interface CloseImpact {
  /** Panes with an open or opening connection. */
  sessions: number
  /** Transfers still running on those connections. */
  transfers: number
}

export interface CloseRequest extends CloseImpact {
  tab: Tab
  /** Set when only this pane closes; null for the whole tab. */
  pane: Pane | null
}

type PaneLike = Pick<Pane, 'sid' | 'status'>

/** What closing these panes would cut off. */
export function closeImpact(panes: readonly PaneLike[], runningTransfers: (sids: string[]) => number): CloseImpact {
  const live = panes.filter((p) => p.sid && (p.status === 'connected' || p.status === 'connecting'))
  return { sessions: live.length, transfers: runningTransfers(panes.flatMap((p) => (p.sid ? [p.sid] : []))) }
}

/** Running transfers always ask (their data would be cut); a live connection asks unless the user opted out. */
export function needsConfirm(impact: CloseImpact, askForSessions: boolean): boolean {
  return impact.transfers > 0 || (impact.sessions > 0 && askForSessions)
}

const request = ref<CloseRequest | null>(null)
const askBeforeClose = ref(readFlag(CONFIRM_CLOSE_KEY, true))

/** Closing a tab or pane that still has a connection asks first; this holds the pending question. */
export function useCloseConfirm() {
  const sessions = useSessions()
  const transfers = useTransfers()

  function ask(tab: Tab, pane: Pane | null) {
    const panes = pane ? [pane] : tab.panes
    const impact = closeImpact(panes, (sids) => transfers.runningFor(sids).length)
    if (!needsConfirm(impact, askBeforeClose.value)) return run(tab, pane)
    request.value = { tab, pane, ...impact }
  }

  function run(tab: Tab, pane: Pane | null) {
    if (pane) sessions.closePane(tab, pane)
    else sessions.closeTab(tab)
  }

  /** Close button, middle click or hotkey on a tab. */
  const requestCloseTab = (tab: Tab) => ask(tab, null)
  /** Close button of a pane; the last pane of a tab closes the tab. */
  const requestClosePane = (tab: Tab, pane: Pane) => ask(tab, tab.panes.length <= 1 ? null : pane)

  /** The user agreed; `dontAskAgain` stores the preference for plain (transfer-free) closes. */
  function confirm(dontAskAgain: boolean) {
    const r = request.value
    request.value = null
    if (!r) return
    if (dontAskAgain && r.transfers === 0) setAsk(false)
    run(r.tab, r.pane)
  }

  function cancel() {
    request.value = null
  }

  function setAsk(value: boolean) {
    askBeforeClose.value = value
    writeFlag(CONFIRM_CLOSE_KEY, value)
  }

  return { request, askBeforeClose, setAsk, requestCloseTab, requestClosePane, confirm, cancel }
}
