<script setup lang="ts">
import { ref } from 'vue'
import { useFocusTrap } from '../composables/useFocusTrap'
import { useModalEscape } from '../composables/useModalStack'

const props = withDefaults(
  defineProps<{
    title: string
    width?: string
    closeOnBackdrop?: boolean
  }>(),
  { width: 'min(1000px, 94vw)', closeOnBackdrop: false },
)
const emit = defineEmits<{ close: [] }>()

const panel = ref<HTMLElement>()
useFocusTrap(panel)
useModalEscape(() => emit('close'))

function onBackdrop() {
  if (props.closeOnBackdrop) emit('close')
}
</script>

<template>
  <div class="scrim" @mousedown.self="onBackdrop">
    <div ref="panel" class="panel" :style="{ width }" role="dialog" aria-modal="true" :aria-label="title">
      <header><h2>{{ title }}</h2></header>
      <div class="body"><slot /></div>
      <footer><slot name="footer" /></footer>
    </div>
  </div>
</template>

<style scoped>
.scrim {
  position: fixed;
  inset: var(--titlebar-h) 0 0;
  z-index: 5;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--scrim);
}
.panel {
  max-height: 92vh;
  display: flex;
  flex-direction: column;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--r-lg);
  box-shadow: var(--shadow);
}
header { padding: 16px 20px 4px; }
h2 { margin: 0; font-size: 16px; }
.body { overflow-y: auto; padding: 8px 20px 12px; }
footer {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 20px 16px;
  border-top: 1px solid var(--line);
}
</style>
