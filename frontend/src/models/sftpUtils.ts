import type { SftpEntry } from '../types'

// Pure helpers of the SFTP panel. Remote paths always use "/" (the server is POSIX);
// local paths come from the native file dialogs and may use either separator.

export type SortKey = 'name' | 'size' | 'date'
export type SortDir = 'asc' | 'desc'

export interface Crumb {
  name: string
  path: string
}

/** Collapses repeated slashes and resolves "." and ".." of an absolute remote path. "" stays "". */
export function normalizePath(p: string): string {
  const input = p.trim()
  if (!input) return ''
  const parts: string[] = []
  for (const part of input.split('/')) {
    if (part === '' || part === '.') continue
    if (part === '..') parts.pop()
    else parts.push(part)
  }
  return '/' + parts.join('/')
}

/** Resolves what was typed in the path bar against the current directory and the home directory. */
export function resolveInput(input: string, cwd: string, home: string): string {
  const text = input.trim()
  if (!text) return cwd
  if (text === '~') return home
  if (text.startsWith('~/')) return normalizePath(joinPath(home, text.slice(2)))
  if (text.startsWith('/')) return normalizePath(text)
  return normalizePath(joinPath(cwd, text))
}

export function joinPath(dir: string, name: string): string {
  if (!dir) return name
  if (!name) return dir
  return dir.endsWith('/') ? dir + name : `${dir}/${name}`
}

export function parentDir(p: string): string {
  const path = p.length > 1 ? p.replace(/\/+$/, '') : p
  const i = path.lastIndexOf('/')
  if (i <= 0) return '/'
  return path.slice(0, i)
}

/** Clickable path segments, starting with the root. */
export function breadcrumbs(p: string): Crumb[] {
  const path = normalizePath(p)
  if (!path) return []
  const crumbs: Crumb[] = [{ name: '/', path: '/' }]
  let acc = ''
  for (const part of path.split('/').filter(Boolean)) {
    acc += '/' + part
    crumbs.push({ name: part, path: acc })
  }
  return crumbs
}

/** Last component of a remote or local path (either separator). */
export function baseName(p: string): string {
  const trimmed = p.replace(/[\\/]+$/, '')
  const i = Math.max(trimmed.lastIndexOf('/'), trimmed.lastIndexOf('\\'))
  return i < 0 ? trimmed : trimmed.slice(i + 1)
}

/** Separator of a local path, guessed from the path the native dialog returned. */
export function localSeparator(samplePath: string): '\\' | '/' {
  return samplePath.includes('\\') ? '\\' : '/'
}

export function joinLocal(dir: string, name: string): string {
  const sep = localSeparator(dir)
  return dir.endsWith('/') || dir.endsWith('\\') ? dir + name : dir + sep + name
}

const UNITS = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']

export function formatSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return ''
  if (bytes < 1024) return `${Math.round(bytes)} B`
  let value = bytes
  let unit = 0
  while (value >= 1024 && unit < UNITS.length - 1) {
    value /= 1024
    unit++
  }
  const text = value >= 100 ? value.toFixed(0) : value.toFixed(1)
  return `${text.replace(/\.0$/, '')} ${UNITS[unit]}`
}

const pad = (n: number) => String(n).padStart(2, '0')

/** "2025-03-07 14:05" in local time; "" when the time is unknown. */
export function formatDate(ms: number): string {
  if (!ms || !Number.isFinite(ms)) return ''
  const d = new Date(ms)
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' })

function compareNames(a: string, b: string): number {
  return collator.compare(a, b) || (a < b ? -1 : a > b ? 1 : 0)
}

/** Sorted copy: directories always first, then by the key (size of a directory counts as unknown). */
export function sortEntries(entries: readonly SftpEntry[], key: SortKey, dir: SortDir): SftpEntry[] {
  const sign = dir === 'asc' ? 1 : -1
  return [...entries].sort((a, b) => {
    if (a.isDir !== b.isDir) return a.isDir ? -1 : 1
    if (key === 'name') return sign * compareNames(a.name, b.name)
    const r = key === 'size' ? (a.isDir ? 0 : a.size - b.size) : a.modTime - b.modTime
    return r !== 0 ? sign * r : compareNames(a.name, b.name)
  })
}

export function isHidden(entry: Pick<SftpEntry, 'name'>): boolean {
  return entry.name.startsWith('.')
}

export function filterHidden(entries: readonly SftpEntry[], showHidden: boolean): SftpEntry[] {
  return showHidden ? [...entries] : entries.filter((e) => !isHidden(e))
}

/** Why a file name cannot be used for a new or renamed entry, or "" when it can. */
export function nameProblem(name: string): 'empty' | 'invalid' | '' {
  if (!name.trim()) return 'empty'
  if (name === '.' || name === '..' || /[/\0]/.test(name)) return 'invalid'
  return ''
}

/** `base`, or `base 2`, `base 3`... (before the extension) so it does not collide with `taken`. */
export function uniqueName(base: string, taken: Iterable<string>): string {
  const set = new Set(taken)
  if (!set.has(base)) return base
  const dot = base.lastIndexOf('.')
  const stem = dot > 0 ? base.slice(0, dot) : base
  const ext = dot > 0 ? base.slice(dot) : ''
  for (let i = 2; ; i++) {
    const candidate = `${stem} ${i}${ext}`
    if (!set.has(candidate)) return candidate
  }
}

export interface RowWindow {
  /** First and one-past-last row index to render. */
  start: number
  end: number
  /** Heights (px) of the rows skipped before and after the window. */
  before: number
  after: number
}

/** The rows of a long list that must be in the DOM for a viewport (fixed row height, a few extra rows above and below). */
export function windowRange(total: number, scrollTop: number, viewHeight: number, rowHeight: number, overscan = 8): RowWindow {
  if (total <= 0) return { start: 0, end: 0, before: 0, after: 0 }
  const first = Math.floor(Math.max(0, scrollTop) / rowHeight)
  const visibleRows = Math.ceil(Math.max(0, viewHeight) / rowHeight) + 1
  const start = Math.min(total - 1, Math.max(0, first - overscan))
  const end = Math.min(total, first + visibleRows + overscan)
  return { start, end: Math.max(end, start + 1), before: start * rowHeight, after: (total - Math.max(end, start + 1)) * rowHeight }
}

/** Fraction 0..1 of a transfer, or null when its size is not known. */
export function progressFraction(done: number, total: number): number | null {
  if (!total || total <= 0) return null
  return Math.min(1, Math.max(0, done / total))
}
