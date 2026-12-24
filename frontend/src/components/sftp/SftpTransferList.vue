<script setup lang="ts">
// Inline progress of the transfers of one file panel (the full history lives in the Transfers popover).
import { useI18n } from 'vue-i18n'
import { useTransfers } from '../../composables/useTransfers'
import { progressFraction } from '../../models/sftpUtils'
import type { TransferEntry } from '../../models/transferModel'
import SftpIcon from './SftpIcon.vue'

defineProps<{ items: readonly TransferEntry[] }>()
const emit = defineEmits<{ cancel: [id: string]; dismiss: [id: string]; retry: [id: string] }>()
const { t } = useI18n()
const { canRetry } = useTransfers()

function fraction(x: TransferEntry) {
  return progressFraction(x.done, x.total)
}

function percent(x: TransferEntry) {
  const f = fraction(x)
  return f === null ? undefined : Math.round(f * 100)
}
</script>

<template>
  <ul class="transfers" :aria-label="t('sftp.transfers.label')">
    <li v-for="x in items" :key="x.id" class="tr" :class="x.state">
      <div class="tr-line">
        <SftpIcon v-if="x.state === 'done'" name="check" :size="13" class="tr-ico ok" />
        <SftpIcon v-else-if="x.state === 'error'" name="alert" :size="13" class="tr-ico err" />
        <span class="tr-name" :title="x.name">{{ x.name }}</span>
        <span v-if="x.count > 1" class="tr-count">{{ t('sftp.transfers.item', { index: x.index, count: x.count }) }}</span>
        <template v-if="x.state === 'running'">
          <span v-if="percent(x) !== undefined" class="tr-state">{{ percent(x) }}%</span>
          <button type="button" class="ib small" :title="t('sftp.transfers.cancel')" :aria-label="t('sftp.transfers.cancel')" @click="emit('cancel', x.id)">
            <SftpIcon name="close" :size="13" />
          </button>
        </template>
        <template v-else>
          <span class="tr-state" :class="x.state">
            {{ x.state === 'done' ? t('sftp.transfers.done') : x.state === 'error' ? t('sftp.transfers.failed') : t('sftp.transfers.cancelled') }}
          </span>
          <button
            v-if="x.state !== 'done' && canRetry(x)"
            type="button"
            class="ib small"
            :title="t('sftp.transfers.retry')"
            :aria-label="t('sftp.transfers.retry')"
            @click="emit('retry', x.id)"
          >
            <SftpIcon name="refresh" :size="13" />
          </button>
          <button type="button" class="ib small" :title="t('sftp.transfers.dismiss')" :aria-label="t('sftp.transfers.dismiss')" @click="emit('dismiss', x.id)">
            <SftpIcon name="close" :size="13" />
          </button>
        </template>
      </div>
      <div
        v-if="x.state === 'running'"
        class="bar"
        role="progressbar"
        aria-valuemin="0"
        aria-valuemax="100"
        :aria-valuenow="percent(x)"
        :aria-label="t('sftp.transfers.progress', { name: x.name, percent: percent(x) ?? 0 })"
      >
        <i :class="{ indeterminate: fraction(x) === null }" :style="fraction(x) === null ? undefined : { width: `${(fraction(x) ?? 0) * 100}%` }" />
      </div>
      <div v-else-if="x.state === 'error' && x.error" class="tr-msg" :title="x.error">{{ x.error }}</div>
    </li>
  </ul>
</template>

<style scoped>
.transfers { flex: none; max-height: 34%; overflow-y: auto; margin: 0; padding: 4px 8px 6px; list-style: none; border-top: 1px solid var(--line); }
.tr { padding: 3px 0; }
.tr-line { display: flex; align-items: center; gap: 6px; min-height: 24px; }
.tr-ico.ok { color: var(--ok); }
.tr-ico.err { color: var(--err); }
.tr-name { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tr-count, .tr-state { flex: none; color: var(--muted); font-size: 12px; font-variant-numeric: tabular-nums; }
.tr-state.done { color: var(--ok); }
.tr-state.error { color: var(--err); }
.bar { height: 4px; overflow: hidden; position: relative; background: var(--panel-2); border-radius: 2px; }
.bar i { display: block; height: 100%; background: var(--accent); border-radius: 2px; transition: width .2s linear; }
.bar i.indeterminate { width: 35%; animation: slide 1.1s ease-in-out infinite; }
@keyframes slide { from { transform: translateX(-100%); } to { transform: translateX(300%); } }
.tr-msg { color: var(--err); font-size: 12px; overflow-wrap: anywhere; max-height: 3.6em; overflow-y: auto; }
@media (prefers-reduced-motion: reduce) { .bar i.indeterminate { animation: none; } }
</style>
