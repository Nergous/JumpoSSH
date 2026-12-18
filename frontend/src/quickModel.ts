// Quick connect: recognising "[user@]host[:port]" in the search box and remembering recent specs.

/** Temporary servers made by QuickConnect have ids starting with this prefix; they are not in the saved list. */
export const QUICK_PREFIX = 'quick:'
export const MAX_RECENT = 8
export const RECENT_KEY = 'jumpossh.recentQuick'

export function isQuickId(id: string): boolean {
  return id.startsWith(QUICK_PREFIX)
}

/** "user@host[:port]" or "host[:port]" (letters, digits, dots, dashes, underscores). */
const SPEC = /^[^\s@]+@[^\s@]+$|^[\w.-]+(:\d+)?$/

/** Does the text look like a connection spec at all? */
export function looksLikeSpec(text: string): boolean {
  return SPEC.test(text.trim())
}

/**
 * Whether the sidebar offers "Connect to <text>". A spec with a login, a port, a dot (a host name or
 * an address) is always offered; a bare word only when no saved server matches it.
 */
export function showQuickRow(text: string, matchCount: number): boolean {
  const q = text.trim()
  if (!looksLikeSpec(q)) return false
  if (/[@:.]/.test(q)) return true
  return matchCount === 0
}

/** Puts a spec first, removes an earlier copy (case-insensitive) and keeps at most `max` entries. */
export function pushRecent(list: readonly string[], spec: string, max = MAX_RECENT): string[] {
  const s = spec.trim()
  if (!s) return list.slice(0, max)
  const key = s.toLowerCase()
  return [s, ...list.filter((x) => x.toLowerCase() !== key)].slice(0, max)
}

/** Reads the saved value defensively: anything but a list of non-empty strings is dropped. */
export function parseRecent(value: unknown, max = MAX_RECENT): string[] {
  if (!Array.isArray(value)) return []
  let out: string[] = []
  for (const x of [...value].reverse()) {
    if (typeof x === 'string' && x.trim()) out = pushRecent(out, x)
  }
  return out.slice(0, max)
}
