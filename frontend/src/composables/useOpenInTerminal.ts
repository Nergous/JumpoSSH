import { t } from '../i18n'
import { writeClipboard } from '../lib/clipboard'
import { cdCommand } from '../models/terminalDir'
import type { Pane } from './sessions/state'
import { pushToast } from './useToasts'

/**
 * Types `cd '<folder>'` into a pane and leaves Enter to the user: what stands on the command line is not
 * known here, and a command added to a half-typed one must not run by itself. Goes to this pane only,
 * also while input is broadcast. A full-screen program (an editor, a pager) would take the text for its
 * own commands: there the command is put on the clipboard instead.
 */
export async function openInTerminal(pane: Pane, path: string) {
  const command = cdCommand(path)
  if (!command) {
    pushToast(t('sftp.follow.badPath'))
    return
  }
  if (pane.status !== 'connected' || pane.ended) return
  if (pane.term.buffer.active.type === 'alternate') {
    if (await writeClipboard(command)) pushToast(t('sftp.follow.cdCopied'), 'info')
    return
  }
  pane.input.push(command)
  pane.term.focus()
}