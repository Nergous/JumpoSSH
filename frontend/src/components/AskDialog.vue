<script setup lang="ts">
import { onMounted, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAsk } from '../composables/useAsk'
import { useFocusTrap } from '../composables/useFocusTrap'
import { useModalEscape } from '../composables/useModalStack'

const props = defineProps<{ request: NonNullable<ReturnType<typeof useAsk>['current']['value']> }>()
const { answer } = useAsk()
const { t } = useI18n()
const uid = useId()

const value = ref(props.request.input?.value ?? '')
const box = ref<HTMLElement>()
const field = ref<HTMLInputElement>()
const cancelButton = ref<HTMLButtonElement>()

useFocusTrap(box)
useModalEscape(() => answer(null))

// A question with a field starts in the field; a plain confirmation starts on the safe answer.
onMounted(() => (field.value ?? cancelButton.value)?.focus())
</script>

<template>
  <div class="scrim" @mousedown.self="answer(null)">
    <form
      ref="box"
      class="dialog"
      autocomplete="off"
      role="alertdialog"
      aria-modal="true"
      :aria-labelledby="`${uid}-t`"
      :aria-describedby="request.text ? `${uid}-d` : undefined"
      @submit.prevent="answer(request.input ? value : '')"
    >
      <h2 :id="`${uid}-t`">{{ request.title }}</h2>
      <p v-if="request.text" :id="`${uid}-d`" class="text">{{ request.text }}</p>
      <label v-if="request.input" class="item">
        <span>{{ request.input.label }}</span>
        <input ref="field" v-model="value" class="field" type="text" spellcheck="false" :placeholder="request.input.placeholder">
      </label>
      <div class="buttons">
        <button ref="cancelButton" type="button" class="btn" @click="answer(null)">{{ t('prompt.cancel') }}</button>
        <button type="submit" class="btn primary" :class="{ destructive: request.danger }" :disabled="!!request.input && !value.trim()">{{ request.confirm }}</button>
      </div>
    </form>
  </div>
</template>

<style scoped>
.scrim { position: fixed; inset: var(--titlebar-h) 0 0; z-index: 12; display: flex; align-items: center; justify-content: center; background: var(--scrim); }
.dialog { width: 420px; max-width: 92vw; padding: 20px; background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-lg); box-shadow: var(--shadow); }
h2 { margin: 0 0 8px; font-size: 16px; }
.text { margin: 0 0 4px; color: var(--muted); overflow-wrap: anywhere; white-space: pre-wrap; }
.item { display: block; margin-top: 10px; color: var(--muted); font-size: 12px; }
.item .field { margin-top: 4px; padding: 9px 10px; }
.buttons { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
.btn.destructive { background: var(--err); border-color: var(--err); color: #fff; }
.btn:disabled { opacity: .6; cursor: default; }
</style>
