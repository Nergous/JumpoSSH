<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { hasWords } from '../../models/sidebarModel'
import ToolIcon from '../ui/ToolIcon.vue'

export interface EditorListItem {
  key: number
  label: string
  sub?: string
  /** What the search looks in. */
  search: string
  invalid?: boolean
}

const props = defineProps<{
  items: EditorListItem[]
  selected: number | null
  listLabel: string
  addLabel: string
  removeLabel: string
  emptyText: string
  searchLabel: string
}>()
const emit = defineEmits<{
  select: [key: number]
  add: []
  remove: []
  move: [delta: number]
}>()

const { t } = useI18n()
const list = ref<HTMLElement>()

const query = ref('')
const searching = computed(() => query.value.trim() !== '')
const found = computed(() => props.items.filter((i) => hasWords(i.search, query.value)))
/** The selected entry stays in the list while it is edited, even when it no longer matches the search. */
const kept = ref(props.selected)
const shown = computed(() => (searching.value ? props.items.filter((i) => i.key === kept.value || found.value.includes(i)) : props.items))

const index = () => shown.value.findIndex((i) => i.key === props.selected)
/** Where the selected entry was last seen in the list: its neighbour is next when it is deleted. */
let place = 0
watch(index, (i) => i >= 0 && (place = i), { immediate: true, flush: 'post' })

// A search selects its first match, unless the selected entry is one: the form shows what the list shows.
watch(query, () => {
  const list = found.value
  const key = list.some((i) => i.key === props.selected) ? props.selected : (list[0]?.key ?? null)
  kept.value = key
  if (key !== null && key !== props.selected) emit('select', key)
})
watch(() => props.selected, (key, before) => {
  const deleted = !props.items.some((i) => i.key === before)
  if (searching.value && deleted && !found.value.some((i) => i.key === key)) {
    // The neighbour in the whole list is hidden: go on with one that is shown.
    const next = found.value[Math.min(place, found.value.length - 1)]
    kept.value = next?.key ?? null
    if (next) emit('select', next.key)
    return
  }
  kept.value = key
})

function add() {
  query.value = ''
  emit('add')
}

/** The first Escape clears the search, the next one closes the editor. */
function onEscape(e: KeyboardEvent) {
  if (!query.value) return
  e.preventDefault()
  e.stopPropagation()
  query.value = ''
}

function enterList() {
  list.value?.querySelector<HTMLElement>('[tabindex="0"]')?.focus()
}

async function step(delta: number) {
  const next = shown.value[index() + delta]
  if (!next) return
  emit('select', next.key)
  await nextTick()
  list.value?.querySelector<HTMLElement>(`[data-key="${next.key}"]`)?.focus()
}

/** The Delete key: the focus goes to the entry that is selected next, so the key can be used again. */
async function removeHere() {
  if (index() < 0) return
  emit('remove')
  await nextTick()
  await nextTick() // a search may select another entry than the parent did
  enterList()
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    void step(1)
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    void step(-1)
  } else if (e.key === 'Delete') {
    e.preventDefault()
    void removeHere()
  }
}

defineExpose({
  /** Scrolls the selected entry into view (after adding or moving). */
  async reveal() {
    await nextTick()
    list.value?.querySelector<HTMLElement>('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' })
  },
})
</script>

<template>
  <div class="pane">
    <div class="tools">
      <button type="button" class="tool" :title="addLabel" :aria-label="addLabel" @click="add">+</button>
      <button type="button" class="tool" :title="searching ? t('editor.list.orderSearch') : t('editor.list.up')" :aria-label="t('editor.list.up')" :disabled="searching || index() <= 0" @click="emit('move', -1)">↑</button>
      <button type="button" class="tool" :title="searching ? t('editor.list.orderSearch') : t('editor.list.down')" :aria-label="t('editor.list.down')" :disabled="searching || index() < 0 || index() >= items.length - 1" @click="emit('move', 1)">↓</button>
      <button type="button" class="tool del" :title="removeLabel" :aria-label="removeLabel" :disabled="index() < 0" @click="emit('remove')"><ToolIcon name="trash" :size="15" /></button>
    </div>
    <div v-if="items.length" class="find">
      <input
        v-model="query"
        class="field"
        type="search"
        :placeholder="searchLabel"
        :aria-label="searchLabel"
        autocomplete="off"
        spellcheck="false"
        @keydown.esc="onEscape"
        @keydown.down.prevent="enterList"
      >
    </div>
    <div v-if="shown.length === 0" class="none" role="status">{{ items.length ? t('sidebar.noMatches') : emptyText }}</div>
    <div v-else ref="list" class="list" role="listbox" :aria-label="listLabel">
      <button
        v-for="item in shown"
        :key="item.key"
        type="button"
        role="option"
        class="item"
        :class="{ selected: item.key === selected }"
        :data-key="item.key"
        :aria-selected="item.key === selected"
        :tabindex="item.key === selected || (selected === null && item === shown[0]) ? 0 : -1"
        @click="emit('select', item.key)"
        @keydown="onKey"
      >
        <span class="text">
          <span class="label">{{ item.label }}</span>
          <span v-if="item.sub" class="sub">{{ item.sub }}</span>
        </span>
        <span v-if="item.invalid" class="mark" role="img" :title="t('editor.invalid')" :aria-label="t('editor.invalid')" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.pane { display: flex; flex-direction: column; min-height: 0; height: 100%; border: 1px solid var(--line); border-radius: var(--r-sm); background: var(--panel-2); }
.tools { display: flex; gap: 4px; padding: 6px; border-bottom: 1px solid var(--line); }
.tool {
  display: grid;
  place-items: center;
  width: 30px;
  height: 28px;
  padding: 0;
  background: none;
  border: 1px solid transparent;
  border-radius: var(--r-sm);
  color: var(--muted);
  font-size: 16px;
  line-height: 1;
}
.tool:hover:not(:disabled) { background: var(--panel); color: var(--text); }
.tool:disabled { opacity: .3; cursor: default; }
.tool.del:hover:not(:disabled) { color: var(--err); }
.find { flex: none; padding: 6px 6px 2px; }
.find .field { padding: 6px 9px; font-size: 12px; }
.list { flex: 1; overflow-y: auto; padding: 4px; }
.item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 7px 9px;
  background: none;
  border: 1px solid transparent;
  border-radius: var(--r-sm);
  text-align: left;
}
.item:hover { background: var(--panel); }
.item.selected { background: var(--panel); border-color: var(--accent); }
.item:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.text { display: flex; flex-direction: column; min-width: 0; flex: 1; }
.label, .sub { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.sub { color: var(--muted); font-size: 11px; }
.mark { flex: none; width: 8px; height: 8px; border-radius: 50%; background: var(--err); }
.none { padding: 12px; color: var(--muted); font-size: 12px; }
</style>
