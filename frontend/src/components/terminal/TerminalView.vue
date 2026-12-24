<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useHotkeys } from '../../composables/useHotkeys'
import { safeFit, type Pane } from '../../composables/useSessions'
import { useTerminalSearch } from '../../composables/useTerminalSearch'
import { useTerminalSettings } from '../../composables/useTerminalSettings'
import { copySelection, pasteInto, searchAddonOf, setHardwareRendering } from '../../terminal/terminal'
import TerminalSearch from './TerminalSearch.vue'

const props = defineProps<{ pane: Pane; visible: boolean; focused: boolean }>()

const root = ref<HTMLElement>()
let observer: ResizeObserver | undefined

const { fontSize, hardware } = useTerminalSettings()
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
  props.pane.term.open(el)
  props.pane.term.options.fontSize = fontSize.value
  // Fit whenever the visible terminal changes size (window resize, sidebar, split, file manager, first layout).
  observer = new ResizeObserver(() => {
    if (props.visible) safeFit(props.pane)
  })
  observer.observe(el)
  if (props.visible) void show()
})

onBeforeUnmount(() => {
  observer?.disconnect()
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
  <div ref="root" class="term" @contextmenu.prevent="onContextMenu" />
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
  background: var(--term-bg);
}
/* The padding must sit on .xterm itself: FitAddon subtracts only the padding of that element,
   so padding on this container made the grid 12px taller than the box and hid the last row. */
.term :deep(.xterm) {
  height: 100%;
  padding: 8px 6px 4px 10px;
}
</style>
