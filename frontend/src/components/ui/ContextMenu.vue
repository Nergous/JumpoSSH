<script setup lang="ts">
// The one context menu of the window (sidebar servers, the "+" button). It is drawn on <body> with fixed
// coordinates, so no scrolling or clipping panel can cut it. Keys: arrows, Home/End, Enter/Space, Escape,
// Tab (closes). It closes on an outside click, scroll, resize and when the window loses focus.
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useContextMenu } from '../../composables/useContextMenu'
import { hostColorVar } from '../../models/hostColors'
import { firstSelectable, lastSelectable, nextSelectable, placeMenu, type MenuEntry } from '../../models/menuModel'

const { state, close, pressOutside } = useContextMenu()

const el = ref<HTMLElement>()
const pos = ref({ left: 0, top: 0 })
const active = ref(-1)
const rows = ref<HTMLElement[]>([])

function entries(): MenuEntry[] {
  return state.value?.entries ?? []
}

function focusRow(i: number) {
  active.value = i
  rows.value[i]?.focus()
}

/** Puts the menu where the pointer is, inside the window, then focuses the first entry. */
async function show() {
  if (!state.value) return
  pos.value = { left: state.value.x, top: state.value.y }
  active.value = -1
  await nextTick()
  const box = el.value
  if (!box || !state.value) return
  pos.value = placeMenu(state.value.x, state.value.y, box.offsetWidth, box.offsetHeight, window.innerWidth, window.innerHeight)
  focusRow(firstSelectable(entries()))
}

// A new menu, or a sub-list in the open one: place it and focus again.
watch(() => state.value?.entries, () => void show(), { flush: 'post' })

function run(e: MenuEntry) {
  if (e.disabled || e.separator) return
  if (!e.keepOpen) close()
  e.run?.()
}

function onKey(ev: KeyboardEvent) {
  const list = entries()
  const i = active.value
  if (ev.key === 'ArrowDown') focusRow(nextSelectable(list, i, 1))
  else if (ev.key === 'ArrowUp') focusRow(nextSelectable(list, i, -1))
  else if (ev.key === 'Home') focusRow(firstSelectable(list))
  else if (ev.key === 'End') focusRow(lastSelectable(list))
  else if (ev.key === 'Enter' || ev.key === ' ') {
    const e = list[i]
    if (e) run(e)
  } else if (ev.key === 'Escape') close(true)
  else if (ev.key === 'Tab') close(true)
  else return
  ev.preventDefault()
  ev.stopPropagation() // Escape must not also close a dialog behind the menu
}

function onOutsideDown(ev: Event) {
  if (!el.value?.contains(ev.target as Node)) pressOutside(ev.target as Node)
}
const onAway = () => close()
/** Scrolling of anything but the menu itself (its own list may scroll in a tiny window) closes it. */
function onScroll(ev: Event) {
  if (state.value && !el.value?.contains(ev.target as Node)) close()
}

onMounted(() => {
  document.addEventListener('mousedown', onOutsideDown, true)
  window.addEventListener('blur', onAway)
  window.addEventListener('resize', onAway)
  window.addEventListener('scroll', onScroll, true)
})
onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onOutsideDown, true)
  window.removeEventListener('blur', onAway)
  window.removeEventListener('resize', onAway)
  window.removeEventListener('scroll', onScroll, true)
})

</script>

<template>
  <Teleport to="body">
    <Transition name="pop">
    <ul
      v-if="state"
      ref="el"
      class="cmenu"
      role="menu"
      :aria-label="state.label || undefined"
      :style="{ left: `${pos.left}px`, top: `${pos.top}px` }"
      @keydown="onKey"
      @contextmenu.prevent
    >
      <template v-for="(e, i) in state.entries" :key="e.id">
        <li v-if="e.separator" class="sep" role="separator" />
        <li v-else role="none">
          <button
            :ref="(b) => { if (b) rows[i] = b as HTMLElement }"
            type="button"
            class="mi"
            :class="{ danger: e.danger, on: active === i }"
            :role="e.checked !== undefined ? 'menuitemcheckbox' : 'menuitem'"
            :aria-checked="e.checked"
            :aria-disabled="e.disabled || undefined"
            :tabindex="active === i ? 0 : -1"
            @mouseenter="e.disabled ? undefined : focusRow(i)"
            @click="run(e)"
          >
            <span class="check" aria-hidden="true">{{ e.checked ? '✓' : '' }}</span>
            <span v-if="e.swatch !== undefined" class="swatch" :class="{ empty: !hostColorVar(e.swatch) }" :style="{ background: hostColorVar(e.swatch) }" aria-hidden="true" />
            <span class="label">{{ e.label }}</span>
            <span v-if="e.hint" class="hint">{{ e.hint }}</span>
          </button>
        </li>
      </template>
    </ul>
    </Transition>
  </Teleport>
</template>

<style scoped>
.cmenu {
  animation: pop-in .12s var(--ease-out); transform-origin: top left;
  position: fixed;
  z-index: 60;
  min-width: 210px;
  max-width: 320px;
  max-height: calc(100vh - 12px);
  margin: 0;
  padding: 4px;
  overflow-y: auto;
  list-style: none;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--r-md);
  box-shadow: var(--shadow);
  font-size: 13px;
}
.sep { height: 1px; margin: 4px 6px; background: var(--line); }
.mi {
  display: flex; align-items: center; gap: 6px; width: 100%; padding: 6px 10px 6px 4px;
  background: none; border: none; border-radius: var(--r-sm); color: var(--text); text-align: left;
}
.mi.on { background: var(--panel-2); }
.mi:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.mi[aria-disabled='true'] { color: var(--muted); cursor: default; }
.mi.danger { color: var(--err); }
.check { flex: none; width: 16px; text-align: center; color: var(--accent); font-size: 12px; }
.swatch { flex: none; width: 12px; height: 12px; margin-right: 2px; border-radius: 50%; }
.swatch.empty { box-shadow: inset 0 0 0 1px var(--muted); }
.label { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.hint { flex: none; color: var(--muted); font-size: 11px; }
</style>
