// The framework clipboard works the same in WebView2 and WebKitGTK; navigator.clipboard is the fallback
// (for example when the page runs in a plain browser).
import { shell } from './shell'

/** Puts text on the clipboard; false when the clipboard denied it. */
export async function writeClipboard(text: string): Promise<boolean> {
  try {
    try {
      await shell().writeClipboard(text)
    } catch {
      await navigator.clipboard.writeText(text)
    }
    return true
  } catch {
    return false
  }
}

/** Text of the clipboard, "" when empty or denied. */
export async function readClipboard(): Promise<string> {
  try {
    try {
      return await shell().readClipboard()
    } catch {
      return await navigator.clipboard.readText()
    }
  } catch {
    return ''
  }
}
