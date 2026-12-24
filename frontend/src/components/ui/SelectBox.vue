<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId } from 'vue'
import { moveIndex, placePopup, typeaheadIndex, type SelectOption } from '../../models/selectModel'
import ToolIcon from './ToolIcon.vue'

// A select in the look of the program (the native one cannot be themed). Behaves like a
// "select-only combobox": the button keeps the focus, the list is a listbox driven with
// aria-activedescendant. The list is teleported to <body> so that no scrolling panel clips it.
const props = defineProps<{ modelValue: string; options: SelectOption[]; id?: string; ariaLabel?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const uid = useId()
const button = ref<HTMLButtonElement>()
const list = ref<HTMLElement>()
const open = ref(false)
const active = ref(-1)
const style = ref<Record<string, string>>({})

const OPTION_HEIGHT = 34
const MAX_LIST = 260

const selected = computed(() => props.options.findIndex((o) => o.value === props.modelValue))
const shown = computed(() => props.options[selected.value]?.label ?? '')
const optionId = (i: number) => `${uid}-o${i}`

function place() {
  const el = button.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  const wanted = Math.min(MAX_LIST, props.options.length * OPTION_HEIGHT + 8)
  const { above, maxHeight } = placePopup(rect, window.innerHeight, wanted)
  style.value = {
    left: `${rect.left}px`,
    minWidth: `${rect.width}px`,
    maxHeight: `${maxHeight}px`,
    ...(above ? { bottom: `${window.innerHeight - rect.top + 4}px` } : { top: `${rect.bottom + 4}px` }),
  }
}

function reveal() {
  list.value?.querySelector<HTMLElement>(`[id="${optionId(active.value)}"]`)?.scrollIntoView({ block: 'nearest' })
}

// Closing helpers are registered while the list is open only.
function onOutside(e: MouseEvent) {
  const target = e.target as Node
  if (button.value?.contains(target) || list.value?.contains(target)) return
  close()
}
function onScrollOrResize(e: Event) {
  // Scrolling the list itself keeps it open; anything else moves the button away from it.
  if (e.target instanceof Node && list.value?.contains(e.target)) return
  close()
}

async function show() {
  if (open.value || props.options.length === 0) return
  active.value = selected.value >= 0 ? selected.value : 0
  place()
  open.value = true
  document.addEventListener('mousedown', onOutside, true)
  window.addEventListener('scroll', onScrollOrResize, true)
  window.addEventListener('resize', onScrollOrResize)
  await nextTick()
  reveal()
}

function close() {
  if (!open.value) return
  open.value = false
  document.removeEventListener('mousedown', onOutside, true)
  window.removeEventListener('scroll', onScrollOrResize, true)
  window.removeEventListener('resize', onScrollOrResize)
}

function pick(i: number) {
  const o = props.options[i]
  if (o && o.value !== props.modelValue) emit('update:modelValue', o.value)
  close()
  button.value?.focus()
}

// Enter and Space are handled on keydown; a click the browser still fires for them must not toggle again.
let byKey = false
function onKeyUp() {
  setTimeout(() => (byKey = false))
}
function onClick() {
  if (byKey) return
  if (open.value) close()
  else void show()
}

let typed = ''
let typedAt = 0

function onKey(e: KeyboardEvent) {
  if (e.ctrlKey || e.altKey || e.metaKey) return
  if (e.key === 'Enter' || e.key === ' ') byKey = true
  if (!open.value) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp' || e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      void show()
    }
    return
  }
  const n = props.options.length
  switch (e.key) {
    case 'ArrowDown':
      active.value = moveIndex(active.value, 1, n)
      break
    case 'ArrowUp':
      active.value = moveIndex(active.value, -1, n)
      break
    case 'PageDown':
      active.value = moveIndex(active.value, 6, n)
      break
    case 'PageUp':
      active.value = moveIndex(active.value, -6, n)
      break
    case 'Home':
      active.value = 0
      break
    case 'End':
      active.value = n - 1
      break
    case 'Enter':
    case ' ':
      pick(active.value)
      break
    case 'Escape':
      // The modal behind this list must not see the key: Escape closes the list only.
      e.stopPropagation()
      close()
      break
    case 'Tab':
      close()
      return
    default: {
      if (e.key.length !== 1) return
      const now = Date.now()
      typed = now - typedAt > 700 ? e.key : typed + e.key
      typedAt = now
      const i = typeaheadIndex(props.options, typed, active.value)
      if (i >= 0) active.value = i
    }
  }
  e.preventDefault()
  void nextTick(reveal)
}

onBeforeUnmount(close)
</script>

<template>
  <div class="sel">
  <button
    :id="id"
    ref="button"
    type="button"
    class="select field"
    role="combobox"
    aria-haspopup="listbox"
    :aria-expanded="open"
    :aria-controls="`${uid}-list`"
    :aria-activedescendant="open && active >= 0 ? optionId(active) : undefined"
    :aria-label="ariaLabel"
    @click="onClick"
    @keydown="onKey"
    @keyup="onKeyUp"
  >
    <span class="value">{{ shown }}</span>
    <ToolIcon class="chev" name="chevronDown" :size="14" />
  </button>
  <Teleport to="body">
    <ul v-if="open" :id="`${uid}-list`" ref="list" class="select-list" role="listbox" :style="style" :aria-label="ariaLabel">
      <li
        v-for="(o, i) in options"
        :id="optionId(i)"
        :key="o.value"
        role="option"
        class="opt"
        :class="{ active: i === active, selected: i === selected }"
        :aria-selected="i === selected"
        @mousemove="active = i"
        @click="pick(i)"
      >
        <span class="text">{{ o.label }}</span>
        <svg v-if="i === selected" class="tick" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>
      </li>
    </ul>
  </Teleport>
  </div>
</template>

<style scoped>
.sel { margin-top: 4px; }
.select {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  text-align: left;
  cursor: pointer;
}
.value { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.chev { flex: none; color: var(--muted); transition: transform .12s ease; }
.select[aria-expanded="true"] .chev { transform: rotate(180deg); }
.select[aria-expanded="true"] { border-color: var(--accent); }
.select:hover { border-color: var(--muted); }
.select[aria-expanded="true"]:hover { border-color: var(--accent); }

.select-list {
  animation: pop-in .12s var(--ease-out); transform-origin: top;
  position: fixed;
  z-index: 30;
  box-sizing: border-box;
  margin: 0;
  padding: 4px;
  overflow-y: auto;
  list-style: none;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--r-md);
  box-shadow: var(--shadow);
  color: var(--text);
  font: inherit;
}
.opt {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-height: 30px;
  padding: 5px 10px;
  border-radius: var(--r-sm);
  cursor: pointer;
}
.opt .text { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.opt.active { background: var(--panel-2); }
.opt.selected { color: var(--accent); font-weight: 600; }
.tick { flex: none; }
</style>
