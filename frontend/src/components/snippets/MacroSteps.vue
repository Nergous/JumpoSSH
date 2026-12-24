<script setup lang="ts">
// The steps of a macro as rows of the snippet form: what to do, the text or the time, and their order.
import { nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { expectStep, MAX_STEPS, sendStep, waitStep } from '../../models/macroModel'
import type { MacroStep } from '../../types'

const steps = defineModel<MacroStep[]>({ required: true })
const { t } = useI18n()
const root = ref<HTMLElement>()

const MAKE = { send: () => sendStep(''), expect: () => expectStep(''), wait: () => waitStep() }

/** Another kind keeps the text, so that a wrong choice costs nothing. */
function setKind(i: number, kind: MacroStep['kind']) {
  const old = steps.value[i]!
  steps.value[i] = { ...MAKE[kind](), text: kind === 'wait' ? '' : old.text }
}
async function add() {
  steps.value.push(sendStep(''))
  await nextTick()
  const fields = root.value?.querySelectorAll<HTMLInputElement>('.what')
  fields?.[fields.length - 1]?.focus()
}
function move(i: number, by: -1 | 1) {
  const [step] = steps.value.splice(i, 1)
  steps.value.splice(i + by, 0, step!)
}
</script>

<template>
  <div ref="root">
    <ol class="steps">
      <li v-for="(s, i) in steps" :key="i" role="group" :aria-label="t('macros.step', { n: i + 1 })">
        <select class="field kind" :value="s.kind" :aria-label="t('macros.kindLabel')" @change="setKind(i, ($event.target as HTMLSelectElement).value as MacroStep['kind'])">
          <option value="send">{{ t('macros.kinds.send') }}</option>
          <option value="expect">{{ t('macros.kinds.expect') }}</option>
          <option value="wait">{{ t('macros.kinds.wait') }}</option>
        </select>
        <input v-if="s.kind !== 'wait'" v-model="s.text" class="field what" type="text" spellcheck="false" autocomplete="off" :aria-label="t('macros.text')">
        <span v-else class="what" />
        <label v-if="s.kind === 'send'" class="enter"><input v-model="s.run" type="checkbox"> Enter</label>
        <label v-else class="enter"><input v-model.number="s.seconds" class="field secs" type="number" min="1" max="3600"> {{ s.kind === 'wait' ? t('macros.seconds') : t('macros.atMost') }}</label>
        <button type="button" class="ib small" :disabled="i === 0" :title="t('macros.up')" :aria-label="t('macros.up')" @click="move(i, -1)">↑</button>
        <button type="button" class="ib small" :disabled="i === steps.length - 1" :title="t('macros.down')" :aria-label="t('macros.down')" @click="move(i, 1)">↓</button>
        <button type="button" class="ib small" :title="t('macros.remove')" :aria-label="t('macros.remove')" @click="steps.splice(i, 1)">×</button>
      </li>
    </ol>
    <button type="button" class="btn small" :disabled="steps.length >= MAX_STEPS" @click="add">{{ t('macros.add') }}</button>
  </div>
</template>

<style scoped>
.steps { display: grid; gap: 6px; max-height: 260px; margin: 0 0 8px; padding: 0; overflow-y: auto; list-style: none; }
li { display: flex; align-items: center; gap: 6px; }
.field { padding: 5px 8px; }
.kind { flex: none; width: 128px; }
.what { flex: 1; min-width: 60px; }
input.what { font-family: var(--mono, monospace); font-size: 12px; }
.enter { flex: none; display: flex; align-items: center; gap: 5px; font-size: 12px; white-space: nowrap; }
.secs { width: 64px; }
.btn.small { padding: 2px 10px; font-size: 12px; }
</style>
