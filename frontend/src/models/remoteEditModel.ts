// Mapping of the `sftp:edit` events (a remote file opened in the system editor) to toasts.
import type { ToastKind } from '../composables/useToasts'
import type { SftpEditEvent } from '../types'

export type Translate = (key: string, params?: Record<string, unknown>) => string

export interface EditToast {
  text: string
  kind: ToastKind
}

/** The message to show for an event, or null when nothing needs saying ("uploading" and a plain stop). */
export function editToast(ev: SftpEditEvent, t: Translate): EditToast | null {
  const name = ev.name || ev.remote
  const message = (ev.message ?? '').trim()
  switch (ev.state) {
    case 'watching':
      return { kind: 'info', text: t('sftp.edit.watching', { name }) }
    case 'uploaded':
      return { kind: 'info', text: t('sftp.edit.uploaded', { name }) }
    case 'conflict':
      return { kind: 'error', text: t('sftp.edit.conflict', { name, message }) }
    case 'error':
      return { kind: 'error', text: t('sftp.edit.error', { name, message }) }
    case 'stopped':
      return message ? { kind: 'info', text: t('sftp.edit.stopped', { name, path: message }) } : null
    default:
      return null
  }
}
