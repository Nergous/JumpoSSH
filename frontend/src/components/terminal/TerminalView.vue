<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useAppearance } from '../../composables/useAppearance'
import { useHotkeys } from '../../composables/useHotkeys'
import { safeFit, type Pane } from '../../composables/useSessions'
import { useTerminalSearch } from '../../composables/useTerminalSearch'
import { useTerminalSettings } from '../../composables/useTerminalSettings'
import { copySelection, pasteInto, searchAddonOf, setHardwareRendering } from '../../terminal/terminal'
import { attachCursor, type CursorOverlay } from '../../terminal/cursor'
import { useTheme } from '../../composables/useTheme'
import { TERM_THEMES } from '../../models/themes'
import TerminalSearch from './TerminalSearch.vue'

const props = defineProps<{ pane: Pane; visible: boolean; focused: boolean }>()

const root = ref<HTMLElement>()
let observer: ResizeObserver | undefined

const { fontSize, hardware } = useTerminalSettings()
const { current: look } = useAppearance()
const { themeId } = useTheme()
let cursor: CursorOverlay | undefined
const search = useTerminalSearch(() => searchAddonOf(props.pane.term))

// The search shortcut belongs to the focused pane of the visible tab; every pane listens, one answers.
useHotkeys({
  'terminal.search': () => {
    if (props.visible && props.focused) search.show()
  },
})

function closeSearch() {
  search.close()
  props.pane.term.focus()
}

/** WebGL only while the pane is on screen: browsers allow about 16 contexts. */
function syncRenderer() {
  setHardwareRendering(props.pane.term, props.visible && hardware.value)
}

async function show() {
  await nextTick()
  syncRenderer()
  safeFit(props.pane)
  if (props.focused && !search.open.value) props.pane.term.focus()
}

onMounted(() => {
  const el = root.value!
  // A pane that moved to another tab brings its terminal along: open() does nothing the second time.
  if (props.pane.term.element) el.appendChild(props.pane.term.element)
  else props.pane.term.open(el)
  props.pane.term.options.fontSize = fontSize.value
  cursor = attachCursor(props.pane.term, () => look.value)
  cursor.update()
  // Fit whenever the visible terminal changes size (window resize, sidebar, split, file manager, first layout).
  observer = new ResizeObserver(() => {
    if (props.visible) safeFit(props.pane)
  })
  observer.observe(el)
  if (props.visible) void show()
})

onBeforeUnmount(() => {
  observer?.disconnect()
  cursor?.dispose()
  search.dispose()
  setHardwareRendering(props.pane.term, false)
})

watch(
  () => [props.visible, props.focused] as const,
  ([visible]) => {
    if (visible) void show()
    else syncRenderer()
  },
)

watch(hardware, syncRenderer)
watch(look, () => cursor?.update())

// The font size applies live to every open terminal, hidden ones included (they refit when shown).
watch(fontSize, (size) => {
  props.pane.term.options.fontSize = size
  if (props.visible) safeFit(props.pane)
})

function onContextMenu() {
  // Right click: copy the selection, or paste when nothing is selected.
  if (props.pane.term.hasSelection()) void copySelection(props.pane.term)
  else void pasteInto(props.pane.term)
}
</script>

<template>
  <div ref="root" class="term" :style="{ '--cursor': TERM_THEMES[themeId].cursor }" @contextmenu.prevent="onContextMenu" />
  <TerminalSearch
    v-if="search.open.value"
    v-model:query="search.query.value"
    v-model:case-sensitive="search.caseSensitive.value"
    v-model:regex="search.regex.value"
    :status="search.status.value"
    :index="search.resultIndex.value"
    :count="search.resultCount.value"
    :focus-tick="search.focusTick.value"
    @next="search.next"
    @prev="search.prev"
    @close="closeSearch"
  />
</template>

<style scoped>
.term {
  position: absolute;
  inset: 0;
  overflow: hidden;
  background: var(--term-fill);
}
/* The padding must sit on .xterm itself: FitAddon subtracts only the padding of that element,
   so padding on this container made the grid 12px taller than the box and hid the last row. */
.term :deep(.xterm) {
  height: 100%;
  padding: 8px 6px 4px 10px;
}
/* The cursor with effects (terminal/cursor.ts). Half transparent: the letter under it stays readable. */
.term :deep(.cursor-fx) { position: absolute; inset: 0; z-index: 4; overflow: visible; pointer-events: none; }
.term :deep(.cursor-fx i) { position: absolute; top: 0; left: 0; }
.term :deep(.cursor-fx .self) { box-shadow: inset 0 0 0 1px var(--cursor); }
.term :deep(.cursor-fx.focused .self)::before { content: ''; position: absolute; inset: 0; background: var(--cursor); opacity: .55; }
.term :deep(.cursor-fx.focused[data-shape='bar'] .self) { box-shadow: none; }
.term :deep(.cursor-fx.focused[data-shape='underline'] .self) { box-shadow: none; }
.term :deep(.cursor-fx.focused[data-shape='bar'] .self)::before { right: auto; width: 2px; opacity: 1; }
.term :deep(.cursor-fx.focused[data-shape='underline'] .self)::before { top: auto; height: 2px; opacity: 1; }
.term :deep(.cursor-fx.focused[data-beat='a'] .self) { animation: blink-a 1.1s step-end .5s infinite; }
.term :deep(.cursor-fx.focused[data-beat='b'] .self) { animation: blink-b 1.1s step-end .5s infinite; }
.term :deep(.cursor-fx.smooth .self) { transition: transform .09s ease-out; }
.term :deep(.cursor-fx.glow.focused .self)::after { content: ''; position: absolute; inset: 0; border-radius: 2px; box-shadow: 0 0 12px 3px var(--cursor); opacity: .55; }
.term :deep(.cursor-fx .trail) { display: none; background: var(--cursor); border-radius: 2px; opacity: .22; }
.term :deep(.cursor-fx.trails.focused .trail) { display: block; }
.term :deep(.cursor-fx .near) { transition: transform .17s ease-out; }
.term :deep(.cursor-fx .far) { opacity: .12; transition: transform .28s ease-out; }
@media (prefers-reduced-motion: reduce) { .term :deep(.cursor-fx.trails.focused .trail) { display: none; } }
</style>
