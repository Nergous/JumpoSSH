<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '../api'
import ModalPanel from './ModalPanel.vue'

const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()

const MIN_PASSPHRASE = 8
const includePasswords = ref(false)
const passphrase = ref('')
const repeat = ref('')
const busy = ref(false)
const error = ref('')
const savedPath = ref('')

const problem = computed(() => {
  if (!includePasswords.value) return ''
  if ([...passphrase.value].length < MIN_PASSPHRASE) return t('transfer.tooShort')
  if (passphrase.value !== repeat.value) return t('transfer.mismatch')
  return ''
})

async function run() {
  if (problem.value) {
    error.value = problem.value
    return
  }
  error.value = ''
  busy.value = true
  try {
    const path = await api.exportConfig(includePasswords.value, includePasswords.value ? passphrase.value : '')
    if (path) savedPath.value = path // an empty path means the save dialog was cancelled
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <ModalPanel :title="t('transfer.exportTitle')" width="min(520px, 94vw)" @close="emit('close')">
    <template v-if="!savedPath">
      <label class="check">
        <input v-model="includePasswords" type="checkbox">
        {{ t('transfer.includePasswords') }}
      </label>
      <p class="hint">{{ includePasswords ? t('transfer.includeHint') : t('transfer.noPasswordsHint') }}</p>
      <div v-if="includePasswords" class="fields">
        <label>
          {{ t('transfer.passphrase') }}
          <input v-model="passphrase" class="field" type="password" autocomplete="new-password" spellcheck="false">
        </label>
        <label>
          {{ t('transfer.passphraseRepeat') }}
          <input v-model="repeat" class="field" type="password" autocomplete="new-password" spellcheck="false" @keydown.enter="run">
        </label>
      </div>
    </template>
    <p v-else class="done">{{ t('transfer.saved', { path: savedPath }) }}</p>

    <template #footer>
      <span class="error">{{ error }}</span>
      <template v-if="!savedPath">
        <button type="button" class="btn" @click="emit('close')">{{ t('transfer.cancel') }}</button>
        <button type="button" class="btn primary" :disabled="busy" @click="run">{{ t('transfer.doExport') }}</button>
      </template>
      <button v-else type="button" class="btn primary" @click="emit('close')">{{ t('transfer.close') }}</button>
    </template>
  </ModalPanel>
</template>

<style scoped>
.check { display: flex; align-items: center; gap: 8px; margin-top: 10px; font-weight: 500; }
.hint { margin: 6px 0 12px; color: var(--muted); font-size: 12px; }
.fields { display: grid; gap: 10px; }
label { color: var(--muted); font-size: 12px; }
label.check { color: var(--text); font-size: 13px; }
.field { margin-top: 4px; padding: 8px 10px; }
.done { margin: 14px 0; word-break: break-all; }
.error { flex: 1; color: var(--err); font-size: 12px; }
</style>
