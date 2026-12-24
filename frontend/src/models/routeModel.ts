// The way of a connection (this computer, the jump hosts, the server) as the graph shows it. Pure functions;
// the traces come from composables/useRoutes.ts.
import type { HopState, HopTrace, SessionState } from '../types'

export interface RouteLeg {
  hop: HopTrace
  /** What the graph draws: the state of the hop, or 'lost' for a connection that broke. */
  state: HopState | 'lost'
  /** Milliseconds this leg adds to a round trip; null while unknown. */
  ms: number | null
}

/**
 * The legs of a route. Latencies are measured from here to each hop, through the ones before it, so a leg is
 * the difference to the hop before. Two measurements never match exactly: a leg is not less than 0.
 */
export function routeLegs(hops: readonly HopTrace[], status: SessionState): RouteLeg[] {
  const broken = status === 'lost' || status === 'closed'
  return hops.map((hop, i) => {
    const before = i === 0 ? 0 : hops[i - 1]!.latency
    const ms = hop.latency === null || before === null || broken ? null : Math.max(0, hop.latency - before)
    return { hop, state: broken && hop.state === 'connected' ? 'lost' : hop.state, ms }
  })
}

/** The round trip to the server itself, or null. */
export function totalLatency(hops: readonly HopTrace[], status: SessionState): number | null {
  return status === 'connected' ? (hops.at(-1)?.latency ?? null) : null
}

/** "0.4", "12", "250": short, one decimal only where it matters. */
export function formatMs(ms: number): string {
  return ms < 10 ? (Math.round(ms * 10) / 10).toString() : Math.round(ms).toString()
}

export function hopAddress(h: HopTrace): string {
  return `${h.user}@${h.host}:${h.port}`
}
