import { shell } from './lib/shell'
import { ownWindow } from './lib/windowRole'
import type {
  EditableConfig,
  ImportInfo,
  ImportMode,
  ImportResult,
  Overview,
  PromptEvent,
  SettingsView,
  ServerView,
  SftpEditEvent,
  SftpEntry,
  SftpInfo,
  Snippet,
  TermDataEvent,
  TermStateEvent,
  TransferEvent,
  HopTrace,
  LoadSampleEvent,
  WindowEffect,
  WindowEffectView,
  RouteTrace,
  TunnelState,
  TunnelStateEvent,
  UpdateInfo,
  UpdateProgressEvent,
} from './types'

/** Methods of the Go `App` struct that are callable from the frontend (every exported method; see shell.ts). */
interface AppBinding {
  Servers(): Promise<Overview>
  SetFavorite(id: string, favorite: boolean): Promise<void>
  SetServerGroup(id: string, group: string): Promise<void>
  SetServerTags(id: string, tags: string[]): Promise<void>
  SetServerColor(id: string, color: string): Promise<void>
  SetServerMonitor(id: string, on: boolean): Promise<void>
  PollLoad(serverIds: string[]): Promise<string[]>
  SetTagColor(tag: string, color: string): Promise<void>
  DeleteServer(id: string): Promise<void>
  SaveSettings(settings: SettingsView): Promise<void>
  PickEditor(): Promise<string>
  EditableConfig(): Promise<EditableConfig>
  RevealPassword(id: string): Promise<string>
  SaveConfig(config: EditableConfig): Promise<void>
  OpenConfigDir(): Promise<void>
  Connect(sid: string, serverId: string, rows: number, cols: number, auto: boolean): Promise<void>
  QuickConnect(spec: string): Promise<ServerView>
  ReplaceHostKey(host: string): Promise<void>
  Diagnostics(serverId: string, kind: string, hop: string, message: string, hops: HopTrace[]): Promise<string>
  WindowEffect(): Promise<WindowEffectView>
  SetWindowEffect(effect: string): Promise<void>
  SetWindowDark(window: string, dark: boolean): Promise<void>
  Routes(): Promise<RouteTrace[]>
  MeasureRoutes(sids: string[]): Promise<void>
  Write(sid: string, data: string): Promise<void>
  Resize(sid: string, rows: number, cols: number): Promise<void>
  Ack(sid: string, n: number): Promise<void>
  Close(sid: string): Promise<void>
  AnswerPrompt(id: string, answers: string[], ok: boolean): Promise<void>
  SetLanguage(lang: string): Promise<void>
  RequestQuit(): Promise<void>
  ConfirmQuit(): Promise<void>
  Export(includePasswords: boolean, passphrase: string): Promise<string>
  ImportPick(): Promise<ImportInfo>
  ImportApply(passphrase: string, mode: string): Promise<ImportResult>
  ImportSshConfig(): Promise<ImportInfo>
  SftpOpen(sid: string): Promise<SftpInfo>
  SftpList(sid: string, dir: string): Promise<SftpEntry[]>
  SftpMkdir(sid: string, path: string): Promise<void>
  SftpRename(sid: string, from: string, to: string): Promise<void>
  SftpRemove(sid: string, path: string): Promise<void>
  SftpExists(sid: string, paths: string[]): Promise<string[]>
  SftpPickDownload(name: string, isDir: boolean): Promise<string>
  SftpPickUpload(folder: boolean): Promise<string[]>
  SftpDownload(sid: string, remote: string, localPath: string): Promise<string>
  SftpUpload(sid: string, remoteDir: string, paths: string[]): Promise<string>
  SftpCancel(id: string): Promise<void>
  SftpEdit(sid: string, remote: string): Promise<string>
  SftpEditStop(id: string): Promise<void>
  Snippets(): Promise<Snippet[]>
  SaveSnippet(snippet: Snippet): Promise<Snippet>
  DeleteSnippet(id: string): Promise<void>
  TunnelStates(serverId: string): Promise<TunnelState[]>
  SwitchTunnel(serverId: string, tunnelId: string, on: boolean): Promise<void>
  CheckUpdate(): Promise<UpdateInfo>
  InstallUpdate(force: boolean): Promise<void>
  HoldSessions(sids: string[]): Promise<void>
  ReleaseSessions(sids: string[]): Promise<void>
  DetachTab(payload: string, sids: string[], title: string, at: DropPoint | null): Promise<string>
  TakeDetached(window: string): Promise<string>
  DropTarget(from: string, dx: number, dy: number): Promise<DropPoint>
  AdoptTab(window: string, payload: string): Promise<void>
  CloseWindow(window: string): Promise<void>
}

// Every method of AppBinding becomes a call into Go through the shell. A Proxy keeps this to one place:
// the list of methods is the AppBinding interface above (the contract test checks it against Go).
function binding(): AppBinding {
  return new Proxy({} as AppBinding, {
    get: (_t, method: string) => (...args: unknown[]) => shell().call(method, args),
  })
}

export const api = {
  servers: () => binding().Servers(),
  setFavorite: (id: string, favorite: boolean) => binding().SetFavorite(id, favorite),
  setServerGroup: (id: string, group: string) => binding().SetServerGroup(id, group),
  setServerTags: (id: string, tags: string[]) => binding().SetServerTags(id, tags),
  /** `color` is a name of models/hostColors.ts; "" removes the mark. */
  setServerColor: (id: string, color: string) => binding().SetServerColor(id, color),
  setServerMonitor: (id: string, on: boolean) => binding().SetServerMonitor(id, on),
  /** Measures the load of those of these servers that are connected, and returns them; the figures come as `monitor:sample`. */
  pollLoad: (serverIds: string[]) => binding().PollLoad(serverIds),
  setTagColor: (tag: string, color: string) => binding().SetTagColor(tag, color),
  deleteServer: (id: string) => binding().DeleteServer(id),
  saveSettings: (settings: SettingsView) => binding().SaveSettings(settings),
  pickEditor: () => binding().PickEditor(),
  editableConfig: () => binding().EditableConfig(),
  revealPassword: (id: string) => binding().RevealPassword(id),
  saveConfig: (config: EditableConfig) => binding().SaveConfig(config),
  openConfigDir: () => binding().OpenConfigDir(),
  /** `auto`: the attempt was started by automatic reconnect, so Go never opens a dialog (it fails with kind "interactive"). */
  connect: (sid: string, serverId: string, rows: number, cols: number, auto = false) => binding().Connect(sid, serverId, rows, cols, auto),
  /** "[user@]host[:port]" -> a temporary unsaved server (id starts with "quick:"). */
  quickConnect: (spec: string) => binding().QuickConnect(spec),
  /** Forgets the stored keys of a host whose key changed; the next connect asks again. */
  replaceHostKey: (host: string) => binding().ReplaceHostKey(host),
  /** A plain-text report about a failed connection (no secrets). */
  diagnostics: (serverId: string, kind: string, hop: string, message: string, hops: HopTrace[]) => binding().Diagnostics(serverId, kind, hop, message, hops),
  windowEffect: () => binding().WindowEffect(),
  /** Chooses the effect behind the windows for the next start. */
  setWindowEffect: (effect: WindowEffect) => binding().SetWindowEffect(effect),
  /** The shade of the effect behind a window: that of its colour theme. */
  setWindowDark: (window: string, dark: boolean) => binding().SetWindowDark(window, dark),
  /** The ways of the sessions that run now; changes come as `route:state`. */
  routes: () => binding().Routes(),
  /** Measures the latency to every hop of these sessions over their open connections. */
  measureRoutes: (sids: string[]) => binding().MeasureRoutes(sids),
  write: (sid: string, data: string) => binding().Write(sid, data),
  resize: (sid: string, rows: number, cols: number) => binding().Resize(sid, rows, cols),
  ack: (sid: string, n: number) => binding().Ack(sid, n),
  close: (sid: string) => binding().Close(sid),
  answerPrompt: (id: string, answers: string[], ok: boolean) => binding().AnswerPrompt(id, answers, ok),
  setLanguage: (lang: string) => binding().SetLanguage(lang),
  requestQuit: () => binding().RequestQuit(),
  confirmQuit: () => binding().ConfirmQuit(),
  exportConfig: (includePasswords: boolean, passphrase: string) => binding().Export(includePasswords, passphrase),
  importPick: () => binding().ImportPick(),
  importApply: (passphrase: string, mode: ImportMode) => binding().ImportApply(passphrase, mode),
  /** Opens a file dialog itself and converts ~/.ssh/config into an import bundle; apply it with importApply("", mode). */
  importSshConfig: () => binding().ImportSshConfig(),
  sftpOpen: (sid: string) => binding().SftpOpen(sid),
  sftpList: (sid: string, dir: string) => binding().SftpList(sid, dir),
  sftpMkdir: (sid: string, path: string) => binding().SftpMkdir(sid, path),
  sftpRename: (sid: string, from: string, to: string) => binding().SftpRename(sid, from, to),
  sftpRemove: (sid: string, path: string) => binding().SftpRemove(sid, path),
  /** Which of the remote paths already exist. */
  sftpExists: (sid: string, paths: string[]) => binding().SftpExists(sid, paths),
  /** Opens a save dialog (folder dialog for directories); "" when cancelled. */
  sftpPickDownload: (name: string, isDir: boolean) => binding().SftpPickDownload(name, isDir),
  /** Opens a file (or folder) dialog; empty when cancelled. */
  sftpPickUpload: (folder: boolean) => binding().SftpPickUpload(folder),
  /** Starts a background transfer and returns its ID; progress arrives as `sftp:progress` events. */
  sftpDownload: (sid: string, remote: string, localPath: string) => binding().SftpDownload(sid, remote, localPath),
  sftpUpload: (sid: string, remoteDir: string, paths: string[]) => binding().SftpUpload(sid, remoteDir, paths),
  sftpCancel: (id: string) => binding().SftpCancel(id),
  /** Downloads a remote file, opens it in the system editor and uploads every save; returns the watch id. */
  sftpEdit: (sid: string, remote: string) => binding().SftpEdit(sid, remote),
  sftpEditStop: (id: string) => binding().SftpEditStop(id),
  snippets: () => binding().Snippets(),
  /** Adds (empty id) or replaces a snippet; returns it as stored. */
  saveSnippet: (snippet: Snippet) => binding().SaveSnippet(snippet),
  deleteSnippet: (id: string) => binding().DeleteSnippet(id),
  /** The tunnels of a server that are not off; changes come as `tunnel:state`. */
  tunnelStates: (serverId: string) => binding().TunnelStates(serverId),
  switchTunnel: (serverId: string, tunnelId: string, on: boolean) => binding().SwitchTunnel(serverId, tunnelId, on),
  checkUpdate: () => binding().CheckUpdate(),
  /** `force`: install even though connections are open (they are closed by the restart). */
  installUpdate: (force = false) => binding().InstallUpdate(force),
  /** Keeps the output of the sessions in Go and waits until what was sent has been drawn (a tab is about to move). */
  holdSessions: (sids: string[]) => binding().HoldSessions(sids),
  /** Lets the output of held sessions flow again, to the window that shows them. */
  releaseSessions: (sids: string[]) => binding().ReleaseSessions(sids),
  /** Opens a window for a tab (payload: see tabTransfer.ts), at the point when given; returns the window's name. */
  detachTab: (payload: string, sids: string[], title: string, at: DropPoint | null = null) => binding().DetachTab(payload, sids, title, at),
  /** What a new window was opened for (once); empty when nothing. */
  takeDetached: (window: string) => binding().TakeDetached(window),
  /** Where a tab was let go: the screen point (pointer relative to the corner of window `from`) and the other window there. */
  dropTarget: (from: string, dx: number, dy: number) => binding().DropTarget(from, dx, dy),
  /** Sends a tab to an open window; it receives the "tab:adopt" event. */
  adoptTab: (window: string, payload: string) => binding().AdoptTab(window, payload),
  /** Closes an extra window without asking again. */
  closeWindow: (window: string) => binding().CloseWindow(window),
}

/** Native window controls for the custom title bar (shell). The close button asks Go first. */
export const windowControls = {
  minimise: () => shell().minimise(),
  toggleMaximise: () => shell().toggleMaximise(),
  isMaximised: () => shell().isMaximised(),
  close: () => api.requestQuit(),
}

/** A drop listener; returning false means "not mine" and passes the drop to the next older listener. */
export type FileDropHandler = (paths: string[]) => boolean | void

// Go sends every drop as one "files:dropped" event, so the listeners live in a stack: the newest
// gets the drop first, and the event is subscribed to only while there is a listener.
const dropStack: FileDropHandler[] = []
let dropOff: (() => void) | null = null

function dispatchDrop(paths: string[]) {
  for (let i = dropStack.length - 1; i >= 0; i--) {
    if (dropStack[i]!(paths) !== false) return
  }
}

/** Files dragged from the file manager onto an element with the attribute `data-file-drop-target`. */
export function onFileDrop(callback: FileDropHandler): () => void {
  dropStack.push(callback)
  if (!dropOff) dropOff = shell().on('files:dropped', (p) => {
    const ev = p as FilesDroppedEvent
    if (ev.window && ev.window !== ownWindow) return // dropped on another window
    dispatchDrop(ev.paths ?? [])
  })
  return () => {
    const i = dropStack.indexOf(callback)
    if (i >= 0) dropStack.splice(i, 1)
    if (dropStack.length === 0 && dropOff) {
      dropOff()
      dropOff = null
    }
  }
}

/** A place on the screen and the window (other than the asking one) that is there; window is empty over the desktop. */
export interface DropPoint {
  window: string
  x: number
  y: number
}

/** Files dropped on the window (only those on an element with `data-file-drop-target` arrive). */
export interface FilesDroppedEvent {
  paths: string[]
  /** The id of the element they were dropped on. */
  target: string
  /** The window they were dropped on (every window receives the event). */
  window?: string
}
/** Events emitted by the Go side. */
export interface AppEvents {
  'term:data': TermDataEvent
  'term:state': TermStateEvent
  prompt: PromptEvent
  'prompt:close': string
  /** The window was asked to close while `n` sessions are open. */
  'app:close-request': number
  'sftp:progress': TransferEvent
  'sftp:edit': SftpEditEvent
  /** The OS asked to open a saved server (jumpossh://connect/<server> or a second program start). */
  'app:connect': { id: string }
  'monitor:sample': LoadSampleEvent
  'route:state': RouteTrace
  'tunnel:state': TunnelStateEvent
  'update:available': UpdateInfo
  'update:progress': UpdateProgressEvent
  'files:dropped': FilesDroppedEvent
  /** A tab is handed to a window (the payload is a TabPayload as JSON). */
  'tab:adopt': { window: string; payload: string }
  /** The user tried to close an extra window; its page decides (it asks when connections are open). */
  'window:close-request': { window: string }
}

/** Subscribes to a Go event; returns the unsubscribe function. */
export function onEvent<K extends keyof AppEvents>(name: K, handler: (payload: AppEvents[K]) => void): () => void {
  return shell().on(name, (payload) => handler(payload as AppEvents[K]))
}

export { errorText } from './lib/utils'
