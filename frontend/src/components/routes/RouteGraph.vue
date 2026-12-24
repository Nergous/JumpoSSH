<script setup lang="ts">
// The way of one connection: this computer, the jump hosts and the server in a row, with the time each leg
// takes and the hop that failed.
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMs, hopAddress, routeLegs } from '../../models/routeModel'
import type { HopTrace, SessionState } from '../../types'

const props = defineProps<{ hops: HopTrace[]; status: SessionState; /** The name of the server in the list. */ name: string }>()
const { t } = useI18n()
const legs = computed(() => routeLegs(props.hops, props.status))
const label = (i: number) => (i === props.hops.length - 1 ? props.name : props.hops[i]!.host)
</script>

<template>
  <ol class="route" :aria-label="t('routes.graph')">
    <li class="node here"><span class="lamp" aria-hidden="true" /><span class="name">{{ t('routes.here') }}</span></li>
    <li v-for="(leg, i) in legs" :key="i" class="leg" :class="leg.state">
      <span class="link"><span v-if="leg.ms !== null" class="ms">{{ t('routes.ms', { n: formatMs(leg.ms) }) }}</span><span class="wire" aria-hidden="true" /></span>
      <span class="node" :title="hopAddress(leg.hop)">
        <span class="lamp" aria-hidden="true" /><span class="name">{{ label(i) }}</span><span class="state">{{ t(`routes.state.${leg.state}`) }}</span>
      </span>
    </li>
  </ol>
</template>

<style scoped>
.route { display: flex; flex-wrap: wrap; align-items: flex-end; margin: 0; padding: 0; list-style: none; font-size: 12px; row-gap: 8px; }
.leg { display: flex; align-items: flex-end; }
.node { display: grid; justify-items: center; gap: 2px; max-width: 150px; }
.name { max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.state { color: var(--muted); font-size: 11px; }
.here::after { content: '\00a0'; font-size: 11px; } /* as tall as the nodes that have a state */
.lamp { width: 10px; height: 10px; background: var(--line); border-radius: 50%; }
.here .lamp { background: var(--accent); }
.link { position: relative; align-self: flex-start; width: 64px; height: 10px; margin: 0 4px; }
.wire { position: absolute; top: 4px; left: 0; right: 0; border-top: 2px dotted var(--line); }
.ms { position: absolute; bottom: 9px; left: 0; right: 0; color: var(--muted); font-size: 11px; font-variant-numeric: tabular-nums; text-align: center; white-space: nowrap; }
.connected .lamp { background: var(--ok); }
.connected .wire { border-top: 2px solid var(--ok); }
.connecting .lamp { background: var(--warn); }
.connecting .wire { border-color: var(--warn); }
.failed .lamp, .lost .lamp { background: var(--err); outline: 3px solid var(--err-bg); }
.failed .wire, .lost .wire { border-top: 2px dashed var(--err); }
.failed .name { font-weight: 600; }
.failed .state { color: var(--text); }
</style>
