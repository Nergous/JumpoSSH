// Saved commands (snippets): their variables, what to warn about, and the characters a terminal gets.
// Pure functions; the state is in composables/useSnippets.ts.
import type { ServerView, Snippet } from '../types'

/**
 * `{{service}}`. The name starts with a letter and holds no spaces, so `{{.Names}}` and `{{json .}}` of Go
 * templates (docker, kubectl) are left alone; `\{{end}}` writes a `{{end}}` that is not a variable.
 */
const VARIABLE = /(\\?)\{\{([\p{L}_][\p{L}\p{N}_-]*)\}\}/gu

export const BUILTINS: readonly string[] = ['host', 'user', 'date']
export type Values = Record<string, string>

const two = (n: number) => String(n).padStart(2, '0')

/** The values the program knows itself: the login of the pane that gets the text and today's date (local). */
export function builtinValues(server: Pick<ServerView, 'host' | 'user'>, now: Date): Values {
  return { host: server.host, user: server.user, date: `${now.getFullYear()}-${two(now.getMonth() + 1)}-${two(now.getDate())}` }
}

/** Everything a snippet types or looks for: its text, or the texts of its steps one per line. */
export function textOf(s: Pick<Snippet, 'text' | 'steps'>): string {
  return s.steps.length ? s.steps.filter((x) => x.kind !== 'wait').map((x) => x.text).join('\n') : s.text
}

/** The variables the user has to fill in, each once, in the order they appear. */
export function variablesOf(text: string): string[] {
  const names = [...text.matchAll(VARIABLE)].filter((m) => !m[1]).map((m) => m[2]!)
  return [...new Set(names)].filter((n) => !BUILTINS.includes(n))
}

/** Puts the values in. One pass: a value that looks like a variable is not expanded again. */
export function expand(text: string, values: Values): string {
  return text.replace(VARIABLE, (all: string, escaped: string, name: string) => {
    if (escaped) return all.slice(1)
    return Object.prototype.hasOwnProperty.call(values, name) ? values[name]! : all
  })
}

/** A value is one line of plain text: a line break in it would be an Enter nobody pressed. Empty is refused too. */
export function badValue(value: string): boolean {
  return value === '' || /[\x00-\x1f\x7f-\x9f]/.test(value)
}

/** Variables whose value is typed hidden and never remembered. */
export function isSecretName(name: string): boolean {
  return /pass(word|wd|phrase)?|secret|token|api[_-]?key|private[_-]?key|парол|секрет|токен/iu.test(name)
}

/** Commands after which there is no way back, or no server. A hint to look twice, not a protection. */
const DESTRUCTIVE: readonly RegExp[] = [
  /\brm\s+(?:-\S+\s+)*-(?:[a-z]*[rf]|-recursive|-force)/i,
  /\b(?:mkfs(?:\.\w+)?|wipefs|shred|fdisk|parted)\b/,
  /\bdd\b[^\n|;]*\bof=/,
  />\s*\/dev\/(?:sd|nvme|vd|hd|xvd|mapper)/,
  /\b(?:shutdown|reboot|poweroff|halt)\b/,
  /\binit\s+[06]\b/,
  /\bsystemctl\s[^\n|;]*\b(?:stop|disable|mask|kill)\b/,
  /\b(?:kill\s+-(?:9|KILL)|killall|pkill)\b/,
  /\b(?:drop\s+(?:table|database|schema|user)|truncate\s+(?:table\s+)?\w|delete\s+from)\b/i,
  /\bfind\b[^\n|;]*\s-delete\b/,
  /\b(?:docker|podman)\s+(?:\w+\s+)?(?:prune|rm|rmi)\b/,
  /\bkubectl\s[^\n|;]*\b(?:delete|drain)\b/,
  /\b(?:terraform|tofu)\s+(?:destroy|apply)\b/,
  /\bgit\s+(?:reset\s+--hard|clean\s+-\w*f|push\s[^\n|;]*(?:-f\b|--force))/,
  /\b(?:iptables\s+-F|nft\s+flush)\b/,
  /\bch(?:mod|own)\s+(?:-\S+\s+)*-(?:[a-zA-Z]*R|-recursive)/,
  /:\(\)\s*\{/,
]

export function looksDestructive(text: string): boolean {
  return DESTRUCTIVE.some((re) => re.test(text))
}

/** A password or a key written out. A variable, of a snippet or of the shell, in its place is fine. */
const SECRETS: readonly RegExp[] = [
  /-----BEGIN [A-Z ]*PRIVATE KEY-----/,
  /\b(?:Bearer|Basic)\s+[A-Za-z0-9+/._~=-]{12,}/,
  /:\/\/[^\s/:@{}$]+:[^\s/@{}$]+@/, // https://user:password@host
  /(?:pass(?:word|wd|phrase)?|secret|token|api[_-]?key)["']?\s*[=:]\s*["']?(?!["'\s$\\]|\{\{)[^\s"']{4,}/i,
  /--(?:password|passwd|token|secret|api-?key)\s+["']?(?!["'\s$\\-]|\{\{)[^\s"']{4,}/i,
  /\b(?:mysql\w*|mariadb\w*)\s[^\n|;]*-p["']?(?!["'\s$]|\{\{)\S{3,}/,
  /\bsshpass\s+-p\s*["']?(?!["'\s$]|\{\{)\S+/,
]

/** The text seems to hold a password itself. Snippets are kept unencrypted: a variable belongs there instead. */
export function looksLikeSecret(text: string): boolean {
  return SECRETS.some((re) => re.test(text))
}

/** Whether a snippet is offered for a server: one made for certain servers or groups only there. */
export function offeredFor(s: Snippet, server: Pick<ServerView, 'id' | 'group'> | null): boolean {
  if (s.servers.length === 0 && s.groups.length === 0) return true
  return !!server && (s.servers.includes(server.id) || (server.group !== '' && s.groups.includes(server.group)))
}

/** Snippets that have every word of the query in the name, a tag or the text; matches in the name first. */
export function findSnippets(list: readonly Snippet[], query: string): Snippet[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean)
  const hits = list.filter((s) => {
    const hay = `${s.name}\n${s.tags.join('\n')}\n${textOf(s)}`.toLowerCase()
    return words.every((w) => hay.includes(w))
  })
  const rank = (s: Snippet) => (words.every((w) => s.name.toLowerCase().includes(w)) ? 0 : 1)
  return hits.sort((a, b) => rank(a) - rank(b) || a.name.localeCompare(b.name))
}

/**
 * The characters for a terminal. A text of several lines (or with a Tab, which would complete a name) is
 * marked as a paste where the program there asked for it, so that the shell takes it as one piece.
 */
export function encode(text: string, run: boolean, bracketed: boolean): string {
  const keys = text.replace(/\r\n?|\n/g, '\r')
  const body = bracketed && /[\r\t]/.test(keys) ? `\x1b[200~${keys}\x1b[201~` : keys
  return run ? `${body}\r` : body
}

/** "Only put it on the command line" cannot be kept: without paste marks every line but the last one runs. */
export function runsAnyway(text: string, run: boolean, bracketed: boolean): boolean {
  return !run && !bracketed && text.includes('\n')
}
