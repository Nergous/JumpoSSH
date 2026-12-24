import { computed, ref } from 'vue'
import { api, errorText, onEvent } from '../api'
import type { UpdateInfo, UpdateProgressEvent } from '../types'
import { installStep } from '../models/updateModel'
import { readDismissed, versionToAnnounce, writeDismissed } from '../models/updateNoticeModel'

const info = ref<UpdateInfo | null>(null)
/** The user saw the "connections are open" warning and may now confirm. */
const confirming = ref(false)
const progress = ref<UpdateProgressEvent | null>(null)
/** An installation runs: it cannot be stopped, so the dialog stays until it fails or the program restarts. */
const installing = computed(() => progress.value !== null && progress.value.state !== 'error')
const dialogOpen = ref(false)
const checking = ref(false)
const checkError = ref('')
/** The version announced by the notification card ('' = no card). Set by the background check only. */
const notice = ref('')

const store = typeof localStorage === 'undefined' ? undefined : localStorage

/** Program updates: found in the background at startup or checked by hand in Settings. */
export function useUpdates() {
  function listen(): () => void {
    const offs = [
      onEvent('update:available', (u) => {
        info.value = u
        notice.value = versionToAnnounce(u, readDismissed(store))
      }),
      onEvent('update:progress', (p) => {
        progress.value = p
      }),
    ]
    return () => offs.forEach((off) => off())
  }

  /** Asks the server now. Resolves to the info (also stored), or null on failure (checkError is set). */
  async function check(): Promise<UpdateInfo | null> {
    checking.value = true
    checkError.value = ''
    try {
      const u = await api.checkUpdate()
      info.value = u
      return u
    } catch (e) {
      checkError.value = errorText(e)
      return null
    } finally {
      checking.value = false
    }
  }

  /**
   * The install button. With open connections the first click only arms the confirmation (the dialog
   * shows a warning and "Install and restart anyway"); the second one installs with force.
   * `live` is the number of connected panes right now.
   */
  async function install(live = 0) {
    if (installing.value) return
    const step = installStep(info.value, live, confirming.value)
    if (step === 'blocked') return
    if (step === 'confirm') {
      confirming.value = true
      return
    }
    progress.value = { state: 'downloading', done: 0, total: 0, message: '' }
    try {
      await api.installUpdate(step === 'force')
    } catch (e) {
      progress.value = { state: 'error', done: 0, total: 0, message: errorText(e) }
    }
  }

  /** Opens the update dialog; the user has now seen the news, so the card does not come back for this version. */
  const open = () => {
    dialogOpen.value = true
    dismissNotice()
  }
  /** "Later": hide the card; it returns only for a newer version. */
  function dismissNotice() {
    if (notice.value) writeDismissed(store, notice.value)
    notice.value = ''
  }
  const close = () => {
    if (installing.value) return
    dialogOpen.value = false
    confirming.value = false
    progress.value = null
  }

  return { info, progress, installing, dialogOpen, checking, checkError, confirming, notice, listen, check, install, open, dismissNotice, close }
}