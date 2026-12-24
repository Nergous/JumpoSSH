// "Open this server" requests from the operating system (jumpossh://connect/<server> or a second
// program start). On a cold start Go may report one before the server list was read, so requests
// wait in a queue until the list is known; then each one opens its server once.
import type { ServerView } from '../types'

export interface OpenRequestDeps {
  /** True once the saved list was read at least once. */
  isLoaded: () => boolean
  find: (id: string) => ServerView | undefined
  open: (server: ServerView) => void
}

export function createOpenRequests(deps: OpenRequestDeps) {
  let queue: string[] = []

  /** Opens the queued servers if the list is known; unknown ids are dropped. Returns how many were opened. */
  function flush(): number {
    if (!deps.isLoaded()) return 0
    const ids = queue
    queue = []
    let opened = 0
    for (const id of ids) {
      const server = deps.find(id)
      if (!server) continue
      deps.open(server)
      opened++
    }
    return opened
  }

  /** A request arrived: opens it now, or keeps it until the list is loaded. */
  function request(id: unknown) {
    if (typeof id !== 'string' || id === '') return
    queue.push(id)
    flush()
  }

  return { request, flush, pending: () => queue.length }
}
