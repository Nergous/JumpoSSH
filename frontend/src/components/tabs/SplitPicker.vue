<script setup lang="ts">
// "New pane": splits the visible tab with the server of the focused pane or with another saved server.
// A search box with a list below it (the combobox pattern): the focus stays in the box, the arrow keys
// move through the list, Enter opens the pane, Escape closes.
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIdentity } from '../../composables/useIdentity'
import { useServers } from '../../composables/useServers'
import { MAX_PANES, useSessions, type SplitDirection } from '../../composables/useSessions'
import { addressOf } from '../../models/serverMenuModel'
import { moveRow, pickerRows, type PickerRow } from '../../models/splitPicker'

const props = defineProps<{ direction: SplitDirection }>()
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const { servers, groups } = useServers()
const { active, activePane, split } = useSessions()
const { identity, colorOf } = useIdentity()

const root = ref<HTMLElement>()
const input = ref<HTMLInputElement>()
const query = ref('')
const current = ref(0)
const direction = ref<SplitDirection>(props.direction)

/** A tab that is already split keeps its direction, so there is nothing to choose. */
const canChoose = computed(() => (active.value?.panes.length ?? 0) === 1)
const full = computed(() => (active.value?.panes.length ?? 0) >= MAX_PANES)
const list = computed(() => pickerRows(servers.value, groups.value, query.value, activePane.value?.server ?? null))
const rows = computed(() => list.value.rows)
const optionId = (i: number) => `split-opt-${i}`

watch(query, () => (current.value = 0))
// The tab was closed or filled up meanwhile (a hotkey, another window): nothing left to split.
watch(() => !active.value || full.value, (gone) => gone && emit('close'), { immediate: true })

function pick(row: PickerRow | undefined) {
  if (!row) return
  split(direction.value, row.server)
  emit('close')
}

async function onKey(e: KeyboardEvent) {
  // Home and End alone move the caret in the search box; with Ctrl they move through the list.
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp' || (e.ctrlKey && (e.key === 'Home' || e.key === 'End'))) {
    e.preventDefault()
    current.value = moveRow(current.value, rows.value.length, e.key)
    await nextTick()
    root.value?.querySelector(`#${optionId(current.value)}`)?.scrollIntoView({ block: 'nearest' })
  } else if (e.key === 'Enter') {
    e.preventDefault()
    pick(rows.value[current.value])
  } else if (e.key === 'Escape') {
    e.preventDefault()
    e.stopPropagation()
    emit('close')
  }
}

function onDocDown(e: MouseEvent) {
  const target = e.target as HTMLElement
  // The button that opened the picker closes it itself.
  if (root.value && !root.value.contains(target) && !target.closest('[data-split-picker-toggle]')) emit('close')
}

onMounted(() => {
  document.addEventListener('mousedown', onDocDown, true)
  input.value?.focus()
})
onBeforeUnmount(() => document.removeEventListener('mousedown', onDocDown, true))
</script>

<template>
  <div ref="root" class="pop" role="dialog" :aria-label="t('split.title')" @keydown.esc.stop="emit('close')">
    <header>
      <h3>{{ t('split.title') }}</h3>
      <div v-if="canChoose" class="dir" role="radiogroup" :aria-label="t('split.direction')">
        <label><input v-model="direction" type="radio" value="row"> {{ t('split.right') }}</label>
        <label><input v-model="direction" type="radio" value="column"> {{ t('split.down') }}</label>
      </div>
    </header>
    <input
      ref="input"
      v-model="query"
      class="field"
      type="search"
      role="combobox"
      aria-autocomplete="list"
      aria-expanded="true"
      aria-controls="split-list"
      :aria-activedescendant="rows.length ? optionId(current) : undefined"
      :placeholder="t('split.search')"
      :aria-label="t('split.search')"
      autocomplete="off"
      spellcheck="false"
      @keydown="onKey"
    >
    <ul id="split-list" class="list" role="listbox" :aria-label="t('split.list')">
      <li
        v-for="(row, i) in rows"
        :id="optionId(i)"
        :key="row.kind + row.server.id"
        class="row"
        :class="{ on: i === current }"
        role="option"
        :aria-selected="i === current"
        @mousemove="current = i"
        @click="pick(row)"
      >
        <span class="mark" :style="{ background: colorOf(row.server) }" aria-hidden="true" />
        <span class="text">
          <span class="name">{{ row.server.name }}</span>
          <span class="addr">{{ addressOf(row.server) }}</span>
        </span>
        <span v-if="identity(row.server).production" class="prod-chip">{{ t('identity.prodChip') }}</span>
        <span v-if="row.kind === 'same'" class="same">{{ t('split.same') }}</span>
      </li>
    </ul>
    <p v-if="rows.length === 0" class="note" role="status">{{ t('split.none') }}</p>
    <p v-else-if="list.hidden > 0" class="note">{{ t('split.more', { n: list.hidden }) }}</p>
  </div>
</template>

<style scoped>
.pop {
  animation: pop-in .14s var(--ease-out); transform-origin: top right;
  position: absolute; top: calc(100% + 4px); right: 0; z-index: 6; display: flex; flex-direction: column; gap: 8px;
  width: min(380px, 94vw); max-height: min(460px, 70vh); padding: 10px;
  background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-lg); box-shadow: var(--shadow); font-size: 13px;
}
header { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 12px; }
h3 { flex: 1; margin: 0; font-size: 14px; white-space: nowrap; }
.dir { display: flex; gap: 12px; color: var(--muted); font-size: 12px; }
.dir label { display: flex; align-items: center; gap: 5px; }
.list { flex: 1; min-height: 0; margin: 0; padding: 0; overflow-y: auto; list-style: none; }
.row { display: flex; align-items: center; gap: 8px; padding: 6px 8px; border-radius: var(--r-sm); cursor: pointer; }
.row.on { background: var(--panel-2); box-shadow: inset 0 0 0 1px var(--accent); }
.mark { flex: none; width: 3px; align-self: stretch; border-radius: 2px; }
.text { flex: 1; min-width: 0; display: flex; flex-direction: column; }
.name { overflow: hidden; font-weight: 500; text-overflow: ellipsis; white-space: nowrap; }
.addr { overflow: hidden; color: var(--muted); font-size: 12px; text-overflow: ellipsis; white-space: nowrap; }
.same { flex: none; color: var(--muted); font-size: 11px; }
.note { margin: 0; padding: 4px 8px; color: var(--muted); font-size: 12px; }
</style>