import type { TransferEvent, TransferKind, TransferState } from '../types'

// Pure part of the global transfer manager: how `sftp:progress` events become entries of the list.

/** Finished transfers kept in the history. */
export const HISTORY_LIMIT = 100
/** Smoothing of the speed estimate: the weight of the newest sample. */
const SPEED_WEIGHT = 0.4

export interface TransferEntry {
  id: string
  /** Terminal session the transfer runs on. */
  session: string
  /** Tab the session belongs to ("" when it is unknown, e.g. already closed). */
  tabKey: string
  /** Server name, for the list. */
  title: string
  kind: TransferKind
  name: string
  /** Download: remote source. Upload: remote destination directory. */
  remote: string
  /** Download: local destination. Upload: local source of the item being sent. */
  local: string
  /** Upload: every local path of the request (kept to retry only what is left). */
  paths: string[]
  state: TransferState
  done: number
  total: number
  /** 1-based item being sent, and how many there are. */
  index: number
  count: number
  /** Bytes per second, smoothed; 0 when unknown. */
  speed: number
  error: string
  startedAt: number
  finishedAt: number | null
  /** Progress sample the speed is measured from. */
  sampleDone: number
  sampleAt: number
}

export interface TransferContext {
  now: number
  /** Where the session lives; looked up when the entry is created. */
  tabKey: string
  title: string
}

/** What the program knows about a transfer it started (the Go events do not carry the full path list). */
export interface TransferMeta {
  kind: TransferKind
  remote: string
  paths: string[]
}

export function isRunning(e: Pick<TransferEntry, 'state'>): boolean {
  return e.state === 'running'
}

function kindOf(ev: TransferEvent, meta?: TransferMeta): TransferKind {
  return ev.kind ?? meta?.kind ?? 'download'
}

function newEntry(ev: TransferEvent, ctx: TransferContext, meta?: TransferMeta): TransferEntry {
  return {
    id: ev.id,
    session: ev.session,
    tabKey: ctx.tabKey,
    title: ctx.title,
    kind: kindOf(ev, meta),
    name: ev.name,
    remote: ev.remote ?? meta?.remote ?? '',
    local: ev.local ?? '',
    paths: meta?.paths ?? [],
    state: ev.state,
    done: ev.done,
    total: ev.total,
    index: ev.index,
    count: ev.count,
    speed: 0,
    error: ev.message,
    startedAt: ctx.now,
    finishedAt: ev.state === 'running' ? null : ctx.now,
    sampleDone: ev.done,
    sampleAt: ctx.now,
  }
}

function withSpeed(prev: TransferEntry, done: number, now: number): Pick<TransferEntry, 'speed' | 'sampleDone' | 'sampleAt'> {
  const dt = (now - prev.sampleAt) / 1000
  // `done` restarts for every item of a multi-file upload: take a fresh baseline instead of a negative speed.
  if (done < prev.sampleDone) return { speed: prev.speed, sampleDone: done, sampleAt: now }
  if (dt < 0.25) return { speed: prev.speed, sampleDone: prev.sampleDone, sampleAt: prev.sampleAt }
  const instant = (done - prev.sampleDone) / dt
  const speed = prev.speed === 0 ? instant : prev.speed * (1 - SPEED_WEIGHT) + instant * SPEED_WEIGHT
  return { speed, sampleDone: done, sampleAt: now }
}

/** Keeps every running entry and the newest HISTORY_LIMIT finished ones. */
export function capHistory(list: TransferEntry[], limit = HISTORY_LIMIT): TransferEntry[] {
  const finished = list.filter((e) => !isRunning(e))
  if (finished.length <= limit) return list
  const drop = new Set(
    [...finished]
      .sort((a, b) => (a.finishedAt ?? 0) - (b.finishedAt ?? 0))
      .slice(0, finished.length - limit)
      .map((e) => e.id),
  )
  return list.filter((e) => !drop.has(e.id))
}

/** Applies one progress event. Returns the same array when the event changes nothing. */
export function applyEvent(list: TransferEntry[], ev: TransferEvent, ctx: TransferContext, meta?: TransferMeta, limit = HISTORY_LIMIT): TransferEntry[] {
  const i = list.findIndex((x) => x.id === ev.id)
  if (i < 0) return capHistory([...list, newEntry(ev, ctx, meta)], limit)
  const prev = list[i]!
  // A late "running" update must not bring a finished transfer back.
  if (!isRunning(prev)) return list
  const running = ev.state === 'running'
  const sample = running ? withSpeed(prev, ev.done, ctx.now) : { speed: 0, sampleDone: prev.sampleDone, sampleAt: prev.sampleAt }
  const next: TransferEntry = {
    ...prev,
    ...sample,
    kind: ev.kind ?? prev.kind,
    name: ev.name || prev.name,
    remote: ev.remote || prev.remote,
    local: ev.local || prev.local,
    state: ev.state,
    done: ev.done,
    total: ev.total,
    index: ev.index,
    count: ev.count,
    error: ev.message,
    finishedAt: running ? null : ctx.now,
  }
  const out = [...list]
  out[i] = next
  return running ? out : capHistory(out, limit)
}

/** Fraction 0..1 over all items of the request, or null when the size is unknown. */
export function overallFraction(e: TransferEntry): number | null {
  if (e.state === 'done') return 1
  if (!e.total || e.total <= 0) return null
  const item = Math.min(1, Math.max(0, e.done / e.total))
  const count = Math.max(1, e.count)
  return Math.min(1, (Math.max(1, e.index) - 1 + item) / count)
}

/** Combined progress of several running transfers (0..1), null when none has a known size. */
export function combinedFraction(list: readonly TransferEntry[]): number | null {
  const running = list.filter(isRunning)
  const known = running.map(overallFraction).filter((f): f is number => f !== null)
  if (known.length === 0) return null
  return known.reduce((a, b) => a + b, 0) / known.length
}

/** Seconds left at the current speed, or null when it cannot be told. */
export function secondsLeft(e: TransferEntry): number | null {
  if (!isRunning(e) || e.speed <= 0 || e.total <= 0 || e.count > 1) return null
  return Math.max(0, Math.ceil((e.total - e.done) / e.speed))
}

export type RetryRequest =
  | { kind: 'download'; session: string; remote: string; local: string }
  | { kind: 'upload'; session: string; remoteDir: string; paths: string[] }

/**
 * What to call again for a failed or cancelled transfer, or null when the entry lacks the data.
 * An upload resumes from the item that failed: the items before it are done and are not sent twice.
 */
export function retryRequest(e: TransferEntry): RetryRequest | null {
  if (e.state !== 'error' && e.state !== 'cancelled') return null
  if (e.kind === 'download') {
    return e.remote && e.local ? { kind: 'download', session: e.session, remote: e.remote, local: e.local } : null
  }
  if (!e.remote) return null
  const rest = e.paths.length > 0 ? e.paths.slice(Math.max(0, Math.min(e.paths.length - 1, e.index - 1))) : e.local ? [e.local] : []
  return rest.length > 0 ? { kind: 'upload', session: e.session, remoteDir: e.remote, paths: rest } : null
}
