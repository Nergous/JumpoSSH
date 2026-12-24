// What the update dialog may do while connections are open.
import type { UpdateInfo } from '../types'

/** Connections that the restart would cut: what Go counted at check time or what is connected now. */
export function openSessions(info: UpdateInfo | null, live = 0): number {
  return Math.max(0, info?.sessions ?? 0, live)
}

/** False when this installation cannot replace itself (deb/rpm): the dialog hides the install button. */
export function installAllowed(info: UpdateInfo | null): boolean {
  return info?.canInstall !== false
}

export type InstallStep =
  /** This installation cannot update itself. */
  | 'blocked'
  /** Connections are open and the user has not agreed yet: show the warning, change the button. */
  | 'confirm'
  /** Nothing is open: install without forcing. */
  | 'install'
  /** Connections are open and the user agreed: install with force. */
  | 'force'

/** What a click on the install button does. */
export function installStep(info: UpdateInfo | null, live: number, confirmed: boolean): InstallStep {
  if (!installAllowed(info)) return 'blocked'
  if (openSessions(info, live) === 0) return 'install'
  return confirmed ? 'force' : 'confirm'
}
