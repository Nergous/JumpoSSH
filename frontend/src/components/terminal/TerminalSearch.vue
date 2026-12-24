<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SearchStatus } from '../../composables/useTerminalSearch'
import ToolIcon from '../ui/ToolIcon.vue'

const props = defineProps<{
  status: SearchStatus
  index: number
  count: number
  /** Changes whenever the input must take the focus (the hotkey was pressed again). */
  focusTick: number
}>()
const query = defineModel<string>('query', { required: true })
const caseSensitive = defineModel<boolean>('caseSensitive', { required: true })
const regex = defineModel<boolean>('regex', { required: true })
const emit = defineEmits<{ next: []; prev: []; close: [] }>()
const { t } = useI18n()

const input = ref<HTMLInputElement>()

const info = computed(() => {
  switch (props.status) {
    case 'invalid': return t('termx.search.invalid')
    case 'none': return t('termx.search.none')
    case 'many': return t('termx.search.many')
    case 'count': return t('termx.search.count', { index: props.index + 1, count: props.count })
    default: return ''
  }
})

function focusInput() {
  input.value?.focus()
  input.value?.select()
}

onMounted(focusInput)
watch(() => props.focusTick, () => void nextTick(focusInput))

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    e.preventDefault()
    e.stopPropagation()
    emit('close')
  } else if (e.key === 'Enter') {
    e.preventDefault()
    if (e.shiftKey) emit('prev')
    else emit('next')
  }
}
</script>

<template>
  <div class="tsearch" role="search" :aria-label="t('termx.search.label')" @keydown="onKeydown" @mousedown.stop @contextmenu.stop>
    <input
      ref="input"
      v-model="query"
      class="q"
      :class="{ bad: status === 'invalid' }"
      type="text"
      spellcheck="false"
      autocomplete="off"
      :placeholder="t('termx.search.placeholder')"
      :aria-label="t('termx.search.label')"
      :aria-invalid="status === 'invalid'"
    >
    <span class="info" aria-live="polite">{{ info }}</span>
    <button type="button" class="opt" :class="{ on: caseSensitive }" :aria-pressed="caseSensitive" :title="t('termx.search.matchCase')" :aria-label="t('termx.search.matchCase')" @click="caseSensitive = !caseSensitive">Aa</button>
    <button type="button" class="opt" :class="{ on: regex }" :aria-pressed="regex" :title="t('termx.search.regex')" :aria-label="t('termx.search.regex')" @click="regex = !regex">.*</button>
    <button type="button" class="ib" :disabled="!query" :title="t('termx.search.prev')" :aria-label="t('termx.search.prev')" @click="emit('prev')">
      <ToolIcon name="chevronDown" :size="14" class="up" />
    </button>
    <button type="button" class="ib" :disabled="!query" :title="t('termx.search.next')" :aria-label="t('termx.search.next')" @click="emit('next')">
      <ToolIcon name="chevronDown" :size="14" />
    </button>
    <button type="button" class="ib" :title="t('termx.search.close')" :aria-label="t('termx.search.close')" @click="emit('close')">
      <ToolIcon name="close" :size="14" />
    </button>
  </div>
</template>

<style scoped>
.tsearch {
  animation: pop-in .14s var(--ease-out); transform-origin: top right;
  position: absolute;
  top: 8px;
  right: 18px;
  z-index: 5;
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 6px;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--r-sm);
  box-shadow: 0 4px 14px rgb(0 0 0 / 35%);
  font-size: 12px;
}
.q { width: 190px; padding: 3px 6px; background: var(--panel-2); border: 1px solid var(--line); border-radius: 5px; color: var(--text); font: 12px var(--mono); }
.q:focus { border-color: var(--accent); outline: none; }
.q.bad { border-color: var(--err); }
.info { min-width: 64px; padding: 0 4px; color: var(--muted); white-space: nowrap; text-align: right; }
.opt { padding: 2px 6px; background: none; border: 1px solid transparent; border-radius: 5px; color: var(--muted); font: 11px var(--mono); }
.opt:hover { background: var(--panel-2); color: var(--text); }
.opt.on { border-color: var(--accent); color: var(--accent); }
.ib { display: grid; place-items: center; width: 22px; height: 22px; padding: 0; background: none; border: none; border-radius: 5px; color: var(--muted); }
.ib:hover:not(:disabled) { background: var(--panel-2); color: var(--text); }
.ib:disabled { opacity: .4; }
.up { transform: rotate(180deg); }
</style>
