import { computed, ref } from 'vue'
import { api } from '../../api'
import { baseName, joinLocal, joinPath } from '../../models/sftpUtils'
import { isRunning, type TransferEntry } from '../../models/transferModel'
import type { SftpEntry } from '../../types'
import { useTransfers } from '../useTransfers'
import type { SftpCore } from './core'

/** Finished transfers disappear from the panel after this long (failures stay longer to be read). */
export const DISMISS_MS = 6000
export const DISMISS_ERROR_MS = 15000
const REFRESH_DELAY_MS = 200

/**
 * Downloads, uploads and the inline progress list of one file panel. The progress itself comes from
 * the global transfer store (useTransfers); this part starts transfers, shows the ones of its own
 * session and refreshes the listing when one finishes.
 */
export function createSftpTransfers(core: SftpCore, targets: () => SftpEntry[]) {
  const { sid } = core
  const store = useTransfers()
  const disposed = ref(false)
  /** Hidden from this panel only (dismissed or already finished before the panel opened); the store keeps the history. */
  const hidden = ref<ReadonlySet<string>>(new Set(store.entries.value.filter((e) => e.session === sid && !isRunning(e)).map((e) => e.id)))
  const dismissTimers = new Map<string, ReturnType<typeof setTimeout>>()
  let refreshTimer: ReturnType<typeof setTimeout> | undefined

  const transfers = computed<TransferEntry[]>(() =>
    disposed.value ? [] : store.entries.value.filter((e) => e.session === sid && !hidden.value.has(e.id)),
  )

  async function download(list: SftpEntry[] = targets()): Promise<void> {
    if (!list.length) return
    try {
      if (list.length === 1) {
        const entry = list[0]!
        const local = await api.sftpPickDownload(entry.name, entry.isDir)
        if (!local) return
        await api.sftpDownload(sid, entry.path, local)
      } else {
        const folder = await api.sftpPickDownload('', true)
        if (!folder) return
        for (const entry of list) await api.sftpDownload(sid, entry.path, joinLocal(folder, entry.name))
      }
    } catch (e) {
      core.fail(e, () => download(list))
    }
  }

  async function pickUpload(folder: boolean): Promise<void> {
    try {
      const paths = await api.sftpPickUpload(folder)
      if (paths?.length) await upload(paths)
    } catch (e) {
      core.fail(e, () => pickUpload(folder))
    }
  }

  /** Sends local paths into the current directory, asking first when some names are taken. */
  async function upload(paths: string[]): Promise<void> {
    const dir = core.path.value
    if (!core.ready.value || !dir || !paths.length) return
    try {
      const taken = await api.sftpExists(sid, paths.map((p) => joinPath(dir, baseName(p))))
      if (taken?.length) {
        core.pending.value = { kind: 'overwrite', dir, paths, existing: taken.map(baseName) }
        return
      }
    } catch (e) {
      core.fail(e, () => upload(paths))
      return
    }
    await startUpload(dir, paths)
  }

  async function startUpload(dir: string, paths: string[]) {
    try {
      const id = await api.sftpUpload(sid, dir, paths)
      // Go reports one item at a time: remember the whole list so a retry can resume where it stopped.
      if (id) store.register(id, { kind: 'upload', remote: dir, paths })
    } catch (e) {
      core.fail(e, () => startUpload(dir, paths))
    }
  }

  const cancelTransfer = (id: string) => store.cancel(id)

  /** Starts a failed or cancelled transfer again; uploads continue from the item that failed. */
  const retryTransfer = (id: string) => {
    const entry = store.entries.value.find((e) => e.id === id)
    return entry ? store.retry(entry) : Promise.resolve()
  }

  function dismissTransfer(id: string) {
    clearTimeout(dismissTimers.get(id))
    dismissTimers.delete(id)
    hidden.value = new Set(hidden.value).add(id)
  }

  function scheduleRefresh() {
    clearTimeout(refreshTimer)
    refreshTimer = setTimeout(() => {
      if (!disposed.value && core.ready.value) void core.refresh(true)
    }, REFRESH_DELAY_MS)
  }

  const stopWatching = store.onUpdate((entry) => {
    if (disposed.value || entry.session !== sid || isRunning(entry)) return
    clearTimeout(dismissTimers.get(entry.id))
    dismissTimers.set(entry.id, setTimeout(() => dismissTransfer(entry.id), entry.state === 'error' ? DISMISS_ERROR_MS : DISMISS_MS))
    scheduleRefresh()
  })

  function dispose() {
    disposed.value = true
    stopWatching()
    clearTimeout(refreshTimer)
    for (const timer of dismissTimers.values()) clearTimeout(timer)
    dismissTimers.clear()
  }

  return { transfers, download, pickUpload, upload, startUpload, cancelTransfer, retryTransfer, dismissTransfer, dispose }
}
