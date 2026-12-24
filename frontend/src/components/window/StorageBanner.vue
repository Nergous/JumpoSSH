<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { api } from '../../api'
import { useStorageBanner } from '../../composables/useStorageBanner'
import { safe } from '../../composables/useToasts'
import ToolIcon from '../ui/ToolIcon.vue'

const { t } = useI18n()
const { visible, reason, error, dismiss } = useStorageBanner()

function openFolder() {
  void safe(() => api.openConfigDir(), t('sidebar.openFolderFailed'))
}
</script>

<template>
  <div v-if="visible" class="banner" role="alert">
    <div class="text">
      <strong>{{ t('storage.title') }}</strong>
      {{ reason === 'env' ? t('storage.env') : t('storage.unavailable') }}
      <span v-if="reason === 'unavailable' && error" class="detail">{{ t('storage.details', { error }) }}</span>
    </div>
    <button type="button" class="btn small" @click="openFolder">{{ t('storage.openFolder') }}</button>
    <button type="button" class="x" :title="t('storage.dismiss')" :aria-label="t('storage.dismiss')" @click="dismiss">
      <ToolIcon name="close" :size="14" />
    </button>
  </div>
</template>

<style scoped>
.banner { display: flex; align-items: center; gap: 10px; padding: 7px 8px 7px 14px; background: var(--err-bg); border-bottom: 1px solid var(--err); color: var(--err-fg); font-size: 13px; }
.text { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.detail { display: block; margin-top: 2px; font-size: 12px; opacity: .85; user-select: text; }
.small { flex: none; padding: 3px 12px; font-size: 12px; }
.x { flex: none; display: grid; place-items: center; width: 24px; height: 24px; padding: 0; background: none; border: none; border-radius: var(--r-sm); color: inherit; }
.x:hover { background: rgba(0, 0, 0, .1); }
</style>
