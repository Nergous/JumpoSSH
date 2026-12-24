import { computed, ref, shallowRef } from 'vue'
import { api, errorText } from '../api'
import { writeClipboard } from '../lib/clipboard'
import { filterHidden, parentDir, resolveInput, sortEntries, type SortDir, type SortKey } from '../models/sftpUtils'
import type { SftpEntry } from '../types'
import { safe } from './useToasts'
import { createSftpEdits } from './sftp/edits'
import type { Pending, SftpCore, Translate } from './sftp/core'
import { createSelection } from './sftp/selection'
import { createSftpTransfers } from './sftp/transfers'

export type { Pending, Translate } from './sftp/core'
export { DISMISS_ERROR_MS, DISMISS_MS } from './sftp/transfers'

const NOTICE_MS = 2000

/**
 * State and actions of one SFTP panel. It rides on the SSH connection of terminal session `sid`.
 * Create it in the panel's setup, call `open()` once mounted and `dispose()` before unmount.
 *
 * The parts live in composables/sftp/: selection (cursor and ranges), edits (rename, new folder)
 * and transfers (upload, download, progress). This file keeps the directory state, navigation and
 * the error banner they share.
 */
export function createSftp(sid: string, t: Translate = (key) => key) {
  const home = ref('')
  const path = ref('')
  const entries = shallowRef<SftpEntry[]>([])
  const loading = ref(false)
  const ready = ref(false)
  const error = ref('')
  const notice = ref('')
  const sortKey = ref<SortKey>('name')
  const sortDir = ref<SortDir>('asc')
  const showHidden = ref(true)
  const pending = ref<Pending | null>(null)

  const historyState = ref({ index: -1, length: 0 })
  let history: string[] = []
  let historyIndex = -1
  let retryAction: (() => Promise<unknown>) | null = null
  let seq = 0
  let disposed = false
  let noticeTimer: ReturnType<typeof setTimeout> | undefined

  const visible = computed(() => sortEntries(filterHidden(entries.value, showHidden.value), sortKey.value, sortDir.value))
  const canBack = computed(() => historyState.value.index > 0)
  const canForward = computed(() => historyState.value.index < historyState.value.length - 1)
  const canUp = computed(() => ready.value && path.value !== '' && path.value !== '/')

  const selection = createSelection(visible)

  // --- errors ----------------------------------------------------------------------------

  function fail(e: unknown, retryWith: (() => Promise<unknown>) | null) {
    error.value = errorText(e)
    retryAction = retryWith
  }

  function dismissError() {
    error.value = ''
    retryAction = null
  }

  function showNotice(text: string) {
    notice.value = text
    clearTimeout(noticeTimer)
    noticeTimer = setTimeout(() => (notice.value = ''), NOTICE_MS)
  }

  // --- navigation ------------------------------------------------------------------------

  function syncHistory() {
    historyState.value = { index: historyIndex, length: history.length }
  }

  function pushHistory(dir: string) {
    if (history[historyIndex] === dir) return
    history = history.slice(0, historyIndex + 1)
    history.push(dir)
    historyIndex = history.length - 1
    syncHistory()
  }

  /** Lists `dir`. 'push' records it in the history; 'none' leaves the history alone. `onFail` replaces the error banner. */
  async function load(dir: string, mode: 'push' | 'none' = 'push', silent = false, onFail?: () => void): Promise<boolean> {
    const mine = ++seq
    if (!silent) loading.value = true
    try {
      const list = await api.sftpList(sid, dir)
      if (disposed || mine !== seq) return false
      const changed = dir !== path.value
      entries.value = list ?? []
      path.value = dir
      if (mode === 'push') pushHistory(dir)
      if (changed) {
        selection.reset()
        edits.cancelEdit()
      } else {
        selection.keepOnly(new Set(entries.value.map((e) => e.path)))
      }
      if (!silent) dismissError()
      return true
    } catch (e) {
      if (disposed || mine !== seq) return false
      if (onFail) onFail()
      else fail(e, () => load(dir, mode, silent))
      return false
    } finally {
      if (mine === seq) loading.value = false
    }
  }

  /** Connects the panel to the session and lists the home directory. */
  async function open(): Promise<void> {
    loading.value = true
    try {
      const info = await api.sftpOpen(sid)
      if (disposed) return
      home.value = info.home || '/'
      ready.value = true
    } catch (e) {
      if (disposed) return
      loading.value = false
      fail(e, open)
      return
    }
    await load(home.value, 'push')
  }

  async function refresh(silent = false): Promise<boolean> {
    if (!ready.value) {
      await open()
      return ready.value
    }
    return load(path.value || home.value, 'none', silent)
  }

  /** Runs the action that failed last (the banner's Retry button). */
  async function retry() {
    const action = retryAction
    dismissError()
    if (action) await action()
    else if (!ready.value) await open()
    else await refresh()
  }

  async function navigate(input: string): Promise<boolean> {
    const target = resolveInput(input, path.value, home.value)
    if (!target) return false
    if (target === path.value) return true
    return load(target)
  }

  /**
   * Shows the folder the terminal is in. The user did not ask for this listing: one that fails (a folder of
   * another user after `sudo`, say) is a passing note, and the panel stays where it is.
   */
  function followTo(dir: string): Promise<boolean> {
    return load(dir, 'push', false, () => showNotice(t('sftp.follow.unreachable')))
  }

  async function goUp(): Promise<void> {
    if (!canUp.value) return
    const from = path.value
    if (await load(parentDir(from))) selection.selectOnly(from)
  }

  async function goHome(): Promise<boolean> {
    return load(home.value || '/')
  }

  async function goTo(delta: -1 | 1): Promise<void> {
    const target = historyIndex + delta
    if (target < 0 || target >= history.length) return
    if (await load(history[target]!, 'none')) {
      historyIndex = target
      syncHistory()
    }
  }
  const goBack = () => goTo(-1)
  const goForward = () => goTo(1)

  async function openEntry(entry: SftpEntry): Promise<void> {
    if (entry.isDir) await load(entry.path)
  }

  function setSort(key: SortKey) {
    if (sortKey.value === key) sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
    else {
      sortKey.value = key
      sortDir.value = 'asc'
    }
  }

  // --- parts -------------------------------------------------------------------------------

  const core: SftpCore = { sid, t, entries, path, ready, pending, fail, refresh, isDisposed: () => disposed }
  const edits = createSftpEdits(core, selection)
  const xfer = createSftpTransfers(core, selection.targets)

  // --- delete / overwrite confirmations --------------------------------------------------

  function requestRemove(list: SftpEntry[] = selection.targets()) {
    if (list.length) pending.value = { kind: 'delete', entries: list }
  }

  function cancelPending() {
    pending.value = null
  }

  async function removeAll(list: SftpEntry[]) {
    let rest = list
    try {
      for (const entry of list) {
        await api.sftpRemove(sid, entry.path)
        rest = rest.filter((e) => e !== entry)
      }
    } catch (e) {
      fail(e, () => removeAll(rest))
    }
    await refresh(true)
  }

  async function confirmPending(): Promise<void> {
    const p = pending.value
    pending.value = null
    if (!p) return
    if (p.kind === 'delete') await removeAll(p.entries)
    else await xfer.startUpload(p.dir, p.paths)
  }

  // --- external editor -------------------------------------------------------------------

  /** Opens a remote file in the system editor; every save is uploaded back (progress: `sftp:edit` events). */
  async function editExternally(entry?: SftpEntry): Promise<boolean> {
    const target = entry ?? selection.targets()[0]
    if (!target || target.isDir) return false
    return (await safe(() => api.sftpEdit(sid, target.path), t('sftp.edit.failed'))) !== undefined
  }

  // --- clipboard -------------------------------------------------------------------------

  async function copyText(text: string): Promise<boolean> {
    const ok = await writeClipboard(text)
    if (ok) showNotice(t('sftp.copied'))
    return ok
  }

  function copyPath(list: SftpEntry[] = selection.targets()): Promise<boolean> {
    return copyText(list.length ? list.map((e) => e.path).join('\n') : path.value)
  }

  function dispose() {
    disposed = true
    seq++
    xfer.dispose()
    clearTimeout(noticeTimer)
  }

  return {
    // state
    home, path, entries, visible, loading, ready, error, notice,
    sortKey, sortDir, showHidden,
    selected: selection.selected, selectedEntries: selection.selectedEntries, cursor: selection.cursor, rowIndex: selection.rowIndex,
    renaming: edits.renaming, creating: edits.creating, editError: edits.editError, pending, transfers: xfer.transfers,
    canBack, canForward, canUp,
    // actions
    open, refresh, retry, dismissError, navigate, followTo, goUp, goHome, goBack, goForward, openEntry,
    setSort, select: selection.select, moveTo: selection.moveTo, moveCursor: selection.moveCursor,
    selectAll: selection.selectAll, clearSelection: selection.clearSelection, targets: selection.targets,
    startRename: edits.startRename, commitRename: edits.commitRename, cancelEdit: edits.cancelEdit,
    startMkdir: edits.startMkdir, commitMkdir: edits.commitMkdir,
    requestRemove, cancelPending, confirmPending,
    download: xfer.download, pickUpload: xfer.pickUpload, upload: xfer.upload,
    cancelTransfer: xfer.cancelTransfer, retryTransfer: xfer.retryTransfer, dismissTransfer: xfer.dismissTransfer,
    editExternally, copyText, copyPath, dispose,
  }
}

export type Sftp = ReturnType<typeof createSftp>
