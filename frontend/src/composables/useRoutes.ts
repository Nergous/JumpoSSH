import { onBeforeUnmount, onMounted, reactive } from 'vue'
import { api, onEvent } from '../api'
import type { RouteTrace } from '../types'
import { ownsSession } from './sessions/state'
import { safe } from './useToasts'

/** Pause between two measurements of the latency while somebody looks at it. */
export const MEASURE_MS = 3000

/** Session id -> its way. Sessions of all windows are here; an ended one stays while a pane still shows it. */
const traces = reactive(new Map<string, RouteTrace>())
const ended = new Set<string>()

function prune() {
  for (const sid of ended) {
    if (ownsSession(sid)) continue // the pane shows where it failed
    traces.delete(sid)
    ended.delete(sid)
  }
}

/** Subscribes to the traces; returns the function that unsubscribes. */
function listen(): () => void {
  const over = new Set<string>() // ended while the first answer was on its way
  let answered = false
  const offs = [
    onEvent('route:state', (trace) => {
      prune()
      traces.set(trace.id, trace) // Go sends nothing after the end of a session
    }),
    onEvent('term:state', (ev) => {
      if (ev.state === 'closed' || ev.state === 'lost' || ev.state === 'failed') {
        ended.add(ev.id)
        if (!answered) over.add(ev.id)
      }
      prune()
    }),
  ]
  // This window may be younger than the sessions (a tab that was taken out).
  void safe(() => api.routes(), '', { quiet: true }).then((list) => {
    answered = true
    for (const trace of list ?? []) if (!traces.has(trace.id) && !over.has(trace.id)) traces.set(trace.id, trace)
  })
  return () => offs.forEach((off) => off())
}

/** Measures the latency of these sessions again and again while the calling component is on screen. */
export function useLatency(sids: () => string[]) {
  let timer: ReturnType<typeof setInterval> | undefined
  const measure = () => {
    const ids = document.hidden ? [] : sids()
    if (ids.length) void safe(() => api.measureRoutes(ids), '', { quiet: true })
  }
  onMounted(() => {
    measure()
    timer = setInterval(measure, MEASURE_MS)
  })
  onBeforeUnmount(() => clearInterval(timer))
}

/** The ways of the sessions: jump hosts, their states and latencies. Shared state. */
export function useRoutes() {
  return { traces, listen, routeOf: (sid: string | null | undefined) => (sid ? traces.get(sid) : undefined) }
}
