<script setup lang="ts">
// "Close this tab/pane?" while a connection is open (or files are being transferred).
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { canStopAsking, type CloseRequest } from '../../composables/useCloseConfirm'
import ModalPanel from '../ui/ModalPanel.vue'

const props = defineProps<{ request: CloseRequest; name: string }>()
const emit = defineEmits<{ cancel: []; confirm: [dontAskAgain: boolean] }>()
const { t } = useI18n()

const keepButton = ref<HTMLButtonElement>()
const dontAsk = ref(false)
// With running transfers or a production server the question always comes back: the option would be misleading.
const canSkip = computed(() => canStopAsking(props.request))

// The safe answer has the focus: a stray Enter must not cut the connection.
onMounted(() => keepButton.value?.focus())
</script>

<template>
  <ModalPanel :title="request.pane ? t('closeTab.titlePane') : t('closeTab.title')" width="min(440px, 94vw)" :resizable="false" alert :level="20" @close="emit('cancel')">
    <p>{{ request.pane ? t('closeTab.textPane', { name }) : t('closeTab.text', { name, n: request.sessions }) }}</p>
    <p v-if="request.production.length > 0" class="warn prod" role="alert">
      <span class="prod-chip">{{ t('identity.prodChip') }}</span>
      {{ t(request.production.length === 1 ? 'identity.closeProdOne' : 'identity.closeProdMany', { names: request.production.join(', ') }) }}
    </p>
    <p v-if="request.transfers > 0" class="warn" role="alert">{{ t('closeTab.transfers', { n: request.transfers }) }}</p>
    <label v-if="canSkip" class="check"><input v-model="dontAsk" type="checkbox"> {{ t('closeTab.dontAsk') }}</label>
    <template #footer>
      <button type="button" class="btn danger" @click="emit('confirm', dontAsk)">{{ t('closeTab.confirm') }}</button>
      <button ref="keepButton" type="button" class="btn primary" @click="emit('cancel')">{{ t('closeTab.keep') }}</button>
    </template>
  </ModalPanel>
</template>

<style scoped>
p { margin: 4px 0 8px; color: var(--muted); overflow-wrap: anywhere; }
.warn { padding: 8px 10px; background: var(--err-bg); border-radius: var(--r-sm); color: var(--err-fg); font-size: 13px; }
.warn .prod-chip { margin-right: 6px; box-shadow: inset 0 0 0 1px currentColor; color: inherit; }
.check { display: flex; align-items: center; gap: 8px; margin-top: 12px; font-size: 13px; }
.btn.danger { background: var(--err); border-color: var(--err); color: var(--danger-fg); }
</style>