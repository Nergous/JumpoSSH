<script setup lang="ts">
import { onMounted, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAsk } from '../../composables/useAsk'
import ModalPanel from '../ui/ModalPanel.vue'

const props = defineProps<{ request: NonNullable<ReturnType<typeof useAsk>['current']['value']> }>()
const { answer } = useAsk()
const { t } = useI18n()
const uid = useId()

const value = ref(props.request.input?.value ?? '')
const field = ref<HTMLInputElement>()
const cancelButton = ref<HTMLButtonElement>()

// A question with a field starts in the field; a plain confirmation starts on the safe answer.
onMounted(() => (field.value ?? cancelButton.value)?.focus())
</script>

<template>
  <ModalPanel :title="request.title" width="min(420px, 94vw)" :resizable="false" alert :level="12" @close="answer(null)">
    <form :id="`${uid}-form`" autocomplete="off" @submit.prevent="answer(request.input ? value : '')">
      <p v-if="request.text" class="text">{{ request.text }}</p>
      <label v-if="request.input" class="item">
        <span>{{ request.input.label }}</span>
        <input ref="field" v-model="value" class="field" type="text" spellcheck="false" :placeholder="request.input.placeholder">
      </label>
    </form>
    <template #footer>
      <button ref="cancelButton" type="button" class="btn" @click="answer(null)">{{ t('prompt.cancel') }}</button>
      <button type="submit" :form="`${uid}-form`" class="btn primary" :class="{ destructive: request.danger }" :disabled="!!request.input && !value.trim()">{{ request.confirm }}</button>
    </template>
  </ModalPanel>
</template>

<style scoped>
.text { margin: 4px 0 0; color: var(--muted); overflow-wrap: anywhere; white-space: pre-wrap; }
.item { display: block; margin-top: 10px; color: var(--muted); font-size: 12px; }
.item .field { margin-top: 4px; padding: 9px 10px; }
.btn.destructive { background: var(--err); border-color: var(--err); color: var(--danger-fg); }
.btn:disabled { opacity: .6; cursor: default; }
</style>