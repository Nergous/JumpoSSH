<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSessions } from '../../composables/useSessions'
import { useUpdates } from '../../composables/useUpdates'
import { installAllowed, openSessions } from '../../models/updateModel'
import ModalPanel from '../ui/ModalPanel.vue'

const { t } = useI18n()
const { info, progress, confirming, install, close } = useUpdates()
const { connectedCount } = useSessions()

const busy = computed(() => !!progress.value && progress.value.state !== 'error')
const percent = computed(() => {
  const p = progress.value
  return p && p.total > 0 ? Math.min(100, Math.floor((p.done / p.total) * 100)) : 0
})
const canInstall = computed(() => installAllowed(info.value))
/** Connections the restart would cut: what Go counted or what is connected now, whichever is larger. */
const sessions = computed(() => openSessions(info.value, connectedCount.value))
</script>

<template>
  <ModalPanel :title="t('update.title')" width="min(520px, 94vw)" name="update" @close="busy ? undefined : close()">
    <template v-if="info?.available">
      <p class="lead">{{ t('update.available', { version: info.version, current: info.current }) }}</p>
      <template v-if="info.notes">
        <h3>{{ t('update.notes') }}</h3>
        <pre class="notes">{{ info.notes }}</pre>
      </template>
      <p v-if="!canInstall" class="note" role="note">{{ t('extra.update.cannotInstall') }}</p>
      <p v-else-if="sessions > 0" class="warn" :class="{ armed: confirming }" role="alert">{{ t('extra.update.openSessions', { n: sessions }) }}</p>
    </template>
    <p v-else class="lead">{{ t('update.upToDate', { current: info?.current ?? '' }) }}</p>

    <div v-if="progress" class="status" aria-live="polite">
      <template v-if="progress.state === 'downloading'">
        <div>{{ t('update.downloading', { percent }) }}</div>
        <progress :value="percent" max="100" />
      </template>
      <div v-else-if="progress.state === 'applying'">{{ t('update.applying') }}</div>
      <div v-else-if="progress.state === 'restarting'">{{ t('update.restarting') }}</div>
      <div v-else class="error">{{ t('update.failed', { message: progress.message }) }}</div>
    </div>

    <template #footer>
      <span class="spacer" />
      <button type="button" class="btn" :disabled="busy" @click="close()">{{ info?.available ? t('update.later') : t('update.close') }}</button>
      <button
        v-if="info?.available && canInstall"
        type="button"
        class="btn primary"
        :class="{ armed: confirming }"
        :disabled="busy"
        @click="install(connectedCount)"
      >
        {{ confirming ? t('extra.update.installAnyway') : t('update.install') }}
      </button>
    </template>
  </ModalPanel>
</template>

<style scoped>
.lead { margin: 10px 0; }
h3 { margin: 14px 0 6px; font-size: 13px; }
.notes { max-height: 220px; margin: 0; padding: 10px; overflow: auto; background: var(--input-bg); border: 1px solid var(--line); border-radius: var(--r-sm); font: 12px/1.45 var(--mono); white-space: pre-wrap; word-break: break-word; }
.warn { margin: 14px 0 0; padding: 8px 10px; background: var(--panel-2); border: 1px solid var(--warn); border-radius: var(--r-sm); font-size: 13px; }
.warn.armed { background: var(--err-bg); border-color: var(--err); color: var(--err-fg); }
.note { margin: 14px 0 0; padding: 8px 10px; background: var(--panel-2); border: 1px solid var(--line); border-radius: var(--r-sm); color: var(--muted); font-size: 13px; }
.btn.armed { background: var(--err); border-color: var(--err); color: var(--danger-fg); }
.status { margin-top: 14px; font-size: 13px; }
progress { width: 100%; height: 10px; margin-top: 6px; }
.error { color: var(--err); }
.spacer { flex: 1; }
</style>
