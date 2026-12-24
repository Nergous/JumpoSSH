import { ref } from 'vue'
import { api } from '../../api'
import { joinPath, nameProblem, uniqueName } from '../../models/sftpUtils'
import type { SftpEntry } from '../../types'
import type { SftpCore } from './core'
import type { Selection } from './selection'

/** Inline rename and "new folder" of the file list. */
export function createSftpEdits(core: SftpCore, selection: Selection) {
  const { sid, t } = core
  const renaming = ref<{ path: string; text: string } | null>(null)
  const creating = ref<{ text: string } | null>(null)
  const editError = ref('')

  function problemText(name: string, ignore = ''): string {
    const problem = nameProblem(name)
    if (problem === 'empty') return t('sftp.errors.nameEmpty')
    if (problem === 'invalid') return t('sftp.errors.nameInvalid')
    if (core.entries.value.some((e) => e.name === name && e.path !== ignore)) return t('sftp.errors.nameExists', { name })
    return ''
  }

  function cancelEdit() {
    renaming.value = null
    creating.value = null
    editError.value = ''
  }

  function startRename(entry?: SftpEntry) {
    const target = entry ?? selection.targets()[0]
    if (!target) return
    creating.value = null
    editError.value = ''
    renaming.value = { path: target.path, text: target.name }
  }

  /** Reloads after a change and selects the entry it created or renamed. */
  async function finishChange(path: string) {
    if ((await core.refresh(true)) && core.entries.value.some((e) => e.path === path)) selection.selectOnly(path)
  }

  async function commitRenameTo(entry: SftpEntry, to: string) {
    try {
      await api.sftpRename(sid, entry.path, to)
    } catch (e) {
      core.fail(e, () => commitRenameTo(entry, to))
      return
    }
    await finishChange(to)
  }

  async function commitRename(): Promise<void> {
    const edit = renaming.value
    if (!edit) return
    const entry = core.entries.value.find((e) => e.path === edit.path)
    const name = edit.text.trim()
    if (!entry || name === entry.name) return cancelEdit()
    const problem = problemText(name, entry.path)
    if (problem) {
      editError.value = problem
      return
    }
    renaming.value = null
    editError.value = ''
    await commitRenameTo(entry, joinPath(core.path.value, name))
  }

  function startMkdir() {
    renaming.value = null
    editError.value = ''
    creating.value = { text: uniqueName(t('sftp.newFolderName'), core.entries.value.map((e) => e.name)) }
  }

  async function mkdirAt(target: string) {
    try {
      await api.sftpMkdir(sid, target)
    } catch (e) {
      core.fail(e, () => mkdirAt(target))
      return
    }
    await finishChange(target)
  }

  async function commitMkdir(): Promise<void> {
    const edit = creating.value
    if (!edit) return
    const name = edit.text.trim()
    const problem = problemText(name)
    if (problem) {
      editError.value = problem
      return
    }
    const target = joinPath(core.path.value, name)
    creating.value = null
    editError.value = ''
    await mkdirAt(target)
  }

  return { renaming, creating, editError, startRename, cancelEdit, commitRename, startMkdir, commitMkdir }
}
