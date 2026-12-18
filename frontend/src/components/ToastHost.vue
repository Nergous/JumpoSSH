<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useToasts } from '../composables/useToasts'
import ToolIcon from './ToolIcon.vue'

const { t } = useI18n()
const { toasts, dismissToast } = useToasts()
</script>

<template>
  <div class="toasts" role="region" :aria-label="t('toast.label')">
    <div
      v-for="x in toasts"
      :key="x.id"
      class="toast"
      :class="x.kind"
      :role="x.kind === 'error' ? 'alert' : 'status'"
    >
      <span class="text">{{ x.text }}</span>
      <button type="button" class="x" :title="t('toast.dismiss')" :aria-label="t('toast.dismiss')" @click="dismissToast(x.id)">
        <ToolIcon name="close" :size="13" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.toasts { position: fixed; right: 14px; bottom: 14px; z-index: 40; display: flex; flex-direction: column; gap: 8px; max-width: min(460px, 92vw); pointer-events: none; }
.toast {
  display: flex; align-items: flex-start; gap: 8px; padding: 9px 8px 9px 12px; pointer-events: auto;
  background: var(--panel); border: 1px solid var(--line); border-left: 3px solid var(--accent);
  border-radius: var(--r-md); box-shadow: var(--shadow); font-size: 13px;
}
.toast.error { border-left-color: var(--err); }
.text { flex: 1; min-width: 0; overflow-wrap: anywhere; user-select: text; white-space: pre-wrap; }
.x { display: grid; place-items: center; flex: none; width: 22px; height: 22px; padding: 0; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); }
.x:hover { background: var(--panel-2); color: var(--text); }
</style>
