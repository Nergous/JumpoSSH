<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFocusTrap } from '../composables/useFocusTrap'
import { useModalEscape } from '../composables/useModalStack'

defineProps<{ count: number }>()
const emit = defineEmits<{ stay: []; confirm: [] }>()
const { t } = useI18n()
const stayButton = ref<HTMLButtonElement>()
const dialog = ref<HTMLElement>()

useFocusTrap(dialog)

useModalEscape(() => emit('stay'))
// The safe answer has the focus: a stray Enter must not drop the sessions.
onMounted(() => stayButton.value?.focus())
</script>

<template>
  <div class="scrim">
    <div ref="dialog" class="dialog" role="alertdialog" aria-modal="true" :aria-label="t('closeApp.title')">
      <h2>{{ t('closeApp.title') }}</h2>
      <p>{{ t('closeApp.text', { n: count }) }}</p>
      <div class="buttons">
        <button type="button" class="btn" @click="emit('confirm')">{{ t('closeApp.confirm') }}</button>
        <button ref="stayButton" type="button" class="btn primary" @click="emit('stay')">{{ t('closeApp.stay') }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.scrim { position: fixed; inset: 0; z-index: 20; display: flex; align-items: center; justify-content: center; background: var(--scrim); }
.dialog { width: 440px; max-width: 92vw; padding: 20px; background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-lg); box-shadow: var(--shadow); }
h2 { margin: 0 0 10px; font-size: 16px; }
p { margin: 0; color: var(--muted); }
.buttons { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
</style>