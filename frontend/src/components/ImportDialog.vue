<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '../api'
import type { ImportInfo, ImportMode, ImportResult } from '../types'
import ModalPanel from './ModalPanel.vue'

const emit = defineEmits<{ close: []; imported: [] }>()
const { t } = useI18n()

const info = ref<ImportInfo>()
const passphrase = ref('')
const mode = ref<ImportMode>('merge')
const busy = ref(false)
const error = ref('')
const result = ref<ImportResult>()
const confirming = ref(false)
const picking = ref(false)
/** The bundle comes from ~/.ssh/config (converted by Go), not from a file of ours. */
const fromSshConfig = ref(false)
const warningCount = computed(() => {
  const w = info.value?.warnings
  return Array.isArray(w) ? w.length : typeof w === 'number' ? w : 0
})
const warningList = computed(() => (Array.isArray(info.value?.warnings) ? (info.value?.warnings as string[]) : []))

// The file dialog opens right away; cancelling it closes this dialog too.
onMounted(async () => {
  try {
    const picked = await api.importPick()
    if (picked.cancelled) emit('close')
    else info.value = picked
  } catch (e) {
    error.value = errorText(e)
  }
})

/** Opens the file dialog of Go for ~/.ssh/config; cancelling keeps the current choice. */
async function pickSshConfig() {
  error.value = ''
  picking.value = true
  try {
    const picked = await api.importSshConfig()
    if (!picked.cancelled) {
      info.value = picked
      fromSshConfig.value = true
      passphrase.value = ''
    }
  } catch (e) {
    error.value = errorText(e)
  } finally {
    picking.value = false
  }
}

function start() {
  // Replacing deletes the current list, so ask inside the dialog (window.confirm misbehaves in WebKitGTK).
  if (mode.value === 'replace' && !confirming.value) {
    confirming.value = true
    return
  }
  void run()
}

async function run() {
  confirming.value = false
  error.value = ''
  busy.value = true
  try {
    result.value = await api.importApply(fromSshConfig.value ? '' : passphrase.value, mode.value)
    emit('imported')
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <ModalPanel :title="t('transfer.importTitle')" width="min(560px, 94vw)" @close="emit('close')">
    <template v-if="result">
      <p class="done">{{ t('transfer.result', { added: result.added, skipped: result.skipped }) }}</p>
      <p v-if="result.routesAdded || result.groupsAdded" class="hint">{{ t('transfer.resultMore', { routes: result.routesAdded, groups: result.groupsAdded }) }}</p>
      <p v-if="result.defaultTaken" class="hint">{{ t('transfer.defaultTaken') }}</p>
      <p v-if="result.backup" class="hint">{{ t('transfer.backupMade', { name: result.backup }) }}</p>
    </template>
    <template v-else-if="info">
      <p class="file">{{ t('transfer.file', { path: info.path }) }}</p>
      <div class="alt">
        <button type="button" class="btn" :disabled="picking || busy || confirming" @click="pickSshConfig">{{ t('transfer.fromSshConfig') }}</button>
        <span class="hint">{{ t('transfer.fromSshConfigHint') }}</span>
      </div>
      <details v-if="warningCount" class="warnings">
        <summary>{{ t('transfer.warnings', { n: warningCount }) }}</summary>
        <ul v-if="warningList.length"><li v-for="(w, i) in warningList" :key="i">{{ w }}</li></ul>
      </details>
      <p v-if="!info.encrypted" class="hint">{{ t('transfer.plainCounts', { servers: info.servers, routes: info.routes }) }}</p>
      <label v-else class="pass">
        {{ t('transfer.encryptedFile') }}
        <input v-model="passphrase" class="field" type="password" autocomplete="off" spellcheck="false" @keydown.enter="start">
      </label>

      <fieldset :disabled="confirming">
        <label class="opt">
          <input v-model="mode" type="radio" value="merge">
          <span><b>{{ t('transfer.modeMerge') }}</b><small>{{ t('transfer.modeMergeHint') }}</small></span>
        </label>
        <label class="opt">
          <input v-model="mode" type="radio" value="replace">
          <span><b>{{ t('transfer.modeReplace') }}</b><small>{{ t('transfer.modeReplaceHint') }}</small></span>
        </label>
      </fieldset>
      <p v-if="confirming" class="warn" role="alert">{{ t('transfer.confirmReplace') }}</p>
    </template>

    <template #footer>
      <span class="error">{{ error }}</span>
      <template v-if="result || (!info && error)">
        <button type="button" class="btn primary" @click="emit('close')">{{ t('transfer.close') }}</button>
      </template>
      <template v-else-if="info">
        <button type="button" class="btn" @click="confirming ? (confirming = false) : emit('close')">{{ t('transfer.cancel') }}</button>
        <button type="button" class="btn primary" :disabled="busy" @click="start">
          {{ confirming ? t('transfer.confirmReplaceYes') : t('transfer.doImport') }}
        </button>
      </template>
    </template>
  </ModalPanel>
</template>

<style scoped>
.file { margin: 12px 0 4px; word-break: break-all; font-size: 12px; color: var(--muted); }
.alt { display: flex; align-items: center; gap: 10px; margin: 8px 0 4px; }
.alt .hint { margin: 0; }
.warnings { margin: 0 0 10px; font-size: 12px; color: var(--warn); }
.warnings ul { margin: 4px 0 0; padding-left: 18px; max-height: 120px; overflow-y: auto; overflow-wrap: anywhere; color: var(--muted); }
.hint { margin: 4px 0 12px; color: var(--muted); font-size: 12px; }
.done { margin: 14px 0 4px; font-weight: 500; }
.pass { display: block; margin: 8px 0 12px; color: var(--muted); font-size: 12px; }
.field { margin-top: 4px; padding: 8px 10px; }
fieldset { margin: 0; padding: 0; border: none; display: grid; gap: 8px; }
.opt { display: flex; gap: 10px; align-items: flex-start; padding: 10px 12px; border: 1px solid var(--line); border-radius: var(--r-md); cursor: pointer; }
.opt:has(input:checked) { border-color: var(--accent); }
.opt span { display: grid; gap: 2px; }
.opt small { color: var(--muted); }
.warn { margin: 12px 0 0; padding: 8px 10px; background: var(--err-bg); border-radius: var(--r-sm); color: var(--err-fg); font-size: 13px; }
.error { flex: 1; color: var(--err); font-size: 12px; }
</style>