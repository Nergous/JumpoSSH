<script setup lang="ts">
// "Close this tab/pane?" while a connection is open (or files are being transferred).
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CloseRequest } from '../composables/useCloseConfirm'
import { useFocusTrap } from '../composables/useFocusTrap'
import { useModalEscape } from '../composables/useModalStack'

const props = defineProps<{ request: CloseRequest; name: string }>()
const emit = defineEmits<{ cancel: []; confirm: [dontAskAgain: boolean] }>()
const { t } = useI18n()

const dialog = ref<HTMLElement>()
const keepButton = ref<HTMLButtonElement>()
const dontAsk = ref(false)
// With running transfers the question always comes back: the option would be misleading.
const canSkip = computed(() => props.request.transfers === 0)

useFocusTrap(dialog)
useModalEscape(() => emit('cancel'))
// The safe answer has the focus: a stray Enter must not cut the connection.
onMounted(() => keepButton.value?.focus())
</script>

<template>
  <div class="scrim">
    <div ref="dialog" class="dialog" role="alertdialog" aria-modal="true" :aria-label="request.pane ? t('closeTab.titlePane') : t('closeTab.title')">
      <h2>{{ request.pane ? t('closeTab.titlePane') : t('closeTab.title') }}</h2>
      <p>{{ request.pane ? t('closeTab.textPane', { name }) : t('closeTab.text', { name, n: request.sessions }) }}</p>
      <p v-if="request.transfers > 0" class="warn" role="alert">{{ t('closeTab.transfers', { n: request.transfers }) }}</p>
      <label v-if="canSkip" class="check"><input v-model="dontAsk" type="checkbox"> {{ t('closeTab.dontAsk') }}</label>
      <div class="buttons">
        <button type="button" class="btn danger" @click="emit('confirm', dontAsk)">{{ t('closeTab.confirm') }}</button>
        <button ref="keepButton" type="button" class="btn primary" @click="emit('cancel')">{{ t('closeTab.keep') }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.scrim { position: fixed; inset: 0; z-index: 20; display: flex; align-items: center; justify-content: center; background: var(--scrim); }
.dialog { width: 440px; max-width: 92vw; padding: 20px; background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-lg); box-shadow: var(--shadow); }
h2 { margin: 0 0 10px; font-size: 16px; }
p { margin: 0 0 8px; color: var(--muted); overflow-wrap: anywhere; }
.warn { padding: 8px 10px; background: var(--err-bg); border-radius: var(--r-sm); color: var(--err-fg); font-size: 13px; }
.check { display: flex; align-items: center; gap: 8px; margin-top: 12px; font-size: 13px; }
.buttons { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
.btn.danger { background: var(--err); border-color: var(--err); color: #fff; }
</style>
