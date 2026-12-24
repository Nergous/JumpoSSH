import { isMainWindow } from './windowRole'

// Every window receives every Go event. Events about a session (transfers, edits, questions) belong to the window that
// shows it. A program with one window keeps showing everything, so nothing changes for it; once a tab has been moved
// out (or in a window that was opened for a tab) each window keeps to its own sessions.
let several = !isMainWindow
let owns: (sid: string) => boolean = () => true

/** Called by the sessions module: how to tell whether a session is shown in this window. */
export function setSessionOwner(fn: (sid: string) => boolean) {
  owns = fn
}

/** A second window exists from now on. */
export function markSeveralWindows() {
  several = true
}

/** Whether this window should react to an event about the session. */
export function isMine(sid: string): boolean {
  return !several || owns(sid)
}
