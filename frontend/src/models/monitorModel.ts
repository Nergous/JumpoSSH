// The load of a server (CPU, memory, disks) as the sidebar shows it. Pure functions; asking for the
// figures is in composables/useMonitor.ts.
import type { LoadDisk, LoadSample } from '../types'

/** Seconds between two measurements that can be chosen; 0 turns them off. */
export const MONITOR_INTERVALS = [0, 5, 10, 30, 60] as const
export const DEFAULT_INTERVAL = 10

/** How many measurements the charts show. */
export const HISTORY = 60

export interface LoadPoint {
  /** Percent; null when it was not known yet (the first measurement). */
  cpu: number | null
  mem: number
}

export interface ServerLoad {
  sample: LoadSample
  history: LoadPoint[]
}

export function parseInterval(text: string | null): number {
  return text !== null && (MONITOR_INTERVALS as readonly number[]).includes(Number(text)) && text.trim() !== '' ? Number(text) : DEFAULT_INTERVAL
}

export function percent(used: number, total: number): number {
  return total > 0 ? Math.min(100, Math.max(0, (100 * used) / total)) : 0
}

/** As `df` counts it: of what ordinary users can fill. */
export const diskPercent = (d: LoadDisk) => percent(d.used, d.used + d.avail)
export const memPercent = (s: LoadSample) => percent(s.memUsed, s.memTotal)

/** The disk nearest to being full, or null. */
export function fullestDisk(s: LoadSample): LoadDisk | null {
  return s.disks.reduce<LoadDisk | null>((best, d) => (!best || diskPercent(d) > diskPercent(best) ? d : best), null)
}

/** Appends a measurement; the oldest ones drop out. */
export function withSample(prev: ServerLoad | undefined, sample: LoadSample): ServerLoad {
  return { sample, history: [...(prev?.history ?? []), { cpu: sample.cpu, mem: memPercent(sample) }].slice(-HISTORY) }
}

/** What the colour of a bar tells. */
export function level(p: number): 'ok' | 'high' | 'full' {
  return p >= 90 ? 'full' : p >= 75 ? 'high' : 'ok'
}

/**
 * The points of an SVG polyline, 0-100 % on the full height. The newest value is at the right edge and the
 * scale of time is fixed, so a chart grows from the right instead of stretching. Unknown values are left out.
 */
export function sparkline(values: ReadonlyArray<number | null>, width: number, height: number, slots = HISTORY): string {
  const step = width / (slots - 1)
  const from = values.length - slots
  return values
    .map((v, i) => (v === null || i < from ? '' : `${round(width - (values.length - 1 - i) * step)},${round(height - (Math.min(100, Math.max(0, v)) / 100) * height)}`))
    .filter(Boolean)
    .join(' ')
}

const round = (n: number) => Math.round(n * 10) / 10

/** The two largest parts of an uptime. */
export function uptimeParts(seconds: number): { d: number; h: number; m: number } {
  const m = Math.floor(Math.max(0, seconds) / 60)
  return { d: Math.floor(m / 1440), h: Math.floor((m % 1440) / 60), m: m % 60 }
}
