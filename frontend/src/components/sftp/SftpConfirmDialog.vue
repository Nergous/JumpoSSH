<script setup lang="ts">
// "Delete from the server?" / "Replace existing files?" for the file panel.
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Pending } from '../../composables/sftp/core'
import ModalPanel from '../ui/ModalPanel.vue'

const props = defineProps<{ pending: Pending }>()
const emit = defineEmits<{ cancel: []; confirm: [] }>()
const { t } = useI18n()

const cancelButton = ref<HTMLButtonElement>()

const MAX_NAMES = 5
const hasDirs = computed(() => props.pending.kind === 'delete' && props.pending.entries.some((e) => e.isDir))
const shown = computed(() => (props.pending.kind === 'overwrite' ? props.pending.existing.slice(0, MAX_NAMES) : []))
const more = computed(() => (props.pending.kind === 'overwrite' ? Math.max(0, props.pending.existing.length - MAX_NAMES) : 0))

// The safe answer has the focus: a stray Enter must not delete anything.
onMounted(() => cancelButton.value?.focus())
</script>

<template>
  <ModalPanel
    :title="pending.kind === 'delete' ? t('sftp.confirm.deleteTitle') : t('sftp.confirm.overwriteTitle')"
    width="min(400px, 94vw)"
    :resizable="false"
    alert
    :level="12"
    @close="emit('cancel')"
  >
    <div class="dialog-text">
      <template v-if="pending.kind === 'delete'">
        <p v-if="pending.entries.length === 1" class="strong">{{ t('sftp.confirm.deleteOne', { name: pending.entries[0]!.name }) }}</p>
        <p v-else class="strong">{{ t('sftp.confirm.deleteMany', { count: pending.entries.length }) }}</p>
        <p v-if="hasDirs">{{ t('sftp.confirm.deleteFolderNote') }}</p>
      </template>
      <template v-else>
        <p>{{ t('sftp.confirm.overwriteText') }}</p>
        <ul class="names">
          <li v-for="n in shown" :key="n">{{ n }}</li>
          <li v-if="more" class="more">{{ t('sftp.confirm.overwriteMore', { count: more }) }}</li>
        </ul>
      </template>
    </div>
    <template #footer>
      <button ref="cancelButton" type="button" class="btn" @click="emit('cancel')">{{ t('sftp.confirm.cancel') }}</button>
      <button type="button" class="btn primary" :class="{ destructive: pending.kind === 'delete' }" @click="emit('confirm')">
        {{ pending.kind === 'delete' ? t('sftp.confirm.delete') : t('sftp.confirm.overwrite') }}
      </button>
    </template>
  </ModalPanel>
</template>

<style scoped>
.dialog-text p { margin: 4px 0 6px; color: var(--muted); overflow-wrap: anywhere; }
.dialog-text p.strong { color: var(--text); }
.names { max-height: 120px; margin: 0; padding: 6px 10px 6px 24px; overflow-y: auto; background: var(--input-bg); border: 1px solid var(--line); border-radius: var(--r-sm); font-family: var(--mono); font-size: 12px; overflow-wrap: anywhere; }
.names .more { color: var(--muted); list-style: none; margin-left: -14px; font-family: inherit; }
.btn.destructive { background: var(--err); border-color: var(--err); color: var(--danger-fg); }
</style>