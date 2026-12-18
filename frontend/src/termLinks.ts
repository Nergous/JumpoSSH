// Links in terminal output: only web addresses open, and only with Ctrl+click so that selecting
// text with the mouse never launches a browser.

/** True for an absolute http:// or https:// address; every other scheme (javascript:, file:, ...) is refused. */
export function isOpenableUrl(text: string): boolean {
  if (!/^https?:\/\//i.test(text)) return false
  try {
    const url = new URL(text)
    return (url.protocol === 'http:' || url.protocol === 'https:') && url.hostname !== ''
  } catch {
    return false
  }
}

/** The parts of a mouse event the check reads. */
export interface ClickLike {
  ctrlKey: boolean
  metaKey: boolean
}

/** Opens `url` through `open` when it is a web address and the click carried Ctrl (or Cmd). Returns whether it opened. */
export function openLink(event: ClickLike, url: string, open: (url: string) => void): boolean {
  if (!(event.ctrlKey || event.metaKey) || !isOpenableUrl(url)) return false
  open(url)
  return true
}

/** Opens a URL in the system browser: the Wails runtime when present, a new window otherwise (plain browser, dev server). */
export function openExternal(url: string): void {
  const runtime = window.runtime
  if (runtime?.BrowserOpenURL) runtime.BrowserOpenURL(url)
  else window.open(url, '_blank', 'noopener,noreferrer')
}
