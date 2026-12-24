import { reactive } from 'vue'
import { api, onEvent } from '../api'
import { t } from '../i18n'
import { tunnelEnds } from '../models/tunnelModel'
import type { TunnelDTO, TunnelState, TunnelStateEvent } from '../types'
import { tabs } from './sessions/state'
import { useServers } from './useServers'
import { pushToast, safe } from './useToasts'

/** Server id -> its tunnels that are not off, as Go reported them last. */
const running = reactive(new Map<string, TunnelState[]>())

const rulesOf = (serverId: string): TunnelDTO[] => useServers().servers.value.find((s) => s.id === serverId)?.tunnels ?? []

export const tunnelTitle = (d: TunnelDTO) => d.name || tunnelEnds(d).listen

function handle(ev: TunnelStateEvent) {
  const before = running.get(ev.server) ?? []
  running.set(ev.server, ev.tunnels)
  // Every window hears of it; the ones that show the server say so when a tunnel could not start.
  if (!tabs.value.some((tab) => tab.panes.some((p) => p.server.id === ev.server))) return
  for (const x of ev.tunnels) {
    if (x.state !== 'failed' || before.some((b) => b.id === x.id && b.state === 'failed')) continue
    const rule = rulesOf(ev.server).find((r) => r.id === x.id)
    pushToast(t('tunnels.failed', { name: rule ? tunnelTitle(rule) : t('tunnels.unnamed'), reason: x.error }))
  }
}

/** Subscribes to `tunnel:state`; returns the function that unsubscribes. */
function listen(): () => void {
  return onEvent('tunnel:state', handle)
}

/** Asks for the current states: this window may have been opened after the tunnels were started. */
async function refresh(serverId: string) {
  const got = await safe(() => api.tunnelStates(serverId), '', { quiet: true })
  if (got) running.set(serverId, got)
}

async function toggle(serverId: string, id: string, on: boolean) {
  await safe(() => api.switchTunnel(serverId, id, on))
}

const statesOf = (serverId: string): TunnelState[] => running.get(serverId) ?? []

/** The saved tunnels of a server with what they do right now. */
function tunnelsOf(serverId: string): Array<{ rule: TunnelDTO; state: TunnelState }> {
  const states = statesOf(serverId)
  return rulesOf(serverId).map((rule) => ({ rule, state: states.find((s) => s.id === rule.id) ?? { id: rule.id, state: 'off', error: '' } }))
}

/** Port forwarding of the servers in use. Shared state. */
export function useTunnels() {
  return { listen, refresh, toggle, statesOf, tunnelsOf }
}
