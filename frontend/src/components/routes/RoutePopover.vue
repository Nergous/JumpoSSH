<script setup lang="ts">
// The way of the focused pane, with latencies that are measured while the popover is open.
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useLatency, useRoutes } from '../../composables/useRoutes'
import type { Pane } from '../../composables/useSessions'
import { formatMs, totalLatency } from '../../models/routeModel'
import RouteGraph from './RouteGraph.vue'

const props = defineProps<{ pane: Pane }>()
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const { routeOf } = useRoutes()

const root = ref<HTMLElement>()
const trace = computed(() => routeOf(props.pane.sid))
const total = computed(() => (trace.value ? totalLatency(trace.value.hops, props.pane.status) : null))
useLatency(() => (props.pane.sid && props.pane.status === 'connected' ? [props.pane.sid] : []))

function onDocDown(e: MouseEvent) {
  const target = e.target as HTMLElement
  if (root.value && !root.value.contains(target) && !target.closest('[data-route-toggle]')) emit('close')
}
onMounted(() => {
  document.addEventListener('mousedown', onDocDown, true)
  root.value?.focus()
})
onBeforeUnmount(() => document.removeEventListener('mousedown', onDocDown, true))
</script>

<template>
  <div ref="root" class="pop" role="dialog" tabindex="-1" :aria-label="t('routes.of', { name: pane.server.name })" @keydown.esc.stop.prevent="emit('close')">
    <h3>{{ t('routes.of', { name: pane.server.name }) }}</h3>
    <RouteGraph v-if="trace" :hops="trace.hops" :status="pane.status" :name="pane.server.name" />
    <p v-else class="note">{{ t('routes.unknown') }}</p>
    <p v-if="total !== null" class="note">{{ t('routes.total', { n: formatMs(total) }) }}</p>
  </div>
</template>

<style scoped>
.pop {
  animation: pop-in .14s var(--ease-out); transform-origin: top right;
  position: absolute; top: calc(100% + 4px); right: 0; z-index: 6; display: grid; gap: 14px; width: max-content; max-width: min(720px, 90vw); padding: 12px 14px;
  background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-lg); box-shadow: var(--shadow); font-size: 13px;
}
.pop:focus { outline: none; }
h3 { margin: 0; font-size: 14px; }
.note { margin: 0; color: var(--muted); font-size: 12px; }
</style>
