<script setup lang="ts">
// Confirmation before the stored key of a host is forgotten. Cancel is focused first (the first
// button of the footer), so Enter never replaces the key by accident; Escape cancels.
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FailureInfo } from '../../types'
import ModalPanel from '../ui/ModalPanel.vue'

const props = defineProps<{ failure: FailureInfo; busy: boolean }>()
const emit = defineEmits<{ cancel: []; confirm: [] }>()
const { t } = useI18n()

const host = computed(() => props.failure.hostname || props.failure.hop)
</script>

<template>
  <ModalPanel :title="t('extra.hostKey.title')" width="min(560px, 94vw)" name="hostkey" :level="10" @close="busy ? undefined : emit('cancel')">
    <p class="warning" role="alert">{{ t('extra.hostKey.warning') }}</p>
    <dl>
      <dt>{{ t('extra.hostKey.host') }}</dt>
      <dd class="mono">{{ host }}</dd>
      <dt>{{ t('extra.hostKey.oldKeys') }}</dt>
      <dd v-if="failure.oldFingerprints.length" class="mono">
        <div v-for="fp in failure.oldFingerprints" :key="fp">{{ fp }}</div>
      </dd>
      <dd v-else class="muted">{{ t('extra.hostKey.unknown') }}</dd>
      <dt>{{ t('extra.hostKey.newKey') }}</dt>
      <dd class="mono new">{{ failure.fingerprint || t('extra.hostKey.unknown') }}</dd>
    </dl>
    <p v-if="failure.knownHosts" class="muted file">{{ t('extra.hostKey.file', { path: failure.knownHosts }) }}</p>
    <template #footer>
      <span class="spacer" />
      <button type="button" class="btn" :disabled="busy" @click="emit('cancel')">{{ t('extra.hostKey.cancel') }}</button>
      <button type="button" class="btn danger" :disabled="busy" @click="emit('confirm')">{{ t('extra.hostKey.confirm') }}</button>
    </template>
  </ModalPanel>
</template>

<style scoped>
.warning { margin: 10px 0 12px; padding: 8px 10px; background: var(--err-bg); border: 1px solid var(--err); border-radius: var(--r-sm); color: var(--err-fg); font-size: 13px; line-height: 1.45; }
dl { display: grid; grid-template-columns: max-content minmax(0, 1fr); gap: 6px 14px; margin: 0; font-size: 13px; }
dt { color: var(--muted); }
dd { margin: 0; min-width: 0; overflow-wrap: anywhere; user-select: text; }
.mono { font-family: var(--mono); font-size: 12px; }
.new { color: var(--warn); }
.muted { color: var(--muted); }
.file { margin: 10px 0 0; font-size: 12px; overflow-wrap: anywhere; }
.spacer { flex: 1; }
.btn.danger { background: var(--err); border-color: var(--err); color: var(--danger-fg); }
</style>
