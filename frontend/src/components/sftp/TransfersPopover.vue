<script setup lang="ts">
// "Transfers": running and finished SFTP transfers of every tab, with cancel, retry and remove.
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTransfers } from '../../composables/useTransfers'
import { formatSize, progressFraction } from '../../models/sftpUtils'
import { isRunning, overallFraction, secondsLeft, type TransferEntry } from '../../models/transferModel'
import SftpIcon from './SftpIcon.vue'

const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const store = useTransfers()

const root = ref<HTMLElement>()

const running = computed(() => store.entries.value.filter(isRunning))
const finished = computed(() => store.entries.value.filter((e) => !isRunning(e)).reverse())
const hasFinished = computed(() => finished.value.length > 0)

function percent(e: TransferEntry): number | null {
  const f = overallFraction(e)
  return f === null ? null : Math.round(f * 100)
}

function itemPercent(e: TransferEntry): number | null {
  const f = progressFraction(e.done, e.total)
  return f === null ? null : Math.round(f * 100)
}

function speedText(e: TransferEntry): string {
  return e.speed > 0 ? `${formatSize(e.speed)}/s` : ''
}

function etaText(e: TransferEntry): string {
  const s = secondsLeft(e)
  if (s === null) return ''
  return s >= 60 ? t('transfers.eta', { time: `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}` }) : t('transfers.etaSeconds', { n: s })
}

function stateText(e: TransferEntry): string {
  return e.state === 'done' ? t('sftp.transfers.done') : e.state === 'error' ? t('sftp.transfers.failed') : t('sftp.transfers.cancelled')
}

function onDocDown(e: MouseEvent) {
  if (root.value && !root.value.contains(e.target as Node)) emit('close')
}

function onKey(e: KeyboardEvent) {
  if (e.key !== 'Escape') return
  e.stopPropagation()
  emit('close')
}

onMounted(() => {
  document.addEventListener('mousedown', onDocDown, true)
  root.value?.querySelector<HTMLElement>('button, [tabindex]')?.focus()
})
onBeforeUnmount(() => document.removeEventListener('mousedown', onDocDown, true))
</script>

<template>
  <div ref="root" class="pop" role="dialog" :aria-label="t('transfers.title')" @keydown="onKey">
    <header>
      <h3>{{ t('transfers.title') }}</h3>
      <button type="button" class="btn small" :disabled="!hasFinished" @click="store.clearFinished()">{{ t('transfers.clearFinished') }}</button>
      <button type="button" class="ib small" :title="t('transfers.close')" :aria-label="t('transfers.close')" @click="emit('close')">
        <SftpIcon name="close" :size="13" />
      </button>
    </header>

    <p v-if="!store.entries.value.length" class="empty">{{ t('transfers.empty') }}</p>
    <ul v-else class="list">
      <li v-for="e in [...running, ...finished]" :key="e.id" class="item" :class="e.state">
        <div class="line">
          <SftpIcon :name="e.kind === 'upload' ? 'upload' : 'download'" :size="14" class="kind" :title="e.kind === 'upload' ? t('transfers.upload') : t('transfers.download')" />
          <span class="name" :title="e.remote || e.name">{{ e.name }}</span>
          <span v-if="e.count > 1" class="meta">{{ t('sftp.transfers.item', { index: e.index, count: e.count }) }}</span>
          <span v-if="isRunning(e)" class="meta">{{ percent(e) === null ? '' : `${percent(e)}%` }}</span>
          <span v-else class="state" :class="e.state">{{ stateText(e) }}</span>
        </div>
        <div v-if="isRunning(e)" class="bar" role="progressbar" aria-valuemin="0" aria-valuemax="100" :aria-valuenow="percent(e) ?? undefined" :aria-label="t('sftp.transfers.progress', { name: e.name, percent: percent(e) ?? 0 })">
          <i :class="{ indeterminate: percent(e) === null }" :style="percent(e) === null ? undefined : { width: `${percent(e)}%` }" />
        </div>
        <div class="line sub">
          <span class="server" :title="e.title">{{ e.title || '—' }}</span>
          <span v-if="isRunning(e)" class="meta">
            <template v-if="itemPercent(e) !== null && e.count > 1">{{ itemPercent(e) }}% · </template>{{ speedText(e) }} {{ etaText(e) }}
          </span>
          <span class="grow" />
          <button v-if="isRunning(e)" type="button" class="btn small" @click="store.cancel(e.id)">{{ t('transfers.cancel') }}</button>
          <button v-if="!isRunning(e) && e.state !== 'done' && store.canRetry(e)" type="button" class="btn small" @click="store.retry(e)">{{ t('transfers.retry') }}</button>
          <button v-if="!isRunning(e)" type="button" class="btn small" @click="store.remove(e.id)">{{ t('transfers.remove') }}</button>
        </div>
        <div v-if="e.state === 'error' && e.error" class="msg" :title="e.error">{{ e.error }}</div>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.pop {
  animation: pop-in .14s var(--ease-out); transform-origin: top right;
  position: absolute; top: calc(100% + 4px); right: 8px; z-index: 6; display: flex; flex-direction: column;
  width: min(460px, 94vw); max-height: min(520px, 70vh); background: var(--panel); border: 1px solid var(--line);
  border-radius: var(--r-lg); box-shadow: var(--shadow); font-size: 13px;
}
header { display: flex; align-items: center; gap: 8px; padding: 10px 10px 8px 14px; border-bottom: 1px solid var(--line); }
h3 { flex: 1; margin: 0; font-size: 14px; }
.small { padding: 3px 10px; font-size: 12px; }
.ib.small { padding: 0; }
.empty { margin: 0; padding: 22px 16px; color: var(--muted); text-align: center; }
.list { margin: 0; padding: 4px 0; overflow-y: auto; list-style: none; }
.item { padding: 8px 14px; border-bottom: 1px solid var(--line); }
.item:last-child { border-bottom: none; }
.line { display: flex; align-items: center; gap: 8px; min-height: 22px; }
.line.sub { margin-top: 4px; color: var(--muted); font-size: 12px; }
.kind { flex: none; color: var(--muted); }
.name { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.meta { flex: none; color: var(--muted); font-size: 12px; font-variant-numeric: tabular-nums; }
.server { min-width: 0; max-width: 40%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.grow { flex: 1; }
.state { flex: none; font-size: 12px; color: var(--muted); }
.state.done { color: var(--ok); }
.state.error { color: var(--err); }
.bar { height: 4px; margin-top: 4px; overflow: hidden; background: var(--panel-2); border-radius: 2px; }
.bar i { display: block; height: 100%; background: var(--accent); border-radius: 2px; transition: width .2s linear; }
.bar i.indeterminate { width: 35%; animation: slide 1.1s ease-in-out infinite; }
@keyframes slide { from { transform: translateX(-100%); } to { transform: translateX(300%); } }
.msg { margin-top: 4px; color: var(--err); font-size: 12px; overflow-wrap: anywhere; max-height: 3.6em; overflow-y: auto; }
@media (prefers-reduced-motion: reduce) { .bar i.indeterminate { animation: none; } }
</style>
