import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { describeReload, diffLists } from '../models/reloadModel'
import { useServers } from './useServers'
import { pushToast } from './useToasts'

/** The "reload the list" button: re-reads the saved list and always says what happened. Call it in a component's setup. */
export function useListReload() {
  const { t } = useI18n()
  const { servers, groups, routes, error, load } = useServers()
  const reloading = ref(false)

  async function reload() {
    if (reloading.value) return
    reloading.value = true
    const before = { servers: servers.value, groups: groups.value, routes: routes.value } // load() replaces the arrays
    try {
      const ok = await load()
      if (!ok) {
        if (error.value) pushToast(t('extra.reload.failed'))
        return
      }
      const d = diffLists(before, { servers: servers.value, groups: groups.value, routes: routes.value })
      pushToast(describeReload(d, servers.value.length, t), 'info')
    } finally {
      reloading.value = false
    }
  }

  return { reloading, reload }
}
