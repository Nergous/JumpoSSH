<script setup lang="ts">
// Closing an extra window that still has live connections: send them back, end them, or stay.
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ModalPanel from '../ui/ModalPanel.vue'

defineProps<{ sessions: number }>()
const emit = defineEmits<{ cancel: []; back: []; close: [] }>()
const { t } = useI18n()

const backButton = ref<HTMLButtonElement>()
// Sending the tab back loses nothing, so it has the focus.
onMounted(() => backButton.value?.focus())
</script>

<template>
  <ModalPanel :title="t('windows.closeTitle')" width="min(480px, 94vw)" :resizable="false" alert :level="20" @close="emit('cancel')">
    <p>{{ t('windows.closeText', { n: sessions }) }}</p>
    <template #footer>
      <button type="button" class="btn" @click="emit('cancel')">{{ t('windows.stay') }}</button>
      <button type="button" class="btn danger" @click="emit('close')">{{ t('windows.closeAnyway') }}</button>
      <button ref="backButton" type="button" class="btn primary" @click="emit('back')">{{ t('windows.sendBack') }}</button>
    </template>
  </ModalPanel>
</template>

<style scoped>
p { margin: 4px 0 0; color: var(--muted); overflow-wrap: anywhere; }
.btn.danger { background: var(--err); border-color: var(--err); color: var(--danger-fg); }
</style>