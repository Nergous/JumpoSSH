// The working directory of the shell in a terminal, as the shell reports it with the escape sequence
// OSC 7 (ESC ] 7 ; file://host/path ST), and the way back: the command that takes the shell to a folder.
// What a server sends is not trusted: anything unexpected gives null and the directory stays unknown.

/** Longer than any path a server can open; a report above it is noise. */
const MAX_REPORT = 16 * 1024
const CONTROL = /[\x00-\x1f\x7f-\x9f]/

export interface DirReport {
  /** The host name in the report, lower case; '' when it names none. */
  host: string
  /** An absolute path, decoded. */
  path: string
}

/**
 * Reads the text of an OSC 7 sequence. It is cut by hand, not with `URL`: shells differ in what they
 * escape, and a `#` or `?` left as it is belongs to the name of the folder. A path with control
 * characters is refused, not cleaned: without them it would be the path of another folder.
 */
export function parseDirReport(data: string): DirReport | null {
  if (data.length > MAX_REPORT || !/^file:\/\//i.test(data)) return null
  const rest = data.slice('file://'.length)
  const slash = rest.indexOf('/')
  if (slash < 0) return null
  const host = rest.slice(0, slash).toLowerCase()
  if (host.length > 255 || !/^[a-z0-9._:[\]-]*$/.test(host)) return null
  let path: string
  try {
    path = decodeURIComponent(rest.slice(slash))
  } catch {
    return null
  }
  if (CONTROL.test(path)) return null
  // "/var/log/" and "/var/log" are one folder.
  return { host, path: path.length > 1 ? path.replace(/\/+$/, '') || '/' : path }
}

export interface KnownDir {
  /** The folder of the shell on the server of the connection; null while it is not known. */
  cwd: string | null
  /** The host the first report of this connection named: the server itself. */
  cwdHost: string | null
}

/**
 * What is known after a report. A shell that went on to another machine (`ssh` typed in the terminal)
 * reports that machine's folders, which mean nothing to the file manager of this connection: while the
 * host differs from the first one, the folder counts as unknown.
 */
export function nextDir(known: KnownDir, report: DirReport): KnownDir {
  const cwdHost = known.cwdHost ?? report.host
  return { cwd: report.host === cwdHost ? report.path : null, cwdHost }
}

/** `cd` into a folder, quoted for a POSIX shell; null for a path no shell should be given (control characters). */
export function cdCommand(path: string): string | null {
  if (!path.startsWith('/') || CONTROL.test(path)) return null
  return `cd '${path.replaceAll("'", `'\\''`)}'`
}