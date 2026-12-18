import { ref } from 'vue'
import { api, onEvent } from '../api'
import { t } from '../i18n'
import { safe } from './useToasts'

/** Number of open sessions when the user tried to close the window; null when no question is pending. */
const pending = ref<number | null>(null)

/** The window asks before closing while sessions are open: Go sends the request, the dialog answers. */
export function useCloseGuard() {
  function listen(): () => void {
    return onEvent('app:close-request', (n) => {
      pending.value = n
    })
  }
  const stay = () => {
    pending.value = null
  }
  const confirm = () => {
    pending.value = null
    void safe(() => api.confirmQuit(), t('closeApp.failed'))
  }
  return { pending, listen, stay, confirm }
}
