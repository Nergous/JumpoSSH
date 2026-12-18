import { ref } from 'vue'
import { api, errorText, onEvent } from '../api'
import type { UpdateInfo, UpdateProgressEvent } from '../types'
import { installStep } from '../updateModel'

const info = ref<UpdateInfo | null>(null)
/** The user saw the "connections are open" warning and may now confirm. */
const confirming = ref(false)
const progress = ref<UpdateProgressEvent | null>(null)
const dialogOpen = ref(false)
const checking = ref(false)
const checkError = ref('')

/** Program updates: found in the background at startup or checked by hand in Settings. */
export function useUpdates() {
  function listen(): () => void {
    const offs = [
      onEvent('update:available', (u) => {
        info.value = u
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

  const open = () => {
    dialogOpen.value = true
  }
  const close = () => {
    dialogOpen.value = false
    confirming.value = false
    if (progress.value?.state === 'error') progress.value = null
  }

  return { info, progress, dialogOpen, checking, checkError, confirming, listen, check, install, open, close }
}