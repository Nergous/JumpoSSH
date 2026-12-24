<script setup lang="ts">
// A row of colour swatches to mark a server, a group or a tag: "none" and the colours of
// models/hostColors.ts. Native radio buttons, so the arrow keys, Tab and a screen reader work as usual.
import { useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { HOST_COLORS, hostColorVar } from '../../models/hostColors'

defineProps<{
  /** A colour name or '' for none. */
  modelValue: string
  /** What is being coloured, for a screen reader. */
  label: string
  /** The text of the "none" choice (a server inherits, a group or a tag simply has none). */
  noneLabel: string
}>()
const emit = defineEmits<{ 'update:modelValue': [color: string] }>()
const { t } = useI18n()
const name = useId()
</script>

<template>
  <div class="swatches" role="radiogroup" :aria-label="label">
    <label class="sw none" :title="noneLabel">
      <input type="radio" :name="name" value="" :checked="modelValue === ''" :aria-label="noneLabel" @change="emit('update:modelValue', '')">
      <span class="disc" aria-hidden="true" />
    </label>
    <label v-for="c in HOST_COLORS" :key="c" class="sw" :title="t(`identity.colors.${c}`)">
      <input type="radio" :name="name" :value="c" :checked="modelValue === c" :aria-label="t(`identity.colors.${c}`)" @change="emit('update:modelValue', c)">
      <span class="disc" :style="{ background: hostColorVar(c) }" aria-hidden="true" />
    </label>
  </div>
</template>

<style scoped>
.swatches { display: flex; flex-wrap: wrap; gap: 6px; align-items: center; }
.sw { position: relative; display: block; width: 22px; height: 22px; cursor: pointer; }
.sw input { position: absolute; inset: 0; width: 100%; height: 100%; margin: 0; opacity: 0; cursor: pointer; }
.disc { display: block; width: 22px; height: 22px; border-radius: 50%; box-shadow: inset 0 0 0 1px var(--line); }
/* "None": an empty circle crossed out. */
.none .disc { background: linear-gradient(135deg, transparent 46%, var(--muted) 46% 54%, transparent 54%), var(--input-bg); }
/* The choice is told by a ring, not by the colour alone. */
.sw input:checked + .disc { box-shadow: 0 0 0 2px var(--panel), 0 0 0 4px var(--text); }
.sw input:focus-visible + .disc { outline: 2px solid var(--accent); outline-offset: 4px; }
</style>