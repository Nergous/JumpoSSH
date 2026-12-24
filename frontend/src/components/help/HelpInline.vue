<script setup lang="ts">
// One help string with its inline markup (bold, code, and the current hotkey of an action) as
// elements and text nodes: the text is never interpreted as HTML.
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHotkeyBindings } from '../../composables/useHotkeyBindings'
import { parseInline } from '../../models/helpModel'

const props = defineProps<{ text: string }>()
const { t } = useI18n()
const { keyText } = useHotkeyBindings()

const parts = computed(() => parseInline(props.text))
</script>

<template>
  <template v-for="(part, i) in parts" :key="i">
    <strong v-if="part.kind === 'bold'">{{ part.text }}</strong>
    <code v-else-if="part.kind === 'code'">{{ part.text }}</code>
    <kbd v-else-if="part.kind === 'key'">{{ keyText(part.action) || t('keys.none') }}</kbd>
    <template v-else>{{ part.text }}</template>
  </template>
</template>

<style scoped>
code { padding: 1px 5px; background: var(--panel-2); border: 1px solid var(--line); border-radius: 5px; font: 12px var(--mono); }
kbd { display: inline-block; padding: 0 6px; background: var(--panel-2); border: 1px solid var(--line); border-radius: 5px; font: 11px var(--mono); white-space: nowrap; }
</style>
