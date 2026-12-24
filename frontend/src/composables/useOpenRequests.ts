import { watch } from 'vue'
import { onEvent } from '../api'
import { createOpenRequests } from '../models/openRequests'
import { useServers } from './useServers'
import { useSessions } from './useSessions'

/**
 * Handles `app:connect` {id}: the OS asked to open a saved server. It opens a new tab like a click in
 * the sidebar; requests that arrive before the server list is loaded wait for it.
 */
export function useOpenRequests() {
  const { servers, loaded } = useServers()
  const { openTab } = useSessions()

  const requests = createOpenRequests({
    isLoaded: () => loaded.value,
    find: (id) => servers.value.find((s) => s.id === id),
    open: openTab,
  })

  /** Subscribes to the event; returns the function that unsubscribes. */
  function listen(): () => void {
    const stopWatch = watch(loaded, (ok) => ok && requests.flush())
    try {
      const off = onEvent('app:connect', (m) => requests.request(m?.id))
      return () => {
        off()
        stopWatch()
      }
    } catch (e) {
      stopWatch()
      throw e
    }
  }

  return { listen, request: requests.request }
}
