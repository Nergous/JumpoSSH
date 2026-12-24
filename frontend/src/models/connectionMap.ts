// The map of all connections as a tree: this computer, jump hosts, servers. Pure: the traces come from
// composables/useRoutes.ts, components/routes/ConnectionMap.vue draws the result.
import type { HopTrace, RouteTrace, SessionState } from '../types'
import { hopAddress, routeLegs, type RouteLeg } from './routeModel'

export type MapState = RouteLeg['state']

/** A connection to draw: its way, how it is now and what it is called. */
export interface MapSession {
  trace: RouteTrace
  status: SessionState
  name: string
}

export interface MapNode {
  id: string
  kind: 'here' | 'jump' | 'server'
  label: string
  /** user@host:port; '' for this computer. */
  address: string
  state: MapState
  /** The sessions that go through this node; a server node has exactly one. */
  sids: string[]
  /** Milliseconds from the node before; null while unknown. */
  ms: number | null
  parent: string | null
  /** Column (hops from here) and row; rows of the nodes before the last one may be fractions. */
  col: number
  row: number
}

const HERE = 'here'
/** The best state of the connections that share a jump host: it is up when one of them is. */
const RANK: readonly MapState[] = ['connected', 'connecting', 'lost', 'failed', 'waiting']
const better = (a: MapState, b: MapState): MapState => (RANK.indexOf(a) <= RANK.indexOf(b) ? a : b)

/** The state of a session whose pane is in another window: all that is known of it is its trace. */
export function statusOfTrace(hops: readonly HopTrace[]): SessionState {
  if (hops.some((h) => h.state === 'failed')) return 'failed'
  return hops.every((h) => h.state === 'connected') ? 'connected' : 'connecting'
}

/**
 * One node per jump host that is reached the same way (the program shares that connection), one per
 * session for the servers. Servers are put in rows in the order of `sessions`, kept together by jump host;
 * a jump host stands in the middle of what is behind it.
 */
export function buildMap(sessions: readonly MapSession[]): MapNode[] {
  const nodes = new Map<string, MapNode>()
  const children = new Map<string, MapNode[]>()
  const add = (n: MapNode) => {
    nodes.set(n.id, n)
    if (n.parent !== null) children.set(n.parent, [...(children.get(n.parent) ?? []), n])
  }
  add({ id: HERE, kind: 'here', label: '', address: '', state: 'connected', sids: [], ms: null, parent: null, col: 0, row: 0 })
  for (const s of sessions) {
    let parent = HERE
    routeLegs(s.trace.hops, s.status).forEach((leg, i, legs) => {
      const last = i === legs.length - 1
      const address = hopAddress(leg.hop)
      const id = last ? `${parent}>${s.trace.id}` : `${parent}>${address}`
      const known = nodes.get(id)
      if (known) {
        known.sids.push(s.trace.id)
        known.state = better(known.state, leg.state)
        known.ms ??= leg.ms
      } else {
        add({
          id, kind: last ? 'server' : 'jump', label: last ? s.name : leg.hop.host, address, state: leg.state, sids: [s.trace.id], ms: leg.ms, parent, col: i + 1, row: 0,
        })
      }
      parent = id
    })
  }
  let next = 0
  const place = (n: MapNode): number => {
    const below = (children.get(n.id) ?? []).map(place)
    n.row = below.length ? (below[0]! + below[below.length - 1]!) / 2 : next++
    return n.row
  }
  place(nodes.get(HERE)!)
  return [...nodes.values()]
}

/** Columns and rows the map takes. */
export function mapSize(nodes: readonly MapNode[]): { cols: number; rows: number } {
  return { cols: Math.max(...nodes.map((n) => n.col)) + 1, rows: Math.max(1, nodes.filter((n) => !nodes.some((x) => x.parent === n.id)).length) }
}
