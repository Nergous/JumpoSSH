import { ref } from 'vue'
import type { ImportResult } from '../types'

/** The outcome of the last export or import, shown in Settings -> Backup after the dialog has closed. */
export const backupNote = ref('')

export function setBackupNote(text: string) {
  backupNote.value = text
}

export function clearBackupNote() {
  backupNote.value = ''
}

type Translate = (key: string, params?: Record<string, unknown>) => string

/** One line (sentences joined by spaces) that tells what an import did. */
export function importSummary(r: ImportResult, t: Translate): string {
  const parts = [t('transfer.result', { added: r.added, skipped: r.skipped })]
  if (r.routesAdded || r.groupsAdded) parts.push(t('transfer.resultMore', { routes: r.routesAdded, groups: r.groupsAdded }))
  if (r.snippetsAdded) parts.push(t('transfer.resultSnippets', { n: r.snippetsAdded }))
  if (r.autoTunnels) parts.push(t('tunnels.imported', { n: r.autoTunnels }))
  if (r.defaultTaken) parts.push(t('transfer.defaultTaken'))
  if (r.backup) parts.push(t('transfer.backupMade', { name: r.backup }))
  return parts.join(' ')
}
