<script setup lang="ts">
// "Delete from the server?" / "Replace existing files?" inside the file panel.
import { computed, onMounted, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Pending } from '../composables/sftp/core'
import { useFocusTrap } from '../composables/useFocusTrap'

const props = defineProps<{ pending: Pending }>()
const emit = defineEmits<{ cancel: []; confirm: [] }>()
const { t } = useI18n()
const uid = useId()

const dialog = ref<HTMLElement>()
const cancelButton = ref<HTMLButtonElement>()
useFocusTrap(dialog)

const MAX_NAMES = 5
const hasDirs = computed(() => props.pending.kind === 'delete' && props.pending.entries.some((e) => e.isDir))
const shown = computed(() => (props.pending.kind === 'overwrite' ? props.pending.existing.slice(0, MAX_NAMES) : []))
const more = computed(() => (props.pending.kind === 'overwrite' ? Math.max(0, props.pending.existing.length - MAX_NAMES) : 0))

// The safe answer has the focus: a stray Enter must not delete anything.
onMounted(() => cancelButton.value?.focus())
</script>

<template>
  <div class="scrim" @mousedown.self="emit('cancel')">
    <div
      ref="dialog"
      class="dialog"
      role="alertdialog"
      aria-modal="true"
      :aria-labelledby="`${uid}-dt`"
      :aria-describedby="`${uid}-dd`"
      @keydown.esc.stop.prevent="emit('cancel')"
    >
      <template v-if="pending.kind === 'delete'">
        <h3 :id="`${uid}-dt`">{{ t('sftp.confirm.deleteTitle') }}</h3>
        <div :id="`${uid}-dd`" class="dialog-text">
          <p v-if="pending.entries.length === 1" class="strong">{{ t('sftp.confirm.deleteOne', { name: pending.entries[0]!.name }) }}</p>
          <p v-else class="strong">{{ t('sftp.confirm.deleteMany', { count: pending.entries.length }) }}</p>
          <p v-if="hasDirs">{{ t('sftp.confirm.deleteFolderNote') }}</p>
        </div>
      </template>
      <template v-else>
        <h3 :id="`${uid}-dt`">{{ t('sftp.confirm.overwriteTitle') }}</h3>
        <div :id="`${uid}-dd`" class="dialog-text">
          <p>{{ t('sftp.confirm.overwriteText') }}</p>
          <ul class="names">
            <li v-for="n in shown" :key="n">{{ n }}</li>
            <li v-if="more" class="more">{{ t('sftp.confirm.overwriteMore', { count: more }) }}</li>
          </ul>
        </div>
      </template>
      <div class="dialog-buttons">
        <button ref="cancelButton" type="button" class="btn" @click="emit('cancel')">{{ t('sftp.confirm.cancel') }}</button>
        <button type="button" class="btn primary" :class="{ destructive: pending.kind === 'delete' }" @click="emit('confirm')">
          {{ pending.kind === 'delete' ? t('sftp.confirm.delete') : t('sftp.confirm.overwrite') }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.scrim { position: absolute; inset: 0; z-index: 4; display: flex; align-items: center; justify-content: center; padding: 12px; background: var(--scrim); }
.dialog { width: 100%; max-width: 360px; padding: 16px; background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-lg); box-shadow: var(--shadow); }
.dialog h3 { margin: 0 0 8px; font-size: 14px; }
.dialog-text p { margin: 0 0 6px; color: var(--muted); overflow-wrap: anywhere; }
.dialog-text p.strong { color: var(--text); }
.names { max-height: 120px; margin: 0; padding: 6px 10px 6px 24px; overflow-y: auto; background: var(--input-bg); border: 1px solid var(--line); border-radius: var(--r-sm); font-family: var(--mono); font-size: 12px; overflow-wrap: anywhere; }
.names .more { color: var(--muted); list-style: none; margin-left: -14px; font-family: inherit; }
.dialog-buttons { display: flex; justify-content: flex-end; gap: 8px; margin-top: 14px; }
.dialog-buttons .btn { padding: 6px 16px; }
.btn.destructive { background: var(--err); border-color: var(--err); color: #fff; }
</style>
