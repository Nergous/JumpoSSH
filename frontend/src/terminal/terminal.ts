import { FitAddon } from '@xterm/addon-fit'
import { SearchAddon } from '@xterm/addon-search'
import { SerializeAddon } from '@xterm/addon-serialize'
import { Unicode11Addon } from '@xterm/addon-unicode11'
import { WebLinksAddon } from '@xterm/addon-web-links'
import { WebglAddon } from '@xterm/addon-webgl'
import { Terminal, type ITheme } from '@xterm/xterm'
import { markRaw } from 'vue'
import { readClipboard, writeClipboard } from '../lib/clipboard'
import { activeBindings } from '../composables/useHotkeyBindings'
import { useTerminalSettings } from '../composables/useTerminalSettings'
import { findHotkey, isHotkey } from '../models/hotkeys'
import { trackCursor } from './cursor'
import { openExternal, openLink } from './termLinks'

export interface TerminalHandle {
  term: Terminal
  fit: FitAddon
}

/** Add-ons that are reached from a terminal rather than stored in the pane (see searchAddonOf, setHardwareRendering). */
interface TerminalExtras {
  search: SearchAddon
  serialize: SerializeAddon
  webgl: WebglAddon | null
  /** WebGL failed or was lost once: do not try again for this terminal. */
  webglBroken: boolean
}

const extras = new WeakMap<Terminal, TerminalExtras>()

/** Whether what is behind the terminal shows (see xtermTheme in models/appearance.ts). */
const isTransparent = (theme: ITheme) => /^#[0-9a-f]{6}00$/i.test(theme.background ?? '')

/**
 * Changes the colours of a terminal. xterm wants to know about transparency beforehand, because WebGL draws
 * its letters in another way then (and a little slower, so it is off unless it is needed): the renderer
 * starts anew when that changes.
 */
export function applyTheme(term: Terminal, theme: ITheme) {
  const transparent = isTransparent(theme)
  const restart = term.options.allowTransparency !== transparent && !!extras.get(term)?.webgl
  if (restart) setHardwareRendering(term, false)
  term.options.allowTransparency = transparent
  term.options.theme = theme
  if (restart) setHardwareRendering(term, true)
}

/** Creates an xterm instance. Objects are marked raw so Vue never wraps them in proxies. */
export function createTerminal(theme: ITheme): TerminalHandle {
  const term = new Terminal({
    fontFamily: "'Cascadia Mono', Consolas, 'DejaVu Sans Mono', 'Liberation Mono', Menlo, monospace",
    fontSize: useTerminalSettings().fontSize.value,
    cursorBlink: true,
    scrollback: 10000,
    allowProposedApi: true,
    allowTransparency: isTransparent(theme),
    theme,
  })
  trackCursor(term)
  const fit = new FitAddon()
  term.loadAddon(fit)

  // Wide characters and emoji take the width Unicode 11 gives them, like in the shell's locale tables.
  term.loadAddon(new Unicode11Addon())
  term.unicode.activeVersion = '11'

  // Only Ctrl+click on an http(s) address opens it, in the system browser.
  term.loadAddon(new WebLinksAddon((event, uri) => void openLink(event, uri, openExternal)))

  const search = new SearchAddon()
  term.loadAddon(search)
  const serialize = new SerializeAddon()
  term.loadAddon(serialize)
  extras.set(term, { search: markRaw(search), serialize: markRaw(serialize), webgl: null, webglBroken: false })

  return { term: markRaw(term), fit: markRaw(fit) }
}

/** The screen and scrollback of a terminal as escape sequences that redraw it in another terminal (see tabTransfer.ts). */
export function serializeTerminal(term: Terminal): string {
  return extras.get(term)?.serialize.serialize() ?? ''
}

/** The search add-on of a terminal made by createTerminal. */
export function searchAddonOf(term: Terminal): SearchAddon | undefined {
  return extras.get(term)?.search
}

/**
 * Switches the WebGL renderer of an opened terminal on or off. Browsers allow only about 16 WebGL
 * contexts, so the caller turns it on for visible terminals only. Every failure (no WebGL, a lost
 * context) silently leaves the default renderer.
 */
export function setHardwareRendering(term: Terminal, enabled: boolean) {
  const x = extras.get(term)
  if (!x) return
  if (!enabled) {
    disposeWebgl(x)
    return
  }
  if (x.webgl || x.webglBroken || !term.element) return
  let webgl: WebglAddon | undefined
  try {
    webgl = new WebglAddon()
    webgl.onContextLoss(() => {
      x.webglBroken = true
      disposeWebgl(x)
    })
    term.loadAddon(webgl)
    x.webgl = markRaw(webgl)
  } catch {
    x.webglBroken = true
    try {
      webgl?.dispose()
    } catch {
      /* it never attached */
    }
  }
}

function disposeWebgl(x: TerminalExtras) {
  const webgl = x.webgl
  if (!webgl) return
  x.webgl = null
  try {
    webgl.dispose()
  } catch {
    /* the terminal is gone or the context is already lost */
  }
}

export async function copySelection(term: Terminal) {
  const text = term.getSelection()
  if (text) await writeClipboard(text)
  term.clearSelection()
}

export async function pasteInto(term: Terminal) {
  const text = await readClipboard()
  if (text) term.paste(text)
}

/**
 * Keys the terminal must not handle: the copy and paste shortcuts (Ctrl+Shift+C / Ctrl+Shift+V
 * unless the user changed them), and every other application shortcut (see hotkeys.ts), which is
 * left to the hotkey layer and never sent to the shell. Every other key goes to the terminal.
 */
export function attachTerminalKeys(term: Terminal) {
  term.attachCustomKeyEventHandler((e) => {
    const bindings = activeBindings()
    if (e.type === 'keydown') {
      const id = findHotkey(e, bindings)?.id
      if (id === 'clipboard.copy') {
        void copySelection(term)
        return false
      }
      if (id === 'clipboard.paste') {
        void pasteInto(term)
        return false
      }
    }
    return !isHotkey(e, bindings)
  })
}