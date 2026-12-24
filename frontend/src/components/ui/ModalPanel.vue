<script setup lang="ts">
// The frame of every dialog: dimmed backdrop, title, a close cross, a body and a row of buttons.
// A click on the backdrop and Escape close it (the parent decides what closing means), the edges and
// corners resize it, and it eases in and out. (A dialog is removed by whoever shows it, so there is no chance to wait for a
// leave transition: a copy of it fades out instead, see fadeOut.)
import { onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFocusTrap } from '../../composables/useFocusTrap'
import { useModalEscape } from '../../composables/useModalStack'
import { MODAL_MARGIN, resizeBy, sanitizeSize, type Edge, type ModalSize } from '../../models/modalSize'
import { readJson, writeJson } from '../../lib/storage'
import ToolIcon from './ToolIcon.vue'

const props = withDefaults(
  defineProps<{
    title: string
    width?: string
    /** A click outside the dialog closes it. Off for a dialog whose "close" is a real decision. */
    closeOnBackdrop?: boolean
    /** The size can be changed by dragging an edge or a corner. */
    resizable?: boolean
    /** Remembers the size the user chose under this name (kept between runs). */
    name?: string
    /** A question that needs an answer (role alertdialog). */
    alert?: boolean
    /** Stacking order: a question must stay above the dialog it interrupts. */
    level?: number
    /** Show the close cross. */
    closable?: boolean
  }>(),
  { width: 'min(1000px, 94vw)', closeOnBackdrop: true, resizable: true, name: '', alert: false, level: 5, closable: true },
)
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()

const scrim = ref<HTMLElement>()
const panel = ref<HTMLElement>()
useFocusTrap(panel)
useModalEscape(() => emit('close'))

function onBackdrop() {
  if (props.closeOnBackdrop) emit('close')
}

// --- size -------------------------------------------------------------------------------------------------------
const SIZES_KEY = 'jumpossh.modalSizes'
const EDGES: Edge[] = ['n', 's', 'e', 'w', 'ne', 'nw', 'se', 'sw']

function allSizes(): Record<string, unknown> {
  const raw = readJson(SIZES_KEY)
  return typeof raw === 'object' && raw !== null && !Array.isArray(raw) ? (raw as Record<string, unknown>) : {}
}

const size = ref<ModalSize | null>(props.name && props.resizable ? sanitizeSize(allSizes()[props.name]) : null)

function remember() {
  if (!props.name) return
  const all = allSizes()
  if (size.value) all[props.name] = size.value
  else delete all[props.name]
  writeJson(SIZES_KEY, all)
}

interface Drag {
  edge: Edge
  id: number
  x: number
  y: number
  start: ModalSize
  max: ModalSize
}
let drag: Drag | null = null

function startResize(e: PointerEvent, edge: Edge) {
  if (e.button !== 0 || !panel.value || !scrim.value) return
  const p = panel.value.getBoundingClientRect()
  const s = scrim.value.getBoundingClientRect()
  drag = {
    edge,
    id: e.pointerId,
    x: e.clientX,
    y: e.clientY,
    start: { w: p.width, h: p.height },
    max: { w: s.width - 2 * MODAL_MARGIN, h: s.height - 2 * MODAL_MARGIN },
  }
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  e.preventDefault()
}

function moveResize(e: PointerEvent) {
  if (!drag || e.pointerId !== drag.id) return
  size.value = resizeBy(drag.start, drag.edge, e.clientX - drag.x, e.clientY - drag.y, drag.max)
}

function endResize(e: PointerEvent) {
  if (!drag || e.pointerId !== drag.id) return
  drag = null
  remember()
}

/** A double click on an edge gives the dialog its own size back. */
function resetSize() {
  size.value = null
  remember()
}

/** Leaves a harmless copy of the dialog on the screen that fades out, whoever removes the dialog and however fast. */
function fadeOut() {
  const el = scrim.value
  if (!el?.isConnected) return
  const ghost = el.cloneNode(true) as HTMLElement
  ghost.classList.add('ghost')
  ghost.setAttribute('inert', '')
  ghost.setAttribute('aria-hidden', 'true')
  ghost.removeAttribute('id')
  document.body.appendChild(ghost)
  const remove = () => ghost.remove()
  ghost.addEventListener('animationend', (e) => e.target === ghost && remove())
  setTimeout(remove, 400)
}

onBeforeUnmount(() => {
  drag = null
  fadeOut()
})
</script>

<template>
  <div ref="scrim" class="scrim" :style="{ zIndex: level }" @mousedown.self="onBackdrop">
    <div
      ref="panel"
      class="panel"
      :class="{ sized: size }"
      :style="size ? { width: `${size.w}px`, height: `${size.h}px` } : { width }"
      :role="alert ? 'alertdialog' : 'dialog'"
      aria-modal="true"
      :aria-label="title"
    >
      <header><h2>{{ title }}</h2></header>
      <div class="body"><slot /></div>
      <footer v-if="$slots.footer"><slot name="footer" /></footer>
      <!-- Last in the tab order, so a dialog still starts on its own first field. -->
      <button v-if="closable" type="button" class="close" :title="t('modal.close')" :aria-label="t('modal.close')" @click="emit('close')">
        <ToolIcon name="close" :size="15" />
      </button>
      <template v-if="resizable">
        <div
          v-for="edge in EDGES"
          :key="edge"
          class="grip"
          :class="edge"
          aria-hidden="true"
          @pointerdown="startResize($event, edge)"
          @pointermove="moveResize"
          @pointerup="endResize"
          @pointercancel="endResize"
          @dblclick="resetSize"
        />
      </template>
    </div>
  </div>
</template>
<style scoped>
.scrim {
  position: fixed;
  inset: var(--titlebar-h) 0 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--scrim);
}
.panel {
  position: relative;
  /* MODAL_MARGIN (modalSize.ts) on each side */
  max-width: calc(100% - 32px);
  max-height: calc(100% - 32px);
  display: flex;
  flex-direction: column;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--r-lg);
  box-shadow: var(--shadow);
}
/* A dialog the user has sized: what is inside fills the panel instead of keeping its own height. */
.panel.sized { --modal-h: 100%; --modal-basis: 0px; }
header { flex: none; padding: 16px 48px 4px 20px; }
h2 { margin: 0; font-size: 16px; overflow-wrap: anywhere; }
.body { flex: 1 1 auto; min-height: 0; overflow-y: auto; padding: 8px 20px 12px; }
footer {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  padding: 12px 20px 16px;
  border-top: 1px solid var(--line);
}
.close {
  position: absolute;
  top: 10px;
  right: 10px;
  display: grid;
  place-items: center;
  width: 28px;
  height: 28px;
  padding: 0;
  background: none;
  border: none;
  border-radius: var(--r-sm);
  color: var(--muted);
}
.close:hover { background: var(--panel-2); color: var(--text); }

/* Resize handles: a thin strip on every edge and a square on every corner, partly over the border. */
.grip { position: absolute; z-index: 1; touch-action: none; }
.grip.n, .grip.s { left: 10px; right: 10px; height: 8px; cursor: ns-resize; }
.grip.e, .grip.w { top: 10px; bottom: 10px; width: 8px; cursor: ew-resize; }
.grip.n { top: -4px; }
.grip.s { bottom: -4px; }
.grip.e { right: -4px; }
.grip.w { left: -4px; }
.grip.ne, .grip.nw, .grip.se, .grip.sw { width: 14px; height: 14px; }
.grip.ne { top: -5px; right: -5px; cursor: nesw-resize; }
.grip.sw { bottom: -5px; left: -5px; cursor: nesw-resize; }
.grip.nw { top: -5px; left: -5px; cursor: nwse-resize; }
.grip.se { bottom: -5px; right: -5px; cursor: nwse-resize; }

/* The backdrop fades in, the dialog rises a little and grows into place; leaving does it backwards (see fadeOut). */
.scrim { animation: fade-in .16s ease; }
.panel { animation: panel-in .2s var(--ease-out); }
@keyframes panel-in { from { opacity: 0; transform: translateY(10px) scale(.97); } }
@keyframes scrim-out { to { opacity: 0; } }
@keyframes panel-out { to { opacity: 0; transform: translateY(6px) scale(.98); } }
.scrim.ghost { pointer-events: none; animation: scrim-out .14s ease forwards; }
.scrim.ghost .panel { animation: panel-out .14s ease forwards; }
</style>