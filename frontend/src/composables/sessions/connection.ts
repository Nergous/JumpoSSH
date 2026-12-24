// The connection of one pane: connecting, automatic retries with growing pauses, and what the terminal
// says when a session ends. applyState is the single place where a session changes state.
import { markRaw, reactive } from 'vue'
import { api, errorText } from '../../api'
import { t } from '../../i18n'
import { newSessionId, paint } from '../../lib/utils'
import { failureFrom, retryableFailure } from '../../models/failureModel'
import { isQuickId } from '../../models/quickModel'
import { nextDir, parseDirReport } from '../../models/terminalDir'
import { createInputQueue } from '../../terminal/inputQueue'
import { attachTerminalKeys, createTerminal } from '../../terminal/terminal'
import type { ServerView, SessionState, TermStateEvent } from '../../types'
import { useServers } from '../useServers'
import { useAppearance } from '../useAppearance'
import { safe } from '../useToasts'
import { bySid, safeFit, type Pane } from './state'

export const MAX_RETRIES = 8

const { termTheme } = useAppearance()
const { settings, servers, loaded: serversLoaded } = useServers()

/** Seconds to wait before automatic attempt number n (1-based): 2, 4, 8, 16, then 30. */
export function retryDelay(n: number): number {
  return Math.min(30, 2 ** n)
}

/** Whole seconds until `retryAt` (never below 0); null when no attempt is scheduled. */
export function secondsUntil(retryAt: number | null, now: number): number | null {
  return retryAt === null ? null : Math.max(0, Math.ceil((retryAt - now) / 1000))
}

export function clearRetry(pane: Pane) {
  if (pane.retryTimer !== null) {
    clearTimeout(pane.retryTimer)
    pane.retryTimer = null
  }
  pane.retryAt = null
}

export function connect(pane: Pane) {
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
  pane.cwd = null
  pane.cwdHost = null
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
export function reconnect(pane: Pane) {
  if (pane.disposed) return
  pane.term.writeln('')
  pane.attempts = 0
  pane.auto = false
  connect(pane)
}

/** Cancels the pending automatic attempt; the pane then waits for a manual reconnect. */
export function stopRetry(pane: Pane) {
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
export function applyState(pane: Pane, sid: string, state: SessionState, message: string, event?: Partial<TermStateEvent>) {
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

/**
 * Sees what the user types in a pane before it is sent, and returns true when it took the input over
 * (composables/useBroadcast.ts repeats it in the other panes of the tab). One router at most.
 */
export type InputRouter = (pane: Pane, data: string) => boolean
let inputRouter: InputRouter | null = null
export function setInputRouter(router: InputRouter | null) {
  inputRouter = router
}

/** Listeners of what goes through a pane: keys of the user, output of the server (macros are run and recorded with them). */
export const paneTaps = {
  input: new Set<(pane: Pane, data: string) => void>(),
  output: new Set<(pane: Pane, bytes: Uint8Array) => void>(),
}

export function makePane(server: ServerView): Pane {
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
    cwd: null,
    cwdHost: null,
  }) as Pane

  // Returning true: the sequence is handled, whatever it said.
  term.parser?.registerOscHandler(7, (data) => {
    const report = parseDirReport(data)
    if (report) Object.assign(pane, nextDir(pane, report))
    return true
  })
  term.onData((data) => {
    if (pane.ended) {
      if (data === '\r') reconnect(pane)
      return
    }
    for (const tap of [...paneTaps.input]) tap(pane, data)
    if (inputRouter?.(pane, data)) return
    pane.input.push(data)
  })
  term.onResize(({ rows, cols }) => {
    const sid = pane.sid
    if (sid && !pane.ended) void safe(() => api.resize(sid, rows, cols), '', { quiet: true })
  })
  attachTerminalKeys(term)
  return pane
}

/** Closes the session of a pane and throws its terminal away. */
export function disposePane(pane: Pane) {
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
