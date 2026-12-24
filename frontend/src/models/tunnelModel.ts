// Port forwarding (tunnels): the rows of the editor and how a tunnel is described. Pure functions; the
// running tunnels are in composables/useTunnels.ts.
import type { TunnelDTO, TunnelState, TunnelType } from '../types'

export const TUNNEL_TYPES: readonly TunnelType[] = ['local', 'remote', 'dynamic']
export const MAX_TUNNELS = 50

/** What Go uses for an empty address (catalog.Tunnel). */
const LOOPBACK = '127.0.0.1'
const LOCALHOST = 'localhost'

/** A tunnel in the editor: ports are text as typed, so that a wrong value can be shown and fixed. */
export interface TunnelRow {
  key: number
  id: string
  name: string
  type: TunnelType
  bindHost: string
  bindPort: string
  host: string
  port: string
  auto: boolean
}

export type TunnelField = 'bindHost' | 'bindPort' | 'host' | 'port'

let rowKey = 0

export function tunnelRow(d: Partial<TunnelDTO> = {}): TunnelRow {
  const port = (n?: number) => (n ? String(n) : '')
  return {
    key: ++rowKey, id: d.id ?? '', name: d.name ?? '', type: d.type ?? 'local', bindHost: d.bindHost ?? '', bindPort: port(d.bindPort),
    host: d.host ?? '', port: port(d.port), auto: d.auto ?? true,
  }
}

function portNumber(text: string): number {
  const s = text.trim()
  return /^\d{1,5}$/.test(s) && Number(s) <= 65535 ? Number(s) : 0
}

export function toTunnelDTO(r: TunnelRow): TunnelDTO {
  const proxy = r.type === 'dynamic'
  return {
    id: r.id, name: r.name.trim(), type: r.type, bindHost: r.bindHost.trim(), bindPort: portNumber(r.bindPort),
    host: proxy ? '' : r.host.trim(), port: proxy ? 0 : portNumber(r.port), auto: r.auto,
  }
}

/** Fields that need attention. Go has the last word; this only points at the obvious. */
export function tunnelIssues(r: TunnelRow): TunnelField[] {
  const out: TunnelField[] = []
  const bind = r.bindHost.trim()
  if (bind !== '' && bind !== LOCALHOST && !/^[\d.]+$/.test(bind) && !bind.includes(':')) out.push('bindHost') // a name cannot be listened on
  if (!portNumber(r.bindPort)) out.push('bindPort')
  if (r.type === 'dynamic') return out
  if (/\s/.test(r.host.trim())) out.push('host')
  if (!portNumber(r.port)) out.push('port')
  return out
}

/** Other computers can use the listening port, not only the one it is on. */
export function isExposed(bindHost: string): boolean {
  const h = bindHost.trim().replace(/^\[|\]$/g, '')
  return h !== '' && h !== LOCALHOST && h !== '::1' && !/^127\./.test(h)
}

const join = (host: string, port: number) => `${host.includes(':') ? `[${host}]` : host}:${port}`

/** The two ends as text. */
export function tunnelEnds(d: Pick<TunnelDTO, 'type' | 'bindHost' | 'bindPort' | 'host' | 'port'>): { listen: string; target: string } {
  return { listen: join(d.bindHost || LOOPBACK, d.bindPort), target: d.type === 'dynamic' ? '' : join(d.host || LOCALHOST, d.port) }
}

/** The state of all tunnels of a server in one word, for the button: the worst of them. */
export function overallState(states: readonly TunnelState[]): TunnelState['state'] {
  for (const s of ['failed', 'starting', 'on'] as const) if (states.some((x) => x.state === s)) return s
  return 'off'
}
