<script setup lang="ts">
import { onMounted, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PromptEvent } from '../../types'
import ModalPanel from '../ui/ModalPanel.vue'

const props = defineProps<{ prompt: PromptEvent; error?: string; busy?: boolean }>()
const emit = defineEmits<{ answer: [ok: boolean, values: string[]] }>()

const { t } = useI18n()
const uid = useId()
const isConfirm = props.prompt.kind === 'confirm'
// A password prompt has one masked field; a keyboard-interactive challenge has one per question.
const fields =
  props.prompt.kind === 'questions'
    ? (props.prompt.questions ?? []).map((q) => ({ label: q.text, type: q.echo ? 'text' : 'password' }))
    : props.prompt.kind === 'password'
      ? [{ label: '', type: 'password' }]
      : []
const values = ref<string[]>(fields.map(() => ''))
const inputs = ref<HTMLInputElement[]>([])
const cancelButton = ref<HTMLButtonElement>()

onMounted(() => (inputs.value[0] ?? cancelButton.value)?.focus())
</script>

<template>
  <ModalPanel :title="prompt.title" width="min(520px, 94vw)" :resizable="false" :level="10" @close="emit('answer', false, [])">
    <form :id="`${uid}-form`" autocomplete="off" @submit.prevent="emit('answer', true, values)">
      <!-- Text from the remote server is shown as plain text only, and marked so it cannot pass for a program message. -->
      <p v-if="prompt.fromServer" class="from-server">{{ t('prompt.fromServer') }}</p>
      <pre v-if="prompt.text" :class="{ remote: prompt.fromServer }">{{ prompt.text }}</pre>
      <div v-for="(f, i) in fields" :key="i" class="item">
        <label v-if="f.label">
          <span :class="{ remote: prompt.fromServer }">{{ f.label }}</span>
          <input ref="inputs" v-model="values[i]" class="field" :type="f.type" autocomplete="off" spellcheck="false">
        </label>
        <input v-else ref="inputs" v-model="values[i]" class="field" :type="f.type" autocomplete="off" spellcheck="false" :aria-label="prompt.title">
      </div>
      <p v-if="error" class="error" role="alert">{{ t('prompt.sendFailed', { message: error }) }}</p>
    </form>
    <template #footer>
      <button ref="cancelButton" type="button" class="btn" :disabled="busy" @click="emit('answer', false, [])">
        {{ isConfirm ? t('prompt.no') : t('prompt.cancel') }}
      </button>
      <button type="submit" :form="`${uid}-form`" class="btn primary" :disabled="busy">{{ isConfirm ? t('prompt.yes') : t('prompt.ok') }}</button>
    </template>
  </ModalPanel>
</template>

<style scoped>
.from-server { display: inline-block; margin: 4px 0 8px; padding: 1px 8px; background: var(--panel-2); border-radius: 999px; color: var(--muted); font-size: 11px; }
pre { margin: 4px 0 12px; font: 13px/1.45 var(--mono); white-space: pre-wrap; word-break: break-word; }
pre.remote { padding: 8px 10px; background: var(--input-bg); border: 1px dashed var(--line); border-radius: var(--r-sm); }
.item { margin-top: 8px; }
label { display: block; color: var(--muted); font-size: 12px; }
label .field { margin-top: 4px; }
.field { padding: 9px 10px; }
.error { margin: 10px 0 0; color: var(--err); font-size: 12px; overflow-wrap: anywhere; }
.btn:disabled { opacity: .6; cursor: default; }
</style>