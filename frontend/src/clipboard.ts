// The Wails clipboard works the same in WebView2 and WebKitGTK; navigator.clipboard is the fallback
// (for example when the page runs in a plain browser).

/** Puts text on the clipboard; false when the clipboard denied it. */
export async function writeClipboard(text: string): Promise<boolean> {
  try {
    if (window.runtime?.ClipboardSetText) await window.runtime.ClipboardSetText(text)
    else await navigator.clipboard.writeText(text)
    return true
  } catch {
    return false
  }
}

/** Text of the clipboard, "" when empty or denied. */
export async function readClipboard(): Promise<string> {
  try {
    if (window.runtime?.ClipboardGetText) return await window.runtime.ClipboardGetText()
    return await navigator.clipboard.readText()
  } catch {
    return ''
  }
}
