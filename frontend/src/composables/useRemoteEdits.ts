import { shallowRef } from 'vue'
import { api, onEvent } from '../api'
import { t } from '../i18n'
import { isMine } from '../lib/ownership'
import { editToast } from '../models/remoteEditModel'
import type { SftpEditEvent } from '../types'
import { pushToast, safe } from './useToasts'

/** Remote files that are open in the system editor and watched for saves (id -> last event). */
const active = shallowRef<ReadonlyMap<string, SftpEditEvent>>(new Map())

function handle(ev: SftpEditEvent) {
  if (!isMine(ev.session)) return // the session is shown by another window
  const next = new Map(active.value)
  if (ev.state === 'stopped') next.delete(ev.id)
  else next.set(ev.id, ev)
  active.value = next
  const toast = editToast(ev, t)
  if (toast) pushToast(toast.text, toast.kind)
}

/** Subscribes to `sftp:edit`; returns the function that unsubscribes. */
function listen(): () => void {
  return onEvent('sftp:edit', handle)
}

/** Stops watching a file (the local copy stays where it is). */
function stop(id: string): Promise<unknown> {
  return safe(() => api.sftpEditStop(id), '', { quiet: true })
}

/** Files opened in an external editor from the file manager; their progress arrives as toasts. */
export function useRemoteEdits() {
  return { active, listen, stop }
}
