import { ref } from 'vue'
import { readFlag, writeFlag } from '../lib/storage'
import { useIdentity } from './useIdentity'
import { useSessions, type Pane, type Tab } from './useSessions'
import { useTransfers } from './useTransfers'

/** localStorage flag: "1" (the default) = ask before closing a tab or pane that has a live connection. */
export const CONFIRM_CLOSE_KEY = 'jumpossh.confirmClose'

export interface CloseImpact {
  /** Panes with an open or opening connection. */
  sessions: number
  /** Transfers still running on those connections. */
  transfers: number
  /** Names of the production servers among those connections, without repeats. */
  production: string[]
}

export interface CloseRequest extends CloseImpact {
  tab: Tab
  /** Set when only this pane closes; null for the whole tab. */
  pane: Pane | null
}

type PaneLike = Pick<Pane, 'sid' | 'status' | 'server'>

/** What closing these panes would cut off. `isProduction` tells whether a server is marked as production now. */
export function closeImpact(
  panes: readonly PaneLike[],
  runningTransfers: (sids: string[]) => number,
  isProduction: (server: PaneLike['server']) => boolean = () => false,
): CloseImpact {
  const live = panes.filter((p) => p.sid && (p.status === 'connected' || p.status === 'connecting'))
  const production = [...new Set(live.filter((p) => isProduction(p.server)).map((p) => p.server.name))]
  return { sessions: live.length, transfers: runningTransfers(panes.flatMap((p) => (p.sid ? [p.sid] : []))), production }
}

/**
 * Running transfers always ask (their data would be cut), and so does a live connection to a production
 * server; any other live connection asks unless the user opted out.
 */
export function needsConfirm(impact: CloseImpact, askForSessions: boolean): boolean {
  return impact.transfers > 0 || impact.production.length > 0 || (impact.sessions > 0 && askForSessions)
}

/** The question can be switched off for the future only when nothing but plain connections is at stake. */
export function canStopAsking(impact: CloseImpact): boolean {
  return impact.transfers === 0 && impact.production.length === 0
}

const request = ref<CloseRequest | null>(null)
const askBeforeClose = ref(readFlag(CONFIRM_CLOSE_KEY, true))

/** Closing a tab or pane that still has a connection asks first; this holds the pending question. */
export function useCloseConfirm() {
  const sessions = useSessions()
  const transfers = useTransfers()
  const { identity } = useIdentity()

  function ask(tab: Tab, pane: Pane | null) {
    const panes = pane ? [pane] : tab.panes
    const impact = closeImpact(panes, (sids) => transfers.runningFor(sids).length, (s) => identity(s).production)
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

  /** The user agreed; `dontAskAgain` stores the preference for plain closes (no transfers, no production server). */
  function confirm(dontAskAgain: boolean) {
    const r = request.value
    request.value = null
    if (!r) return
    if (dontAskAgain && canStopAsking(r)) setAsk(false)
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
