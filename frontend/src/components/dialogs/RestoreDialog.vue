<script setup lang="ts">
// "Restore the previous session?" offered once at start when the last run left tabs open.
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ModalPanel from '../ui/ModalPanel.vue'

const props = defineProps<{ tabs: number; panes: number; skipped: number }>()
const emit = defineEmits<{ restore: []; discard: [] }>()
const { t } = useI18n()

const restoreButton = ref<HTMLButtonElement>()
onMounted(() => restoreButton.value?.focus())
</script>

<template>
  <ModalPanel :title="t('restore.title')" width="min(440px, 94vw)" :resizable="false" :close-on-backdrop="false" :level="20" @close="emit('discard')">
    <p>{{ t('restore.text', { n: props.tabs, panes: props.panes }) }}</p>
    <p v-if="skipped > 0" class="hint">{{ t('restore.skipped', { n: skipped }) }}</p>
    <template #footer>
      <button type="button" class="btn" @click="emit('discard')">{{ t('restore.discard') }}</button>
      <button ref="restoreButton" type="button" class="btn primary" @click="emit('restore')">{{ t('restore.restore') }}</button>
    </template>
  </ModalPanel>
</template>

<style scoped>
p { margin: 4px 0 8px; color: var(--muted); }
.hint { font-size: 12px; }
</style>