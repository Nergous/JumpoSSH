import { shallowRef } from 'vue'
import { api, onEvent } from '../api'
import { t } from '../i18n'
import { isMine } from '../lib/ownership'
import {
  applyEvent,
  combinedFraction,
  isRunning,
  retryRequest,
  type TransferEntry,
  type TransferMeta,
} from '../models/transferModel'
import type { TransferEvent } from '../types'
import { safe } from './useToasts'

/** What the transfer manager needs to know about a terminal session (answered by useSessions). */
export interface SessionInfo {
  tabKey: string
  title: string
  /** The session is connected, so a transfer can be started on it. */
  alive: boolean
}
export type SessionResolver = (sid: string) => SessionInfo | null

// One store for the whole program, fed by the `sftp:progress` events: it does not depend on which
// file panel is mounted (or whether any is), so transfers keep being tracked when a tab is in the
// background or its panel is closed.
const entries = shallowRef<TransferEntry[]>([])
const metas = new Map<string, TransferMeta>()
const watchers = new Set<(entry: TransferEntry) => void>()
let resolver: SessionResolver = () => null
let listeners = 0
let unsubscribe: () => void = () => {}

export function setSessionResolver(fn: SessionResolver) {
  resolver = fn
}

function handle(ev: TransferEvent) {
  if (!isMine(ev.session)) return // the session is shown by another window
  const info = resolver(ev.session)
  const meta = metas.get(ev.id)
  const before = entries.value
  entries.value = applyEvent(entries.value, ev, { now: Date.now(), tabKey: info?.tabKey ?? '', title: info?.title ?? '' }, meta)
  if (meta && entries.value.some((x) => x.id === ev.id)) metas.delete(ev.id)
  if (entries.value === before) return
  const entry = entries.value.find((x) => x.id === ev.id)
  if (entry) for (const w of watchers) w(entry)
}

/** Starts feeding the store from the Go events (counted: call the returned function once per call). */
function listen(): () => void {
  if (listeners++ === 0) {
    try {
      unsubscribe = onEvent('sftp:progress', handle)
    } catch {
      unsubscribe = () => {} // no Wails runtime (browser preview): the list just stays empty
    }
  }
  let released = false
  return () => {
    if (released) return
    released = true
    if (--listeners === 0) {
      unsubscribe()
      unsubscribe = () => {}
    }
  }
}

/** Remembers what the program asked for (the full path list of an upload) once Go returned the transfer id. */
function register(id: string, meta: TransferMeta) {
  const i = entries.value.findIndex((x) => x.id === id)
  if (i < 0) {
    metas.set(id, meta)
    return
  }
  const next = [...entries.value]
  next[i] = { ...next[i]!, kind: meta.kind, remote: meta.remote, paths: meta.paths }
  entries.value = next
}

/** Called after every applied event (the file panel refreshes its listing from it). */
function onUpdate(cb: (entry: TransferEntry) => void): () => void {
  watchers.add(cb)
  return () => watchers.delete(cb)
}

function runningFor(sessions: readonly string[]): TransferEntry[] {
  const set = new Set(sessions)
  return entries.value.filter((e) => isRunning(e) && set.has(e.session))
}

function canRetry(e: TransferEntry): boolean {
  return retryRequest(e) !== null && resolver(e.session)?.alive === true
}

function remove(id: string) {
  metas.delete(id)
  entries.value = entries.value.filter((x) => x.id !== id)
}

/** Forgets the transfers of sessions that moved to another window (it shows them from now on). */
function dropSessions(sids: readonly string[]) {
  const set = new Set(sids)
  entries.value = entries.value.filter((x) => !set.has(x.session))
}

function clearFinished() {
  entries.value = entries.value.filter(isRunning)
}

function cancel(id: string): Promise<unknown> {
  // The transfer may have finished meanwhile: not worth a message.
  return safe(() => api.sftpCancel(id), '', { quiet: true })
}

/** Starts the same upload or download again; the old entry is replaced by the new one. */
async function retry(e: TransferEntry): Promise<void> {
  const req = retryRequest(e)
  if (!req || !canRetry(e)) return
  const label = t('transfers.retryFailed')
  const id =
    req.kind === 'download'
      ? await safe(() => api.sftpDownload(req.session, req.remote, req.local), label)
      : await safe(() => api.sftpUpload(req.session, req.remoteDir, req.paths), label)
  if (!id) return
  if (req.kind === 'upload') register(id, { kind: 'upload', remote: req.remoteDir, paths: req.paths })
  remove(e.id)
}

/** Forgets everything (tests; the program never needs it). */
function reset() {
  entries.value = []
  metas.clear()
  watchers.clear()
}

export function useTransfers() {
  return {
    entries, listen, register, onUpdate, runningFor, canRetry, remove, clearFinished, dropSessions, cancel, retry, reset,
    progress: () => combinedFraction(entries.value),
  }
}
