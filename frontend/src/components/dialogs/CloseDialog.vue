<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ModalPanel from '../ui/ModalPanel.vue'

defineProps<{ count: number }>()
const emit = defineEmits<{ stay: []; confirm: [] }>()
const { t } = useI18n()
const stayButton = ref<HTMLButtonElement>()

// The safe answer has the focus: a stray Enter must not drop the sessions.
onMounted(() => stayButton.value?.focus())
</script>

<template>
  <ModalPanel :title="t('closeApp.title')" width="min(440px, 94vw)" :resizable="false" alert :level="20" @close="emit('stay')">
    <p>{{ t('closeApp.text', { n: count }) }}</p>
    <template #footer>
      <button type="button" class="btn" @click="emit('confirm')">{{ t('closeApp.confirm') }}</button>
      <button ref="stayButton" type="button" class="btn primary" @click="emit('stay')">{{ t('closeApp.stay') }}</button>
    </template>
  </ModalPanel>
</template>

<style scoped>
p { margin: 4px 0 0; color: var(--muted); overflow-wrap: anywhere; }
</style>