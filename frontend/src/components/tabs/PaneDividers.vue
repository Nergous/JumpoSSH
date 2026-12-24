<script setup lang="ts">
// The lines between the panes of a tab. They can be dragged, moved with the arrow keys, and a double click
// makes all panes the same size again.
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSessions, type Tab } from '../../composables/useSessions'
import { dividersOf, evenOut, moveDivider, shareAt, type Divider } from '../../models/paneLayout'

const props = defineProps<{ tab: Tab }>()
const { t } = useI18n()
const { setLayout } = useSessions()

const lines = computed(() => dividersOf(props.tab.layout))
const KEY_STEP = 0.05

const pct = (n: number) => `${n * 100}%`
const place = (d: Divider) => ({ left: pct(d.x), top: pct(d.y), ...(d.direction === 'row' ? { height: pct(d.h) } : { width: pct(d.w) }) })

const ENDS = ['pointerup', 'pointercancel', 'lostpointercapture']

function start(e: PointerEvent, d: Divider) {
  if (e.button !== 0) return
  const el = e.currentTarget as HTMLElement
  const box = el.parentElement!.getBoundingClientRect()
  const length = (d.direction === 'row' ? box.width : box.height) * d.extent
  const at = (ev: PointerEvent) => (d.direction === 'row' ? ev.clientX : ev.clientY)
  const from = at(e)
  const before = props.tab.layout
  let last = before
  el.setPointerCapture?.(e.pointerId)
  const move = (ev: PointerEvent) => {
    if (props.tab.layout !== last || length <= 0) return // a pane came or went meanwhile
    setLayout(props.tab, moveDivider(before, d.path, d.index, (at(ev) - from) / length))
    last = props.tab.layout
  }
  const end = () => {
    el.removeEventListener('pointermove', move)
    for (const name of ENDS) el.removeEventListener(name, end)
  }
  el.addEventListener('pointermove', move)
  for (const name of ENDS) el.addEventListener(name, end)
}

function onKey(e: KeyboardEvent, d: Divider) {
  if (e.altKey || e.ctrlKey) return
  const [less, more] = d.direction === 'row' ? ['ArrowLeft', 'ArrowRight'] : ['ArrowUp', 'ArrowDown']
  const by = e.key === less ? -KEY_STEP : e.key === more ? KEY_STEP : 0
  if (!by) return
  e.preventDefault()
  setLayout(props.tab, moveDivider(props.tab.layout, d.path, d.index, by))
}
</script>

<template>
  <div
    v-for="d in lines"
    :key="`${d.path.join('.')}:${d.index}`"
    class="divider"
    :class="d.direction"
    :style="place(d)"
    role="separator"
    tabindex="0"
    :aria-orientation="d.direction === 'row' ? 'vertical' : 'horizontal'"
    :aria-label="t('split.resize')"
    :title="t('split.resizeHint')"
    :aria-valuenow="Math.round(shareAt(tab.layout, d.path, d.index) * 100)"
    aria-valuemin="0"
    aria-valuemax="100"
    @pointerdown.prevent="start($event, d)"
    @dblclick="setLayout(tab, evenOut(tab.layout))"
    @keydown="onKey($event, d)"
  />
</template>

<style scoped>
/* The line is thin, the area that takes the pointer is wider. */
.divider { position: absolute; z-index: 2; touch-action: none; }
.divider::before { content: ''; position: absolute; background: var(--line); transition: background-color .14s ease; }
.divider.row { width: 8px; margin-left: -4px; cursor: col-resize; }
.divider.row::before { left: 3px; width: 2px; top: 0; bottom: 0; }
.divider.column { height: 8px; margin-top: -4px; cursor: row-resize; }
.divider.column::before { top: 3px; height: 2px; left: 0; right: 0; }
.divider:hover::before, .divider:active::before, .divider:focus-visible::before { background: var(--accent); }
.divider:focus-visible { outline: none; }
</style>
