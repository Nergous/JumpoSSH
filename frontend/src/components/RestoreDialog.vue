<script setup lang="ts">
// "Restore the previous session?" offered once at start when the last run left tabs open.
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFocusTrap } from '../composables/useFocusTrap'
import { useModalEscape } from '../composables/useModalStack'

const props = defineProps<{ tabs: number; panes: number; skipped: number }>()
const emit = defineEmits<{ restore: []; discard: [] }>()
const { t } = useI18n()

const dialog = ref<HTMLElement>()
const restoreButton = ref<HTMLButtonElement>()

useFocusTrap(dialog)
useModalEscape(() => emit('discard'))
onMounted(() => restoreButton.value?.focus())
</script>

<template>
  <div class="scrim">
    <div ref="dialog" class="dialog" role="dialog" aria-modal="true" :aria-label="t('restore.title')">
      <h2>{{ t('restore.title') }}</h2>
      <p>{{ t('restore.text', { n: props.tabs, panes: props.panes }) }}</p>
      <p v-if="skipped > 0" class="hint">{{ t('restore.skipped', { n: skipped }) }}</p>
      <div class="buttons">
        <button type="button" class="btn" @click="emit('discard')">{{ t('restore.discard') }}</button>
        <button ref="restoreButton" type="button" class="btn primary" @click="emit('restore')">{{ t('restore.restore') }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.scrim { position: fixed; inset: 0; z-index: 20; display: flex; align-items: center; justify-content: center; background: var(--scrim); }
.dialog { width: 440px; max-width: 92vw; padding: 20px; background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-lg); box-shadow: var(--shadow); }
h2 { margin: 0 0 10px; font-size: 16px; }
p { margin: 0 0 8px; color: var(--muted); }
.hint { font-size: 12px; }
.buttons { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
</style>
