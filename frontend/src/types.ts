// Shapes exchanged with the Go side (config_api.go, sftp_api.go, update_api.go). Field names follow the json tags there.

// --- port forwarding ---------------------------------------------------------------------

/** Listen here and connect from the server; the other way round; a SOCKS5 proxy here. */
export type TunnelType = 'local' | 'remote' | 'dynamic'

/** A forwarded port of a saved server (Go: app.TunnelDTO). */
export interface TunnelDTO {
  /** Unique within the server; '' for a new one. */
  id: string
  name: string
  type: TunnelType
  /** Where it listens; '' = 127.0.0.1. */
  bindHost: string
  bindPort: number
  /** Where it leads, seen from the other end; '' = localhost. Unused by 'dynamic'. */
  host: string
  port: number
  /** Start as soon as the server is connected. */
  auto: boolean
}

/** A tunnel at work (Go: tunnel.Status). */
export interface TunnelState {
  id: string
  state: 'off' | 'starting' | 'on' | 'failed'
  /** Why it failed; for one that is on: why its last connection did not find the target. */
  error: string
}

/** The tunnels of a server that are not off. */
export interface TunnelStateEvent {
  server: string
  tunnels: TunnelState[]
}

// --- the effect behind the windows --------------------------------------------------------

export type WindowEffect = '' | 'mica' | 'acrylic'

/** Go: windowapi.EffectView. */
export interface WindowEffectView {
  supported: boolean
  /** What the windows were created with. */
  active: WindowEffect
  /** What they get at the next start. */
  chosen: WindowEffect
}

// --- the way of a connection -------------------------------------------------------------

export type HopState = 'waiting' | 'connecting' | 'connected' | 'failed'

/** One server on the way of a session (Go: session.HopTrace). */
export interface HopTrace {
  user: string
  host: string
  port: number
  state: HopState
  /** Milliseconds of a round trip from here to this hop; null while unknown. */
  latency: number | null
}

/** The way of a session: its jump hosts and, last, its server (Go: session.Trace). */
export interface RouteTrace {
  id: string
  /** The ID of the server. */
  server: string
  hops: HopTrace[]
}

// --- load of the servers -----------------------------------------------------------------

/** A mounted file system, in bytes (Go: monitor.Disk). */
export interface LoadDisk {
  mount: string
  used: number
  avail: number
}

/** One measurement; sizes in bytes (Go: monitor.Sample). */
export interface LoadSample {
  /** Percent since the measurement before; null for the first one. */
  cpu: number | null
  cores: number
  load: [number, number, number]
  memUsed: number
  memTotal: number
  swapUsed: number
  swapTotal: number
  /** Seconds. */
  uptime: number
  disks: LoadDisk[]
}

export interface LoadSampleEvent {
  server: string
  sample: LoadSample
}

// --- server list (what the sidebar sees; no passwords) ---------------------------------

export interface ServerView {
  id: string
  name: string
  host: string
  user: string
  port: number
  hasPassword: boolean
  /** Group ID or "". */
  group: string
  tags: string[]
  favorite: boolean
  /** Name of the route in use, "" for a direct connection. */
  routeName: string
  /** The colour the server is marked with (its own, its group's or a tag's); "" for none. See models/hostColors.ts. */
  color: string
  /** The server or its group is marked as production. */
  production: boolean
  /** The user does not want its load measured. */
  noMonitor?: boolean
  /** Forwarded ports; absent when there are none. */
  tunnels?: TunnelDTO[]
}

export interface GroupView {
  id: string
  name: string
  /** "" = inherit, "direct" or a route ID. */
  route: string
  color: string
  production: boolean
}

export interface HopView {
  host: string
  user: string
  port: number
}

export interface RouteView {
  id: string
  name: string
  hops: HopView[]
}

export interface SettingsView {
  /** Route ID or "". */
  defaultRoute: string
  autoReconnect: boolean
  updateUrl: string
  /** The built-in address that is used while updateUrl is empty (read-only). */
  defaultUpdateUrl: string
  checkUpdates: boolean
  /** Program that edits remote files ("" = the system's choice for the file type). */
  editor: string
}

export interface Overview {
  dir: string
  error: string
  version: string
  /** Where passwords live: the system credential store or (when there is none) the file. */
  storage: 'system' | 'file'
  /** Why the passwords are in the file: "" (no reason: system store in use), "env" or "unavailable". */
  storageReason: string
  /** Details of the failure when the system credential store is unavailable (shown with storage "file"). */
  storageError: string
  servers: ServerView[]
  groups: GroupView[]
  routes: RouteView[]
  /** Colours of tags: lower-case tag -> colour name. */
  tagColors: Record<string, string>
  settings: SettingsView
}

// --- editor ------------------------------------------------------------------------------

export type AuthMode = '' | 'password' | 'key'
export type PasswordAction = 'keep' | 'set' | 'clear'

/** A login (server or jump host) of the editor. The saved password is never sent: only hasPassword. */
export interface EndpointDTO {
  /** "" for a new row. */
  id: string
  host: string
  user: string
  port: number
  auth: AuthMode
  keyPath: string
  hasPassword: boolean
  password: string
  passwordAction: PasswordAction
}

export interface ServerDTO extends EndpointDTO {
  name: string
  group: string
  tags: string[]
  favorite: boolean
  /** "" = inherit (group, then default), "direct" or a route ID. */
  route: string
  /** The server's own colour; "" = the colour of its group or of a tag. */
  color: string
  production: boolean
  noMonitor: boolean
  tunnels: TunnelDTO[]
}

export interface RouteDTO {
  /** Chosen by the editor for new routes (groups and servers refer to it). */
  id: string
  name: string
  hops: EndpointDTO[]
}

export interface GroupDTO {
  /** Chosen by the editor for new groups. */
  id: string
  name: string
  route: string
  color: string
  production: boolean
}

export interface EditableConfig {
  servers: ServerDTO[]
  groups: GroupDTO[]
  routes: RouteDTO[]
  /** Route ID or "". */
  defaultRoute: string
  /** Colours of tags (lower-case tag -> colour name): the whole set, a tag left out loses its colour. */
  tagColors: Record<string, string>
  /** Version of the stored list this copy was read from; pass it back unchanged in SaveConfig. */
  revision: string
}

// --- export / import -------------------------------------------------------------------

export interface ImportInfo {
  cancelled: boolean
  path: string
  encrypted: boolean
  /** Counts are known only for files that are not encrypted. */
  servers: number
  routes: number
  /** Problems met while converting (ssh config import); a list or just its length. */
  warnings?: string[] | number | null
}

/** A step of a macro (Go: snippetapi.StepDTO). */
export interface MacroStep {
  /** Type the text; wait until it appears in the output, at most `seconds`; do nothing for `seconds`. */
  kind: 'send' | 'expect' | 'wait'
  text: string
  /** Press Enter after the text (`send`). */
  run: boolean
  seconds: number
}

/** A saved command (Go: snippetapi.SnippetDTO). Without servers and groups it is offered everywhere. */
export interface Snippet {
  /** '' for a new one. */
  id: string
  name: string
  text: string
  tags: string[]
  /** Press Enter after the text. */
  run: boolean
  /** Ask before every use. */
  confirm: boolean
  servers: string[]
  groups: string[]
  /** Not empty: a macro; `text` and `run` are then unused. */
  steps: MacroStep[]
}

export interface ImportResult {
  snippetsAdded: number
  /** Tunnels of the new servers that start by themselves. */
  autoTunnels: number
  added: number
  skipped: number
  routesAdded: number
  groupsAdded: number
  defaultTaken: boolean
  servers: number
  routes: number
  /** File name of the automatic backup made before a "replace" import ("" when none). */
  backup?: string
}

export type ImportMode = 'merge' | 'replace'

// --- prompts and sessions ------------------------------------------------------------------

export type PromptKind = 'password' | 'confirm' | 'questions'

export interface PromptQuestion {
  text: string
  echo: boolean
}

export interface PromptEvent {
  id: string
  sessionId: string
  kind: PromptKind
  title: string
  text: string
  questions?: PromptQuestion[]
  /** The text comes from the remote server (keyboard-interactive banner), not from the program. */
  fromServer?: boolean
}

/** `lost` = an established connection died (the program may reconnect by itself). */
export type SessionState = 'connecting' | 'connected' | 'failed' | 'closed' | 'lost'

/** Why a connection attempt failed (only reported with the state "failed"). */
export type FailureKind = 'other' | 'network' | 'timeout' | 'auth' | 'hostkey_changed' | 'hostkey_rejected' | 'interactive'

export interface TermStateEvent {
  id: string
  state: SessionState
  message: string
  /** Only with state "failed". */
  kind?: FailureKind
  /** "user@host:port" of the failing hop, or "". */
  hop?: string
  /** kind "hostkey_changed": the known_hosts name (pass it to replaceHostKey). */
  hostname?: string
  /** kind "hostkey_changed": the NEW key, SHA256:... */
  fingerprint?: string
  /** kind "hostkey_changed": comma-separated SHA256:... of the stored keys. */
  oldFingerprints?: string
  /** kind "hostkey_changed": the known_hosts file. */
  knownHosts?: string
}

/** What the program remembers about the last failed connection attempt of a pane. */
export interface FailureInfo {
  kind: FailureKind
  hop: string
  message: string
  hostname: string
  fingerprint: string
  oldFingerprints: string[]
  knownHosts: string
}

export interface TermDataEvent {
  id: string
  /** base64 of the raw terminal bytes */
  data: string
  /** Number of bytes in `data` after decoding: acknowledge it with api.ack once it is drawn. */
  size: number
}

// --- SFTP ------------------------------------------------------------------------------------

export interface SftpEntry {
  name: string
  /** Full remote path (slash separated). */
  path: string
  size: number
  mode: string
  isDir: boolean
  isLink: boolean
  /** Unix milliseconds. */
  modTime: number
}

export interface SftpInfo {
  home: string
}

export type TransferState = 'running' | 'done' | 'error' | 'cancelled'
export type TransferKind = 'upload' | 'download'

export interface TransferEvent {
  id: string
  /** Terminal session ID the transfer belongs to. */
  session: string
  state: TransferState
  kind?: TransferKind
  /** Download: the remote source. Upload: the remote destination directory. */
  remote?: string
  /** Download: the local destination. Upload: the local source of the item being sent. */
  local?: string
  name: string
  done: number
  total: number
  /** 1-based number of the item being sent, and how many there are. */
  index: number
  count: number
  message: string
}

export type SftpEditState = 'watching' | 'uploading' | 'uploaded' | 'conflict' | 'error' | 'stopped'

/** Progress of a remote file opened in the system editor (`sftp:edit`). */
export interface SftpEditEvent {
  id: string
  /** Terminal session ID. */
  session: string
  name: string
  remote: string
  state: SftpEditState
  message: string
}

// --- updates ---------------------------------------------------------------------------------

export interface UpdateInfo {
  available: boolean
  current: string
  version: string
  notes: string
  /** False when there is no update address (nothing to check). */
  configured: boolean
  /** False when this installation cannot replace itself (for example a deb/rpm package). */
  canInstall: boolean
  /** Open connections when the check ran. */
  sessions: number
}

export interface UpdateProgressEvent {
  state: 'downloading' | 'applying' | 'restarting' | 'error'
  done: number
  total: number
  message: string
}
