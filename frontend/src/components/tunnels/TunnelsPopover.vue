<script setup lang="ts">
// The tunnels of the server in the focused pane: what each one does, whether it works, and its switch.
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useServers } from '../../composables/useServers'
import { tunnelTitle, useTunnels } from '../../composables/useTunnels'
import { isMainWindow } from '../../lib/windowRole'
import { isExposed, tunnelEnds } from '../../models/tunnelModel'
import type { ServerView, TunnelDTO } from '../../types'

const props = defineProps<{ server: ServerView; connected: boolean }>()
const emit = defineEmits<{ close: []; edit: [] }>()
const { t } = useI18n()
const { tunnelsOf, refresh, toggle } = useTunnels()
const { servers, load } = useServers()

const root = ref<HTMLElement>()
const rows = computed(() => tunnelsOf(props.server.id))
/** A quick connection is not in the list: it has nowhere to keep tunnels. */
const saved = computed(() => servers.value.some((s) => s.id === props.server.id))

function describe(d: TunnelDTO): string {
  return t(`tunnels.does.${d.type}`, tunnelEnds(d))
}

function onDocDown(e: MouseEvent) {
  const target = e.target as HTMLElement
  if (root.value && !root.value.contains(target) && !target.closest('[data-tunnels-toggle]')) emit('close')
}

watch(() => props.server.id, (id) => void refresh(id), { immediate: true })
onMounted(() => {
  document.addEventListener('mousedown', onDocDown, true)
  root.value?.focus()
  if (!isMainWindow) void load() // the list may have been edited in the main window
})
onBeforeUnmount(() => document.removeEventListener('mousedown', onDocDown, true))
</script>

<template>
  <div ref="root" class="pop" role="dialog" tabindex="-1" :aria-label="t('tunnels.of', { name: server.name })" @keydown.esc.stop.prevent="emit('close')">
    <header>
      <h3>{{ t('tunnels.of', { name: server.name }) }}</h3>
      <button v-if="saved && isMainWindow" type="button" class="btn small" @click="emit('edit')">{{ t('tunnels.edit') }}</button>
    </header>
    <ul v-if="rows.length" class="list">
      <li v-for="{ rule, state } in rows" :key="rule.id">
        <label class="row">
          <input type="checkbox" role="switch" :checked="state.state !== 'off'" :disabled="!connected" @change="toggle(server.id, rule.id, ($event.target as HTMLInputElement).checked)">
          <span class="text">
            <span class="name">{{ tunnelTitle(rule) }}</span>
            <span class="what">{{ describe(rule) }}</span>
          </span>
          <span class="state" :class="[state.state, { warn: state.state === 'on' && state.error }]"><span class="lamp" aria-hidden="true" />{{ t(`tunnels.state.${state.state}`) }}</span>
        </label>
        <p v-if="state.error" class="error" role="status">{{ state.error }}</p>
        <p v-if="isExposed(rule.bindHost)" class="note">{{ rule.type === 'remote' ? t('tunnels.exposedRemote') : t('tunnels.exposed') }}</p>
      </li>
    </ul>
    <p v-else class="note">{{ !saved ? t('tunnels.quick') : isMainWindow ? t('tunnels.empty') : t('tunnels.emptyWindow') }}</p>
    <p v-if="rows.length && !connected" class="note">{{ t('tunnels.offline') }}</p>
  </div>
</template>

<style scoped>
.pop {
  animation: pop-in .14s var(--ease-out); transform-origin: top right;
  position: absolute; top: calc(100% + 4px); right: 0; z-index: 6; display: flex; flex-direction: column; gap: 8px;
  width: min(420px, 94vw); max-height: min(480px, 70vh); padding: 10px;
  background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-lg); box-shadow: var(--shadow); font-size: 13px;
}
.pop:focus { outline: none; }
header { display: flex; align-items: center; gap: 12px; }
h3 { flex: 1; min-width: 0; margin: 0; overflow: hidden; font-size: 14px; text-overflow: ellipsis; white-space: nowrap; }
.btn.small { padding: 2px 10px; font-size: 12px; }
.list { min-height: 0; margin: 0; padding: 0; overflow-y: auto; list-style: none; }
li + li { border-top: 1px solid var(--line); }
.row { display: flex; align-items: center; gap: 10px; padding: 7px 4px; }
.text { flex: 1; min-width: 0; display: flex; flex-direction: column; }
.name { overflow: hidden; font-weight: 500; text-overflow: ellipsis; white-space: nowrap; }
.what { color: var(--muted); font-size: 12px; overflow-wrap: anywhere; }
.state { flex: none; display: flex; align-items: center; gap: 6px; color: var(--muted); font-size: 12px; }
.lamp { width: 8px; height: 8px; border-radius: 50%; background: var(--line); }
.on .lamp { background: var(--ok); }
.starting .lamp, .on.warn .lamp { background: var(--warn); }
.failed .lamp { background: var(--err); }
.error { margin: 0 4px 7px; padding: 5px 8px; background: var(--err-bg); border-radius: var(--r-sm); color: var(--err-fg); font-size: 12px; overflow-wrap: anywhere; }
.note { margin: 0; padding: 2px 4px 6px; color: var(--muted); font-size: 12px; }
</style>
