<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useUpdates } from '../../composables/useUpdates'
import ToolIcon from '../ui/ToolIcon.vue'

// The card in the corner that announces a found update. It stays until the user reacts: "Later"
// hides it for this version (it comes back only for a newer one), the other button opens the dialog.
const { t } = useI18n()
const { notice, dialogOpen, open, dismissNotice } = useUpdates()
</script>

<template>
  <div v-if="notice && !dialogOpen" class="notice" role="status" aria-live="polite">
    <ToolIcon class="ico" name="download" :size="18" />
    <div class="main">
      <strong>{{ t('update.notice', { version: notice }) }}</strong>
      <div class="actions">
        <button type="button" class="btn primary" @click="open">{{ t('update.view') }}</button>
        <button type="button" class="btn" @click="dismissNotice">{{ t('update.later') }}</button>
      </div>
    </div>
    <button type="button" class="x" :title="t('update.later')" :aria-label="t('update.later')" @click="dismissNotice">
      <ToolIcon name="close" :size="13" />
    </button>
  </div>
</template>

<style scoped>
.notice {
  animation: rise-in .22s var(--ease-out);
  position: fixed;
  top: calc(var(--titlebar-h) + 12px);
  right: 14px;
  z-index: 40;
  display: flex;
  align-items: flex-start;
  gap: 10px;
  max-width: min(380px, 92vw);
  padding: 12px 8px 12px 14px;
  background: var(--panel);
  border: 1px solid var(--line);
  border-left: 3px solid var(--accent);
  border-radius: var(--r-md);
  box-shadow: var(--shadow);
  font-size: 13px;
}
.ico { flex: none; margin-top: 1px; color: var(--accent); }
.main { flex: 1; min-width: 0; }
.actions { display: flex; gap: 8px; margin-top: 10px; }
.actions .btn { padding: 5px 14px; }
.x { display: grid; place-items: center; flex: none; width: 22px; height: 22px; padding: 0; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); }
.x:hover { background: var(--panel-2); color: var(--text); }
</style>
