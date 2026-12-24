// When the program announces a found update with a notification card. Kept pure (the storage is passed
// in) so that it can be tested without a browser.

import type { UpdateInfo } from '../types'

/** localStorage key: the version the user dismissed with "Later". */
export const DISMISSED_KEY = 'jumpossh.update.dismissed'

export interface KeyValueStore {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
}

/** The version to announce for `info`, or '' when there is nothing to announce (no update, or the user already said "Later" to this very version). */
export function versionToAnnounce(info: UpdateInfo | null | undefined, dismissed: string | null): string {
  if (!info || !info.available || !info.version) return ''
  return info.version === dismissed ? '' : info.version
}

export function readDismissed(store: KeyValueStore | undefined): string | null {
  try {
    return store?.getItem(DISMISSED_KEY) ?? null
  } catch {
    return null // storage unavailable: the card simply appears again next time
  }
}

export function writeDismissed(store: KeyValueStore | undefined, version: string): void {
  try {
    store?.setItem(DISMISSED_KEY, version)
  } catch {
    /* storage unavailable */
  }
}
