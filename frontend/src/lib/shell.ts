// The only module that talks to the desktop framework (Wails v3). Everything else (api.ts, clipboard.ts,
// termLinks.ts) goes through `shell()`, so the rest of the frontend does not know which framework it
// runs on, and tests and the screenshot demo replace the whole thing with one object.
import { Browser, Call, Clipboard, Events, Window } from '@wailsio/runtime'

export interface Shell {
  /** Calls a method of the Go `App` struct. Rejects with the error the method returned. */
  call(method: string, args: unknown[]): Promise<unknown>
  /** Subscribes to an event emitted by Go; returns the unsubscribe function. */
  on(name: string, handler: (payload: unknown) => void): () => void
  minimise(): void
  toggleMaximise(): void
  isMaximised(): Promise<boolean>
  readClipboard(): Promise<string>
  writeClipboard(text: string): Promise<void>
  openURL(url: string): void
}

/** Full name of the bound type: Go package path + type name (see internal/app, `application.NewService(a)`). */
const SERVICE = 'jumpossh/internal/app.App'

const wails: Shell = {
  call: (method, args) => Call.ByName(`${SERVICE}.${method}`, ...args),
  // Go sends one payload per event; Wails hands it over as `event.data`.
  on: (name, handler) => Events.On(name, (ev) => handler(ev.data)),
  minimise: () => void Window.Minimise(),
  toggleMaximise: () => void Window.ToggleMaximise(),
  isMaximised: () => Window.IsMaximised(),
  readClipboard: () => Clipboard.Text(),
  writeClipboard: (text) => Clipboard.SetText(text),
  openURL: (url) => void Browser.OpenURL(url),
}

declare global {
  interface Window {
    /** A replacement for the desktop framework: the screenshot demo (tools/screenshots/bridge.js) and tests set it. */
    __jumpoShell?: Partial<Shell>
  }
}

/** The shell in use: the override where it is given, the real one otherwise. Resolved on each call. */
export function shell(): Shell {
  return { ...wails, ...window.__jumpoShell }
}
