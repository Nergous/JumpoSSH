<script setup lang="ts">
// The listing of the SFTP panel: sortable columns, the windowed list of rows with keyboard control,
// and the inline editors (rename, new folder). The context menu belongs to the panel: this component
// only says where it was asked for.
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSftpPanel } from '../../composables/sftp/panel'
import { formatDate, formatSize, windowRange } from '../../models/sftpUtils'
import type { SftpEntry } from '../../types'
import SftpIcon from './SftpIcon.vue'

const emit = defineEmits<{
  /** A context menu is asked for at a point of the window: over a row (the selection) or over the blank area. */
  menu: [clientX: number, clientY: number, target: 'row' | 'blank']
  /** Ctrl+L: the path is to be typed. */
  editPath: []
}>()

const { t } = useI18n()
const s = useSftpPanel()
const uid = useId()
const listEl = ref<HTMLElement>()

function focus() {
  void nextTick(() => listEl.value?.focus({ preventScroll: true }))
}

defineExpose({ focus })

// --- list (windowed: only the rows near the viewport are in the DOM) --------------------------

const ROW_HEIGHT = 28
const scrollTop = ref(0)
const viewHeight = ref(560)

const win = computed(() => windowRange(s.visible.length, scrollTop.value, viewHeight.value, ROW_HEIGHT))
const rows = computed(() => s.visible.slice(win.value.start, win.value.end).map((entry, k) => ({ entry, index: win.value.start + k })))

const cursorIndex = computed(() => s.rowIndex.get(s.cursor) ?? -1)
const cursorEntry = computed(() => s.visible[cursorIndex.value])
const activeId = computed(() => (cursorIndex.value >= 0 ? rowId(cursorIndex.value) : undefined))

function rowId(i: number) {
  return `${uid}-r${i}`
}

function measure() {
  const el = listEl.value
  if (!el) return
  scrollTop.value = el.scrollTop
  if (el.clientHeight > 0) viewHeight.value = el.clientHeight
}

/** Scrolls so the cursor row is inside the viewport (works for rows that are not rendered yet). */
function revealCursor() {
  const el = listEl.value
  const i = cursorIndex.value
  if (!el || i < 0) return
  const top = i * ROW_HEIGHT
  if (top < el.scrollTop) el.scrollTop = top
  else if (el.clientHeight > 0 && top + ROW_HEIGHT > el.scrollTop + el.clientHeight) el.scrollTop = top + ROW_HEIGHT - el.clientHeight
  scrollTop.value = el.scrollTop
}

watch(() => s.cursor, () => void nextTick(revealCursor))
// A different directory starts at the top.
watch(() => s.path, () => {
  if (listEl.value) listEl.value.scrollTop = 0
  scrollTop.value = 0
})

function onRowClick(e: MouseEvent, entry: SftpEntry) {
  s.select(entry, { ctrl: e.ctrlKey || e.metaKey, shift: e.shiftKey })
}

function onListKey(e: KeyboardEvent) {
  if (e.target !== e.currentTarget) return // typing in an inline editor
  const mod = e.ctrlKey || e.metaKey
  const last = s.visible.length - 1
  const page = Math.max(1, Math.floor(viewHeight.value / ROW_HEIGHT) - 1)
  const handled = (fn: () => void) => {
    e.preventDefault()
    fn()
  }
  switch (e.key) {
    case 'ArrowDown': return handled(() => s.moveCursor(1, e.shiftKey))
    case 'ArrowUp': return handled(() => s.moveCursor(-1, e.shiftKey))
    case 'PageDown': return handled(() => s.moveCursor(page, e.shiftKey))
    case 'PageUp': return handled(() => s.moveCursor(-page, e.shiftKey))
    case 'Home': return handled(() => s.moveTo(0, e.shiftKey))
    case 'End': return handled(() => s.moveTo(last, e.shiftKey))
    case 'ArrowLeft': if (e.altKey) return handled(() => void s.goBack()); break
    case 'ArrowRight': if (e.altKey) return handled(() => void s.goForward()); break
    case 'Enter': return handled(() => {
      const entry = cursorEntry.value
      if (entry) void s.openEntry(entry)
    })
    case ' ': return handled(() => {
      const entry = cursorEntry.value
      if (entry) s.select(entry, { ctrl: true })
    })
    case 'Delete': return handled(() => s.requestRemove())
    case 'F2': return handled(() => s.startRename())
    case 'F5': return handled(() => void s.refresh())
    case 'Backspace': return handled(() => void s.goUp())
    case 'Escape': return handled(() => s.clearSelection())
    case 'ContextMenu': return handled(() => openMenuAtCursor())
    case 'F10': if (e.shiftKey) return handled(() => openMenuAtCursor()); break
    case 'a': case 'A': if (mod) return handled(() => s.selectAll()); break
    case 'l': case 'L': if (mod) return handled(() => emit('editPath')); break
  }
}

// --- inline editors (rename, new folder) ---------------------------------------------------

function focusEdit(el: unknown, isDir = true) {
  if (!(el instanceof HTMLInputElement)) return
  void nextTick(() => {
    el.focus()
    const dot = el.value.lastIndexOf('.')
    el.setSelectionRange(0, !isDir && dot > 0 ? dot : el.value.length)
  })
}

function leaveEdit() {
  s.cancelEdit()
  focus()
}

async function onRenameDone() {
  await s.commitRename()
  if (!s.renaming) focus()
}

async function onRenameBlur() {
  if (!s.renaming) return
  await s.commitRename()
  if (s.renaming) s.cancelEdit()
}

async function onMkdirDone() {
  await s.commitMkdir()
  if (!s.creating) focus()
}

async function onMkdirBlur() {
  if (!s.creating) return
  await s.commitMkdir()
  if (s.creating) s.cancelEdit()
}

// --- context menu ----------------------------------------------------------------------------

function openMenu(e: MouseEvent, target: 'row' | 'blank', entry?: SftpEntry) {
  if (entry && !s.selected.has(entry.path)) s.select(entry)
  else if (entry) s.cursor = entry.path
  emit('menu', e.clientX, e.clientY, target)
}

function openMenuAtCursor() {
  const row = activeId.value ? document.getElementById(activeId.value) : null
  const box = (row ?? listEl.value)?.getBoundingClientRect()
  if (!box) return
  if (row && s.selectedEntries.length) emit('menu', box.left + 24, box.bottom, 'row')
  else emit('menu', box.left + 24, box.top + 8, 'blank')
}

// --- lifecycle -------------------------------------------------------------------------------

let resizeObserver: ResizeObserver | undefined

onMounted(() => {
  if (listEl.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(measure)
    resizeObserver.observe(listEl.value)
  }
  measure()
})

onBeforeUnmount(() => resizeObserver?.disconnect())

const columns = [
  { key: 'name', label: 'sftp.columns.name' },
  { key: 'size', label: 'sftp.columns.size' },
  { key: 'date', label: 'sftp.columns.modified' },
] as const
</script>

<template>
  <div class="table">
    <div class="loadbar" :class="{ on: s.loading }" aria-hidden="true" />
    <div class="cols">
      <button
        v-for="c in columns"
        :key="c.key"
        type="button"
        class="col"
        :class="[`c-${c.key}`, { active: s.sortKey === c.key }]"
        :title="t('sftp.sortBy', { column: t(c.label) })"
        :aria-label="t('sftp.sortBy', { column: t(c.label) })"
        @click="s.setSort(c.key)"
      >
        <span>{{ t(c.label) }}</span>
        <SftpIcon v-if="s.sortKey === c.key" :name="s.sortDir === 'asc' ? 'chevron-up' : 'chevron-down'" :size="12" />
      </button>
      <span class="col static c-mode">{{ t('sftp.columns.mode') }}</span>
    </div>

    <div
      ref="listEl"
      class="list"
      role="listbox"
      tabindex="0"
      aria-multiselectable="true"
      :aria-label="t('sftp.list.label', { path: s.path })"
      :aria-activedescendant="activeId"
      @keydown="onListKey"
      @scroll.passive="measure"
      @mousedown.self="s.clearSelection()"
      @contextmenu.self.prevent="openMenu($event, 'blank')"
    >
      <div v-if="s.creating" class="row editing" role="presentation">
        <div class="cell c-name">
          <SftpIcon name="folder" class="ico dir" />
          <div class="edit">
            <input
              :ref="(el) => focusEdit(el)"
              v-model="s.creating.text"
              class="field edit-input"
              type="text"
              spellcheck="false"
              autocomplete="off"
              :aria-label="t('sftp.list.newFolderInput')"
              :aria-invalid="!!s.editError"
              @keydown.enter.prevent="onMkdirDone"
              @keydown.esc.prevent.stop="leaveEdit"
              @blur="onMkdirBlur"
              @click.stop
            >
            <span v-if="s.editError" class="edit-error" role="alert">{{ s.editError }}</span>
          </div>
        </div>
      </div>

      <div v-if="win.before" class="spacer" :style="{ height: `${win.before}px` }" aria-hidden="true" />
      <div
        v-for="r in rows"
        :id="rowId(r.index)"
        :key="r.entry.path"
        class="row"
        :class="{ selected: s.selected.has(r.entry.path), cursor: s.cursor === r.entry.path }"
        role="option"
        :aria-selected="s.selected.has(r.entry.path)"
        :aria-posinset="r.index + 1"
        :aria-setsize="s.visible.length"
        @click="onRowClick($event, r.entry)"
        @dblclick="s.openEntry(r.entry)"
        @contextmenu.prevent.stop="openMenu($event, 'row', r.entry)"
      >
        <div class="cell c-name">
          <SftpIcon :name="r.entry.isDir ? 'folder' : 'file'" class="ico" :class="{ dir: r.entry.isDir }" />
          <div v-if="s.renaming?.path === r.entry.path" class="edit">
            <input
              :ref="(el) => focusEdit(el, r.entry.isDir)"
              v-model="s.renaming.text"
              class="field edit-input"
              type="text"
              spellcheck="false"
              autocomplete="off"
              :aria-label="t('sftp.list.renameInput', { name: r.entry.name })"
              :aria-invalid="!!s.editError"
              @keydown.enter.prevent="onRenameDone"
              @keydown.esc.prevent.stop="leaveEdit"
              @blur="onRenameBlur"
              @click.stop
              @dblclick.stop
            >
            <span v-if="s.editError" class="edit-error" role="alert">{{ s.editError }}</span>
          </div>
          <template v-else>
            <span class="name" :title="r.entry.name">{{ r.entry.name }}</span>
            <span v-if="r.entry.isLink" class="link-mark" :title="t('sftp.list.symlink')">
              <SftpIcon name="link" :size="11" />
              <span class="sr-only">{{ t('sftp.list.symlink') }}</span>
            </span>
          </template>
        </div>
        <div class="cell c-size">{{ r.entry.isDir ? '' : formatSize(r.entry.size) }}</div>
        <div class="cell c-date">{{ formatDate(r.entry.modTime) }}</div>
        <div class="cell c-mode">{{ r.entry.mode }}</div>
      </div>
      <div v-if="win.after" class="spacer" :style="{ height: `${win.after}px` }" aria-hidden="true" />

      <div v-if="!s.visible.length && !s.creating && (s.ready || s.loading)" class="empty">
        {{ s.loading ? t('sftp.list.loading') : t('sftp.list.empty') }}
      </div>
    </div>
  </div>
</template>

<style scoped>
.col:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }

.table {
  --cols: minmax(0, 1fr) 70px 122px 92px;
  position: relative;
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  background: var(--bg);
  border-top: 1px solid var(--line);
  border-bottom: 1px solid var(--line);
}
.loadbar { position: absolute; top: 0; left: 0; right: 0; height: 2px; z-index: 1; overflow: hidden; opacity: 0; transition: opacity .15s; }
.loadbar.on { opacity: 1; }
.loadbar::after {
  content: "";
  position: absolute;
  inset: 0 auto 0 0;
  width: 35%;
  background: var(--accent);
  animation: slide 1s ease-in-out infinite;
}
@keyframes slide { from { transform: translateX(-100%); } to { transform: translateX(300%); } }

.cols, .row { display: grid; grid-template-columns: var(--cols); align-items: center; column-gap: 8px; padding: 0 12px; }
.cols { flex: none; height: 26px; background: var(--panel); border-bottom: 1px solid var(--line); color: var(--muted); font-size: 12px; }
.col {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  height: 100%;
  padding: 0;
  background: none;
  border: none;
  color: inherit;
  text-align: left;
  white-space: nowrap;
}
button.col:hover, .col.active { color: var(--text); }
.col.c-size, .col.c-date { justify-content: flex-end; }
.col.c-date { justify-content: flex-start; }
.col.static { cursor: default; }

.list { position: relative; flex: 1; min-height: 0; overflow-y: auto; outline: none; user-select: none; }
.list:focus-visible { box-shadow: inset 0 0 0 1px var(--accent); }
.spacer { flex: none; }
.row { height: 28px; cursor: default; }
.row:hover { background: var(--panel); }
.row.selected { background: var(--panel-2); }
@supports (background: color-mix(in srgb, red, blue)) {
  .row.selected { background: color-mix(in srgb, var(--accent) 22%, transparent); }
}
.list:focus-visible .row.cursor { outline: 1px solid var(--accent); outline-offset: -1px; }
.row.editing { background: var(--panel); height: auto; min-height: 30px; padding-top: 2px; padding-bottom: 2px; }
.cell { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--muted); font-size: 12px; }
.c-name { display: flex; align-items: center; gap: 8px; color: var(--text); font-size: 13px; }
.c-size { text-align: right; font-variant-numeric: tabular-nums; }
.c-mode { font-family: var(--mono); font-size: 11px; }
.ico { flex: none; color: var(--muted); }
.ico.dir { color: var(--accent); }
.name { min-width: 0; overflow: hidden; text-overflow: ellipsis; }
.link-mark { flex: none; display: inline-flex; color: var(--muted); }
.edit { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 2px; }
.edit-input { height: 24px; padding: 0 6px; font-size: 13px; }
.edit-error { color: var(--err); font-size: 11px; white-space: normal; }
.empty { padding: 28px 16px; text-align: center; color: var(--muted); }

/* The panel is the container: narrow panels drop the last columns. */
@container (max-width: 560px) {
  .table { --cols: minmax(0, 1fr) 70px 122px; }
  .c-mode { display: none; }
}
@container (max-width: 400px) {
  .table { --cols: minmax(0, 1fr) 70px; }
  .c-date { display: none; }
}

@media (prefers-reduced-motion: reduce) {
  .loadbar::after { animation: none; }
}
</style>
