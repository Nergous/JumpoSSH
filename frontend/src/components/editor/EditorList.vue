<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'

export interface EditorListItem {
  key: number
  label: string
  sub?: string
  invalid?: boolean
}

const props = defineProps<{
  items: EditorListItem[]
  selected: number | null
  listLabel: string
  addLabel: string
  removeLabel: string
  emptyText: string
}>()
const emit = defineEmits<{
  select: [key: number]
  add: []
  remove: []
  move: [delta: number]
}>()

const { t } = useI18n()
const list = ref<HTMLElement>()

const index = () => props.items.findIndex((i) => i.key === props.selected)

async function step(delta: number) {
  const next = props.items[index() + delta]
  if (!next) return
  emit('select', next.key)
  await nextTick()
  list.value?.querySelector<HTMLElement>(`[data-key="${next.key}"]`)?.focus()
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    void step(1)
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    void step(-1)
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
      <button type="button" class="tool" :title="addLabel" :aria-label="addLabel" @click="emit('add')">+</button>
      <button type="button" class="tool" :title="t('editor.list.up')" :aria-label="t('editor.list.up')" :disabled="index() <= 0" @click="emit('move', -1)">↑</button>
      <button type="button" class="tool" :title="t('editor.list.down')" :aria-label="t('editor.list.down')" :disabled="index() < 0 || index() >= items.length - 1" @click="emit('move', 1)">↓</button>
      <button type="button" class="tool del" :title="removeLabel" :aria-label="removeLabel" :disabled="index() < 0" @click="emit('remove')">×</button>
    </div>
    <div v-if="items.length === 0" class="none">{{ emptyText }}</div>
    <div v-else ref="list" class="list" role="listbox" :aria-label="listLabel">
      <button
        v-for="item in items"
        :key="item.key"
        type="button"
        role="option"
        class="item"
        :class="{ selected: item.key === selected }"
        :data-key="item.key"
        :aria-selected="item.key === selected"
        :tabindex="item.key === selected || (selected === null && item === items[0]) ? 0 : -1"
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
