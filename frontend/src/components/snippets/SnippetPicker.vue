<script setup lang="ts">
// The list of saved commands under the button of the tab bar. A search box with a list below it (the combobox
// pattern, as in SplitPicker.vue): Enter sends, Ctrl+Enter opens the dialog to choose the panes first.
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSessions } from '../../composables/useSessions'
import { useSnippets } from '../../composables/useSnippets'
import { textOf } from '../../models/snippetModel'
import { moveRow } from '../../models/splitPicker'
import type { Snippet } from '../../types'

const { t } = useI18n()
const { list, offered, pickerOpen, openManager, record, start } = useSnippets()
const { active, activePane } = useSessions()

const root = ref<HTMLElement>()
const input = ref<HTMLInputElement>()
const query = ref('')
const current = ref(0)
const rows = computed(() => offered(query.value))
const optionId = (i: number) => `snippet-opt-${i}`

watch(query, () => (current.value = 0))
watch(active, (tab) => !tab && close())

function close(refocus = false) {
  pickerOpen.value = false
  if (refocus) activePane.value?.term.focus()
}

function pick(s: Snippet | undefined, choose: boolean) {
  if (s) start(s, choose)
}

async function onKey(e: KeyboardEvent) {
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp' || (e.ctrlKey && (e.key === 'Home' || e.key === 'End'))) {
    e.preventDefault()
    current.value = moveRow(current.value, rows.value.length, e.key)
    await nextTick()
    root.value?.querySelector(`#${optionId(current.value)}`)?.scrollIntoView({ block: 'nearest' })
  } else if (e.key === 'Enter') {
    e.preventDefault()
    pick(rows.value[current.value], e.ctrlKey)
  }
}

function onDocDown(e: MouseEvent) {
  const target = e.target as HTMLElement
  // The button that opened the list closes it itself.
  if (root.value && !root.value.contains(target) && !target.closest('[data-snippet-picker-toggle]')) close()
}

onMounted(() => {
  document.addEventListener('mousedown', onDocDown, true)
  input.value?.focus()
})
onBeforeUnmount(() => document.removeEventListener('mousedown', onDocDown, true))
</script>

<template>
  <div ref="root" class="pop" role="dialog" :aria-label="t('snippets.title')" @keydown.esc.stop.prevent="close(true)">
    <header>
      <h3>{{ t('snippets.title') }}</h3>
      <button type="button" class="btn small rec" :title="t('macros.recordTitle')" @click="record">{{ t('macros.record') }}</button>
      <button type="button" class="btn small" @click="openManager()">{{ t('snippets.manage') }}</button>
    </header>
    <input
      ref="input"
      v-model="query"
      class="field"
      type="search"
      role="combobox"
      aria-autocomplete="list"
      aria-expanded="true"
      aria-controls="snippet-list"
      :aria-activedescendant="rows.length ? optionId(current) : undefined"
      :placeholder="t('snippets.search')"
      :aria-label="t('snippets.search')"
      autocomplete="off"
      spellcheck="false"
      @keydown="onKey"
    >
    <ul id="snippet-list" class="list" role="listbox" :aria-label="t('snippets.title')">
      <li
        v-for="(s, i) in rows"
        :id="optionId(i)"
        :key="s.id"
        class="row"
        :class="{ on: i === current }"
        role="option"
        :aria-selected="i === current"
        @mousemove="current = i"
        @click="pick(s, $event.ctrlKey)"
      >
        <span class="text">
          <span class="name">{{ s.name }}</span>
          <code class="cmd">{{ textOf(s).split('\n')[0] }}</code>
        </span>
        <span class="how">{{ s.steps.length ? t('macros.label') : s.run ? t('snippets.runs') : t('snippets.pastes') }}</span>
      </li>
    </ul>
    <p v-if="rows.length === 0" class="note" role="status">{{ list.length === 0 ? t('snippets.empty') : t('snippets.none') }}</p>
    <p v-else class="note">{{ t('snippets.keysHint') }}</p>
  </div>
</template>

<style scoped>
.pop {
  animation: pop-in .14s var(--ease-out); transform-origin: top right;
  position: absolute; top: calc(100% + 4px); right: 0; z-index: 6; display: flex; flex-direction: column; gap: 8px;
  width: min(420px, 94vw); max-height: min(480px, 70vh); padding: 10px;
  background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-lg); box-shadow: var(--shadow); font-size: 13px;
}
header { display: flex; align-items: center; gap: 12px; }
h3 { flex: 1; margin: 0; font-size: 14px; }
.btn.small { padding: 2px 10px; font-size: 12px; }
.list { flex: 1; min-height: 0; margin: 0; padding: 0; overflow-y: auto; list-style: none; }
.row { display: flex; align-items: center; gap: 8px; padding: 6px 8px; border-radius: var(--r-sm); cursor: pointer; }
.row.on { background: var(--panel-2); box-shadow: inset 0 0 0 1px var(--accent); }
.text { flex: 1; min-width: 0; display: flex; flex-direction: column; }
.name { overflow: hidden; font-weight: 500; text-overflow: ellipsis; white-space: nowrap; }
.cmd { overflow: hidden; color: var(--muted); font-size: 12px; text-overflow: ellipsis; white-space: nowrap; }
.how { flex: none; color: var(--muted); font-size: 11px; }
.note { margin: 0; padding: 4px 8px; color: var(--muted); font-size: 12px; }
</style>
