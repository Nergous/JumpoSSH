<script setup lang="ts">
// The map of all connections, of this window and of the others: lines from this computer over the jump
// hosts to the servers. Dots run along a line while its terminal receives something. A click on a server
// goes to its pane.
import { computed, onBeforeUnmount, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { onEvent } from '../../api'
import { useNow } from '../../composables/useNow'
import { useLatency, useRoutes } from '../../composables/useRoutes'
import { useServers } from '../../composables/useServers'
import { useSessions } from '../../composables/useSessions'
import { buildMap, mapSize, statusOfTrace, type MapNode, type MapSession } from '../../models/connectionMap'
import { formatMs } from '../../models/routeModel'
import ModalPanel from '../ui/ModalPanel.vue'

const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const { traces } = useRoutes()
const { servers } = useServers()
const { tabs, findSession, activate, focusPane } = useSessions()

const COL = 210
const ROW = 66
const NODE_W = 146
const NODE_H = 46
/** A line counts as busy this long after its last output. */
const BUSY_MS = 1500

const sessions = computed<MapSession[]>(() => {
  void tabs.value.length // a pane may have come from another window: look again whose session it is
  return [...traces.values()].map((trace) => {
    const pane = findSession(trace.id)?.pane
    const target = trace.hops[trace.hops.length - 1]
    return {
      trace,
      status: pane?.status ?? statusOfTrace(trace.hops),
      name: pane?.server.name ?? servers.value.find((s) => s.id === trace.server)?.name ?? target?.host ?? '',
    }
  })
})
const nodes = computed(() => buildMap(sessions.value))
const byId = computed(() => new Map(nodes.value.map((n) => [n.id, n])))
const size = computed(() => mapSize(nodes.value))
const links = computed(() => nodes.value.filter((n) => n.parent !== null).map((n) => ({ node: n, d: path(byId.value.get(n.parent!)!, n) })))
const box = computed(() => ({ w: size.value.cols * COL - (COL - NODE_W), h: size.value.rows * ROW }))

const x = (n: MapNode) => n.col * COL
const y = (n: MapNode) => n.row * ROW + (ROW - NODE_H) / 2
function path(from: MapNode, to: MapNode): string {
  const [x1, y1, x2, y2] = [x(from) + NODE_W, y(from) + NODE_H / 2, x(to), y(to) + NODE_H / 2]
  const mid = (x1 + x2) / 2
  return `M${x1} ${y1}C${mid} ${y1} ${mid} ${y2} ${x2} ${y2}`
}

// --- traffic: only watched while the map is open
const lastData = new Map<string, number>()
const now = useNow()
const busy = (n: MapNode) => n.sids.some((sid) => now.value - (lastData.get(sid) ?? 0) < BUSY_MS)
let off = () => {}
onMounted(() => (off = onEvent('term:data', (m) => void lastData.set(m.id, Date.now()))))
onBeforeUnmount(() => off())
useLatency(() => sessions.value.filter((s) => s.status === 'connected').map((s) => s.trace.id))

const label = (n: MapNode) => (n.kind === 'here' ? t('routes.here') : n.label)
const mine = (n: MapNode) => n.kind === 'server' && findSession(n.sids[0]!) !== null
function describe(n: MapNode): string {
  const parts = [label(n), n.address, t(`routes.state.${n.state}`)]
  if (n.ms !== null) parts.push(t('routes.ms', { n: formatMs(n.ms) }))
  if (n.kind === 'jump') parts.push(t('routes.shared', { n: n.sids.length }))
  if (n.kind === 'server' && !mine(n)) parts.push(t('routes.otherWindow'))
  return parts.filter(Boolean).join(', ')
}

function show(n: MapNode) {
  const found = findSession(n.sids[0]!)
  if (!found) return
  activate(found.tab)
  focusPane(found.tab, found.pane)
  emit('close')
}
</script>

<template>
  <ModalPanel name="map" :title="t('routes.map')" @close="emit('close')">
    <p v-if="sessions.length === 0" class="empty">{{ t('routes.mapEmpty') }}</p>
    <div v-else class="scroll">
      <div class="map" :style="{ width: `${box.w}px`, height: `${box.h}px` }">
        <svg :width="box.w" :height="box.h" aria-hidden="true">
          <g v-for="l in links" :key="l.node.id" :class="[l.node.state, { busy: busy(l.node) }]">
            <path class="wire" :d="l.d" />
            <path v-if="l.node.state === 'connected'" class="flow" :d="l.d" />
          </g>
        </svg>
        <ul>
          <li v-for="n in nodes" :key="n.id" :style="{ left: `${x(n)}px`, top: `${y(n)}px`, width: `${NODE_W}px`, height: `${NODE_H}px` }">
            <component :is="mine(n) ? 'button' : 'div'" class="node" :class="[n.kind, n.state]" :type="mine(n) ? 'button' : undefined" :title="describe(n)" @click="mine(n) && show(n)">
              <span class="name"><span class="lamp" aria-hidden="true" />{{ label(n) }}</span>
              <span v-if="n.kind !== 'here'" class="sub">{{ n.state === 'connected' && n.ms !== null ? t('routes.ms', { n: formatMs(n.ms) }) : t(`routes.state.${n.state}`) }}<template v-if="n.kind === 'jump' && n.sids.length > 1"> · {{ t('routes.shared', { n: n.sids.length }) }}</template><template v-if="n.kind === 'server' && !mine(n)"> · {{ t('routes.otherWindow') }}</template></span>
            </component>
          </li>
        </ul>
      </div>
    </div>
    <p v-if="sessions.length" class="hint">{{ t('routes.mapHint') }}</p>
  </ModalPanel>
</template>

<style scoped>
.scroll { max-height: var(--modal-h, 62vh); overflow: auto; }
.map { position: relative; margin: 0 auto; }
svg { position: absolute; inset: 0; }
path { fill: none; stroke: var(--line); stroke-width: 2; }
.connected .wire { stroke: var(--ok); opacity: .55; }
.connecting .wire { stroke: var(--warn); stroke-dasharray: 2 6; }
.failed .wire, .lost .wire { stroke: var(--err); stroke-dasharray: 8 6; }
.waiting .wire { stroke-dasharray: 2 6; }
.flow { stroke: var(--ok); stroke-width: 4; stroke-linecap: round; stroke-dasharray: 1 17; opacity: 0; transition: opacity .3s; }
.busy .flow { opacity: 1; animation: flow .7s linear infinite; }
@keyframes flow { to { stroke-dashoffset: -18; } }
ul { margin: 0; padding: 0; list-style: none; }
li { position: absolute; }
.node {
  display: grid; align-content: center; gap: 1px; width: 100%; height: 100%; padding: 4px 10px; text-align: left;
  background: var(--panel-2); border: 1px solid var(--line); border-radius: var(--r-md); color: var(--text); font: inherit; font-size: 12px;
}
button.node { cursor: pointer; }
button.node:hover { border-color: var(--accent); }
.node.failed, .node.lost { border-color: var(--err); }
.name { overflow: hidden; font-weight: 500; text-overflow: ellipsis; white-space: nowrap; }
.sub { overflow: hidden; color: var(--muted); font-size: 11px; text-overflow: ellipsis; white-space: nowrap; }
.lamp { display: inline-block; width: 8px; height: 8px; margin-right: 6px; background: var(--line); border-radius: 50%; }
.connected .lamp { background: var(--ok); }
.here .lamp { background: var(--accent); }
.connecting .lamp { background: var(--warn); }
.failed .lamp, .lost .lamp { background: var(--err); }
.empty, .hint { margin: 10px 0 0; color: var(--muted); font-size: 12px; }
/* Without motion a busy line is simply thicker. */
@media (prefers-reduced-motion: reduce) { .busy .flow { animation: none; stroke-dasharray: none; } }
</style>
