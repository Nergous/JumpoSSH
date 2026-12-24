import { computed, ref } from 'vue'
import { api, errorText, onEvent } from '../api'
import { isMine } from '../lib/ownership'
import type { PromptEvent } from '../types'

const queue = ref<PromptEvent[]>([])
/** Why the last answer could not be delivered; shown inside the dialog that is still open. */
const error = ref('')
const busy = ref(false)
/** Prompt whose cancel already failed once: a second cancel just closes it. */
let failedCancel = ''

function drop(id: string) {
  const wasCurrent = queue.value[0]?.id === id
  queue.value = queue.value.filter((p) => p.id !== id)
  if (wasCurrent) error.value = ''
}

/** Questions from the SSH layer (password, host key, MFA), shown one at a time in arrival order. */
export function usePrompts() {
  const current = computed(() => queue.value[0] ?? null)

  /** Starts listening to Go events; returns the function that stops it. */
  function listen(): () => void {
    const offs = [
      onEvent('prompt', (p) => isMine(p.sessionId) && queue.value.push(p)),
      onEvent('prompt:close', (id) => drop(id)),
    ]
    return () => offs.forEach((off) => off())
  }

  /**
   * Sends the answer. The dialog stays open (with the error shown) when Go does not accept it, so the
   * user can try again; cancelling twice closes it anyway so a dead prompt can never trap the screen.
   */
  async function answer(ok: boolean, answers: string[] = []) {
    const p = queue.value[0]
    if (!p || busy.value) return
    busy.value = true
    try {
      await api.answerPrompt(p.id, answers, ok)
      error.value = ''
      failedCancel = ''
      drop(p.id)
    } catch (e) {
      if (!ok && failedCancel === p.id) {
        failedCancel = ''
        error.value = ''
        drop(p.id)
      } else {
        if (!ok) failedCancel = p.id
        error.value = errorText(e)
      }
    } finally {
      busy.value = false
    }
  }

  return { current, error, busy, listen, answer }
}
