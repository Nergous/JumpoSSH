<script setup lang="ts">
// Over the terminal of a pane while a macro runs or is recorded there: what goes on, and how to end it.
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Pane } from '../../composables/useSessions'
import { useMacroRecorder } from '../../composables/useMacroRecorder'
import { useMacros } from '../../composables/useMacros'

const props = defineProps<{ pane: Pane }>()
const { t } = useI18n()
const { runs, stop } = useMacros()
const recorder = useMacroRecorder()
const run = computed(() => runs.get(props.pane.key) ?? null)
const recording = computed(() => (recorder.recording.value?.paneKey === props.pane.key ? recorder.recording.value : null))
</script>

<template>
  <div v-if="run || recording" class="macro">
    <div v-if="recording" class="chip rec">
      <span class="lamp" aria-hidden="true" />
      <span role="status">{{ t('macros.recording', { n: recording.lines }) }}</span>
      <button type="button" class="btn primary small" @click="recorder.finish()">{{ t('macros.finish') }}</button>
      <button type="button" class="btn small" @click="recorder.cancel()">{{ t('prompt.cancel') }}</button>
    </div>
    <div v-if="run" class="chip">
      <span role="status">{{ t('macros.running', { name: run.name, step: run.step, total: run.total }) }}</span>
      <button type="button" class="btn small" @click="stop(pane)">{{ t('macros.stop') }}</button>
    </div>
  </div>
</template>

<style scoped>
.macro { position: absolute; right: 18px; bottom: 10px; z-index: 3; display: grid; justify-items: end; gap: 6px; max-width: calc(100% - 36px); }
.chip {
  animation: fade-in .18s ease; display: flex; align-items: center; gap: 8px; max-width: 100%; padding: 6px 8px 6px 12px;
  background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-md); box-shadow: var(--shadow); font-size: 12px;
}
.chip span[role="status"] { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-variant-numeric: tabular-nums; }
.rec { border-color: var(--err); }
.lamp { flex: none; width: 9px; height: 9px; border-radius: 50%; background: var(--err); }
.small { padding: 3px 10px; font-size: 12px; white-space: nowrap; }
</style>
