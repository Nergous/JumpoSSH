import { computed, nextTick, ref, watch } from 'vue'
import { api, errorText, onEvent, type DropPoint } from '../api'
import { t } from '../i18n'
import { markSeveralWindows } from '../lib/ownership'
import { parseTabPayload, sessionsOf } from '../models/tabTransfer'
import { isMainWindow, ownWindow, windowName } from '../lib/windowRole'
import { movable, useSessions, type Tab } from './useSessions'
import { pushToast } from './useToasts'
import { useTransfers } from './useTransfers'

/** The user closed an extra window that still has live connections: it asks what to do with them. */
const closeAsk = ref(false)
/** A tab is being handed over: a second click must wait. */
const busy = ref(false)

/**
 * Tabs in windows of their own. A tab can be taken out of the main window into a new one and sent back; the SSH
 * sessions stay in Go the whole time, so they go on while the tab moves. To keep every byte of output, Go holds the
 * output back, the page reads the screens of the terminals, the other window draws them and takes the sessions over.
 */
export function useTabWindows() {
  const sessions = useSessions()
  const transfers = useTransfers()

  /** Sends a tab to another window with `send`; the tab is removed here only when that worked. */
  async function handOver(tab: Tab, send: (payload: string, sids: string[]) => Promise<unknown>): Promise<boolean> {
    if (busy.value) return false
    if (!movable(tab)) {
      pushToast(t('windows.notReady'), 'info')
      return false
    }
    busy.value = true
    const sids = sessionsOf(tab)
    let held = false
    try {
      if (sids.length) {
        await api.holdSessions(sids)
        held = true
      }
      await send(JSON.stringify(sessions.exportTab(tab)), sids)
      transfers.dropSessions(sids)
      sessions.forgetTab(tab)
      return true
    } catch (e) {
      if (held) await api.releaseSessions(sids).catch(() => {})
      pushToast(`${t('windows.moveFailed')}: ${errorText(e)}`)
      return false
    } finally {
      busy.value = false
    }
  }

  /** Main window: shows the tab in a window of its own. */
  async function popOut(tab: Tab, at: DropPoint | null = null): Promise<boolean> {
    const title = tab.panes[0]?.server.name ?? ''
    const ok = await handOver(tab, (payload, sids) => api.detachTab(payload, sids, title, at))
    if (ok) markSeveralWindows()
    return ok
  }

  /** Sends the tab to another open window (the main one by default); a window left without tabs closes itself. */
  async function popIn(tab: Tab, window = 'main'): Promise<boolean> {
    const ok = await handOver(tab, (payload) => api.adoptTab(window, payload))
    if (ok) markSeveralWindows()
    return ok
  }

  /**
   * The tab was let go at (dx, dy), relative to the corner of this window (the pointer may be outside it): over another
   * window the tab joins it, anywhere else it gets a window of its own there.
   */
  async function dropTab(tab: Tab, dx: number, dy: number): Promise<boolean> {
    let target: DropPoint
    try {
      target = await api.dropTarget(ownWindow, Math.round(dx), Math.round(dy))
    } catch (e) {
      pushToast(errorText(e))
      return false
    }
    if (target.window) return popIn(tab, target.window)
    // The only tab of an extra window already is in a window of its own.
    if (!isMainWindow && sessions.tabs.value.length === 1) return false
    return popOut(tab, target)
  }

  /** Extra window, at start: takes the tab it was opened for and goes on with its sessions. */
  async function claim(): Promise<void> {
    let text = ''
    try {
      text = await api.takeDetached(windowName)
    } catch (e) {
      pushToast(errorText(e))
    }
    const payload = text ? parseTabPayload(text) : null
    if (!payload) {
      // Nothing to show (the page was reloaded, or the tab never arrived): an empty window is of no use.
      if (text) pushToast(t('windows.badTab'))
      void api.closeWindow(windowName).catch(() => {})
      return
    }
    const tab = sessions.importTab(payload)
    const sids = sessionsOf(tab)
    await nextTick()
    if (sids.length) await api.releaseSessions(sids).catch((e) => pushToast(errorText(e)))
  }

  /** A tab was handed to this window (from the main window or from an extra one). */
  function adopt(m: { window: string; payload: string }) {
    if (m.window !== ownWindow) return
    const payload = parseTabPayload(m.payload)
    if (!payload) {
      pushToast(t('windows.badTab'))
      return
    }
    markSeveralWindows()
    const tab = sessions.importTab(payload)
    const sids = sessionsOf(tab)
    if (sids.length) void api.releaseSessions(sids).catch((e) => pushToast(errorText(e)))
  }

  const liveSessions = computed(() =>
    sessions.tabs.value.reduce((n, tab) => n + tab.panes.filter((p) => p.sid && (p.status === 'connected' || p.status === 'connecting')).length, 0),
  )

  /** The user wants this (extra) window gone: closes at once when nothing is connected, otherwise asks. */
  function requestClose() {
    if (isMainWindow) return
    if (liveSessions.value === 0) {
      void api.closeWindow(windowName).catch(() => {})
    } else {
      closeAsk.value = true
    }
  }

  /** The dialog's "close": ends the connections of this window; the empty window closes by itself. */
  function closeAndDisconnect() {
    closeAsk.value = false
    for (const tab of [...sessions.tabs.value]) sessions.closeTab(tab)
  }

  /** The dialog's "return": hands the tab to the main window. */
  async function returnAll() {
    closeAsk.value = false
    for (const tab of [...sessions.tabs.value]) await popIn(tab)
  }

  /** Subscribes to the window events; returns the function that unsubscribes. */
  function listen(): () => void {
    const offs = [
      onEvent('tab:adopt', adopt),
      onEvent('window:close-request', (m) => m.window === windowName && requestClose()),
    ]
    // An extra window has nothing left to show once its tabs are gone: close it.
    const stop = watch(
      () => sessions.tabs.value.length,
      (n, was) => {
        if (!isMainWindow && n === 0 && was > 0) void api.closeWindow(windowName).catch(() => {})
      },
    )
    return () => {
      offs.forEach((off) => off())
      stop()
    }
  }

  return { closeAsk, busy, popOut, popIn, dropTab, claim, listen, requestClose, closeAndDisconnect, returnAll, liveSessions }
}
