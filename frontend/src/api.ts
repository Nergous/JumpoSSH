import { t } from './i18n'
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
  TermDataEvent,
  TermStateEvent,
  TransferEvent,
  UpdateInfo,
  UpdateProgressEvent,
} from './types'

/** Methods of the Go `App` struct that Wails binds to window.go.app.App. */
interface AppBinding {
  Servers(): Promise<Overview>
  SetFavorite(id: string, favorite: boolean): Promise<void>
  SetServerGroup(id: string, group: string): Promise<void>
  SetServerTags(id: string, tags: string[]): Promise<void>
  DeleteServer(id: string): Promise<void>
  SaveSettings(settings: SettingsView): Promise<void>
  EditableConfig(): Promise<EditableConfig>
  RevealPassword(id: string): Promise<string>
  SaveConfig(config: EditableConfig): Promise<void>
  OpenConfigDir(): Promise<void>
  Connect(sid: string, serverId: string, rows: number, cols: number, auto: boolean): Promise<void>
  QuickConnect(spec: string): Promise<ServerView>
  ReplaceHostKey(host: string): Promise<void>
  Diagnostics(serverId: string, kind: string, hop: string, message: string): Promise<string>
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
  CheckUpdate(): Promise<UpdateInfo>
  InstallUpdate(force: boolean): Promise<void>
}

interface WailsRuntime {
  EventsOn(name: string, callback: (...data: unknown[]) => void): () => void
  WindowMinimise(): void
  WindowToggleMaximise(): void
  WindowIsMaximised(): Promise<boolean>
  ClipboardGetText(): Promise<string>
  ClipboardSetText(text: string): Promise<boolean>
  OnFileDrop?(callback: (x: number, y: number, paths: string[]) => void, useDropTarget: boolean): void
  OnFileDropOff?(): void
  BrowserOpenURL?(url: string): void
}

declare global {
  interface Window {
    go?: { app?: { App?: AppBinding } }
    runtime?: WailsRuntime
  }
}

// Resolved on every call: the bridge is injected by Wails, not by this bundle.
function binding(): AppBinding {
  const app = window.go?.app?.App
  if (!app) throw new Error(t('errors.noBridge'))
  return app
}

export const api = {
  servers: () => binding().Servers(),
  setFavorite: (id: string, favorite: boolean) => binding().SetFavorite(id, favorite),
  setServerGroup: (id: string, group: string) => binding().SetServerGroup(id, group),
  setServerTags: (id: string, tags: string[]) => binding().SetServerTags(id, tags),
  deleteServer: (id: string) => binding().DeleteServer(id),
  saveSettings: (settings: SettingsView) => binding().SaveSettings(settings),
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
  diagnostics: (serverId: string, kind: string, hop: string, message: string) => binding().Diagnostics(serverId, kind, hop, message),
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
  checkUpdate: () => binding().CheckUpdate(),
  /** `force`: install even though connections are open (they are closed by the restart). */
  installUpdate: (force = false) => binding().InstallUpdate(force),
}

/** Native window controls for the custom title bar (Wails runtime). The close button asks Go first. */
export const windowControls = {
  minimise: () => window.runtime?.WindowMinimise(),
  toggleMaximise: () => window.runtime?.WindowToggleMaximise(),
  isMaximised: async () => (await window.runtime?.WindowIsMaximised()) ?? false,
  close: () => api.requestQuit(),
}

/** A drop listener; returning false means "not mine" and passes the drop to the next older listener. */
export type FileDropHandler = (paths: string[]) => boolean | void

// Wails keeps ONE global OnFileDrop callback and OnFileDropOff removes it for everybody, so the
// listeners live in a stack here: the global callback is installed once, the newest listener gets
// the drop first, and it is removed only when the last listener is gone.
const dropStack: FileDropHandler[] = []
let dropRuntime: WailsRuntime | null = null

function dispatchDrop(paths: string[]) {
  for (let i = dropStack.length - 1; i >= 0; i--) {
    if (dropStack[i]!(paths) !== false) return
  }
}

/** Files dragged from the file manager onto an element with the CSS property `--wails-drop-target: drop`. */
export function onFileDrop(callback: FileDropHandler): () => void {
  const runtime = window.runtime
  if (!runtime?.OnFileDrop) return () => {}
  dropStack.push(callback)
  if (!dropRuntime) {
    dropRuntime = runtime
    runtime.OnFileDrop((_x, _y, paths) => dispatchDrop(paths), true)
  }
  return () => {
    const i = dropStack.indexOf(callback)
    if (i >= 0) dropStack.splice(i, 1)
    if (dropStack.length === 0 && dropRuntime) {
      dropRuntime.OnFileDropOff?.()
      dropRuntime = null
    }
  }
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
  'update:available': UpdateInfo
  'update:progress': UpdateProgressEvent
}

/** Subscribes to a Go event; returns the unsubscribe function. */
export function onEvent<K extends keyof AppEvents>(name: K, handler: (payload: AppEvents[K]) => void): () => void {
  const runtime = window.runtime
  if (!runtime) throw new Error(t('errors.noRuntime'))
  return runtime.EventsOn(name, (payload) => handler(payload as AppEvents[K]))
}

export { errorText } from './utils'
