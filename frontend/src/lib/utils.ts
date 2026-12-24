/** Stable hue (0-359) derived from a name, for avatar colours. */
export function hue(name: string): number {
  let h = 0
  for (const ch of name) h = (h * 31 + (ch.codePointAt(0) ?? 0)) % 360
  return h
}

/** Up to two capital letters for an avatar: first letters of two words, or the first two characters. */
export function initials(name: string): string {
  const words = name.split(/[^\p{L}\p{N}]+/u).filter(Boolean)
  const first = words[0] ?? '?'
  const pick = words.length > 1 ? Array.from(first)[0] + Array.from(words[1]!)[0] : Array.from(first).slice(0, 2).join('')
  return pick.toUpperCase()
}

export function base64ToBytes(b64: string): Uint8Array {
  const bin = atob(b64)
  const out = new Uint8Array(bin.length)
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i)
  return out
}

export function newSessionId(): string {
  return crypto.randomUUID?.() ?? `${Date.now()}-${Math.random()}`
}

/** Error text of a rejected Go call, without the "Error: " prefix. */
export function errorText(e: unknown): string {
  return String(e instanceof Error ? e.message : e).replace(/^Error:\s*/, '')
}

/** ANSI colour escapes for text written straight into a terminal. */
export const ANSI = {
  reset: '\x1b[0m',
  red: '\x1b[31m',
  yellow: '\x1b[33m',
  cyan: '\x1b[36m',
  gray: '\x1b[90m',
} as const

export type AnsiColor = Exclude<keyof typeof ANSI, 'reset'>

/** Wraps text in a colour and resets it afterwards. */
export function paint(color: AnsiColor, text: string): string {
  return `${ANSI[color]}${text}${ANSI.reset}`
}
