<script setup lang="ts">
// Closing an extra window that still has live connections: send them back, end them, or stay.
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFocusTrap } from '../composables/useFocusTrap'
import { useModalEscape } from '../composables/useModalStack'

defineProps<{ sessions: number }>()
const emit = defineEmits<{ cancel: []; back: []; close: [] }>()
const { t } = useI18n()

const dialog = ref<HTMLElement>()
const backButton = ref<HTMLButtonElement>()

useFocusTrap(dialog)
useModalEscape(() => emit('cancel'))
// Sending the tab back loses nothing, so it has the focus.
onMounted(() => backButton.value?.focus())
</script>

<template>
  <div class="scrim">
    <div ref="dialog" class="dialog" role="alertdialog" aria-modal="true" :aria-label="t('windows.closeTitle')">
      <h2>{{ t('windows.closeTitle') }}</h2>
      <p>{{ t('windows.closeText', { n: sessions }) }}</p>
      <div class="buttons">
        <button type="button" class="btn" @click="emit('cancel')">{{ t('windows.stay') }}</button>
        <button type="button" class="btn danger" @click="emit('close')">{{ t('windows.closeAnyway') }}</button>
        <button ref="backButton" type="button" class="btn primary" @click="emit('back')">{{ t('windows.sendBack') }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.scrim { position: fixed; inset: 0; z-index: 20; display: flex; align-items: center; justify-content: center; background: var(--scrim); }
.dialog { width: 460px; max-width: 92vw; padding: 20px; background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-lg); box-shadow: var(--shadow); }
h2 { margin: 0 0 10px; font-size: 16px; }
p { margin: 0 0 8px; color: var(--muted); overflow-wrap: anywhere; }
.buttons { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
.btn.danger { background: var(--err); border-color: var(--err); color: #fff; }
</style>
