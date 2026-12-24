<script setup lang="ts">
// File panel of one connected terminal session: browse, upload, download, rename, delete.
// State and logic live in composables/useSftp.ts (and composables/sftp/); this component renders the
// list and routes input. Path bar, context menu, confirmations and the transfer list are components.
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { createSftp } from '../../composables/useSftp'
import { useFileDrop } from '../../composables/useFileDrop'
import { formatDate, formatSize, windowRange } from '../../models/sftpUtils'
import type { SftpEntry } from '../../types'
import SftpConfirmDialog from './SftpConfirmDialog.vue'
import SftpContextMenu, { type MenuItem } from './SftpContextMenu.vue'
import SftpIcon from './SftpIcon.vue'
import SftpPathBar from './SftpPathBar.vue'
import SftpTransferList from './SftpTransferList.vue'

const props = defineProps<{ sid: string; title: string }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const s = reactive(createSftp(props.sid, (key, params) => t(key, params ?? {})))
const uid = useId()

const root = ref<HTMLElement>()
const listEl = ref<HTMLElement>()
const pathBar = ref<InstanceType<typeof SftpPathBar>>()

function focusList() {
  void nextTick(() => listEl.value?.focus({ preventScroll: true }))
}

async function onNavigate(path: string) {
  await s.navigate(path)
}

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
    case 'l': case 'L': if (mod) return handled(() => void pathBar.value?.startEdit()); break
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
  focusList()
}

async function onRenameDone() {
  await s.commitRename()
  if (!s.renaming) focusList()
}

async function onRenameBlur() {
  if (!s.renaming) return
  await s.commitRename()
  if (s.renaming) s.cancelEdit()
}

async function onMkdirDone() {
  await s.commitMkdir()
  if (!s.creating) focusList()
}

async function onMkdirBlur() {
  if (!s.creating) return
  await s.commitMkdir()
  if (s.creating) s.cancelEdit()
}

// --- context menu ----------------------------------------------------------------------------

const menu = ref<{ x: number; y: number; target: 'row' | 'blank' } | null>(null)

const menuItems = computed<MenuItem[]>(() => {
  if (!menu.value) return []
  if (menu.value.target === 'blank') {
    return [
      { id: 'mkdir', icon: 'new-folder', label: t('sftp.menu.newFolder'), run: () => s.startMkdir() },
      { id: 'up', icon: 'upload', label: t('sftp.menu.uploadFiles'), run: () => void s.pickUpload(false) },
      { id: 'upf', icon: 'upload-folder', label: t('sftp.menu.uploadFolder'), run: () => void s.pickUpload(true) },
      { id: 'refresh', icon: 'refresh', label: t('sftp.menu.refresh'), run: () => void s.refresh() },
    ]
  }
  const sel = s.selectedEntries
  const items: MenuItem[] = []
  const only = sel.length === 1 ? sel[0]! : null
  if (only?.isDir) items.push({ id: 'open', icon: 'open', label: t('sftp.menu.open'), run: () => void s.openEntry(only) })
  items.push({ id: 'download', icon: 'download', label: t('sftp.menu.download'), run: () => void s.download(sel) })
  if (only && !only.isDir) items.push({ id: 'edit', icon: 'open', label: t('sftp.menu.editExternal'), run: () => void s.editExternally(only) })
  if (only) items.push({ id: 'rename', icon: 'rename', label: t('sftp.menu.rename'), run: () => s.startRename(only) })
  items.push({ id: 'copy', icon: 'copy', label: t('sftp.menu.copyPath'), run: () => void s.copyPath(sel) })
  items.push({ id: 'delete', icon: 'trash', label: t('sftp.menu.delete'), danger: true, run: () => s.requestRemove(sel) })
  return items
})

function showMenu(clientX: number, clientY: number, target: 'row' | 'blank') {
  const box = root.value?.getBoundingClientRect()
  if (!box) return
  menu.value = { x: clientX - box.left, y: clientY - box.top, target }
}

function openMenu(e: MouseEvent, target: 'row' | 'blank', entry?: SftpEntry) {
  if (entry && !s.selected.has(entry.path)) s.select(entry)
  else if (entry) s.cursor = entry.path
  showMenu(e.clientX, e.clientY, target)
}

function openMenuAtCursor() {
  const row = activeId.value ? document.getElementById(activeId.value) : null
  const box = (row ?? listEl.value)?.getBoundingClientRect()
  if (!box) return
  if (row && s.selectedEntries.length) showMenu(box.left + 24, box.bottom, 'row')
  else showMenu(box.left + 24, box.top + 8, 'blank')
}

function closeMenu(refocus = false) {
  if (!menu.value) return
  menu.value = null
  if (refocus) focusList()
}

function runMenu(item: MenuItem) {
  closeMenu(false)
  item.run()
  if (item.id !== 'rename' && item.id !== 'mkdir') focusList()
}

watch(
  () => s.pending,
  (value) => {
    if (value) closeMenu(false)
    else focusList()
  },
)

// --- drag and drop ---------------------------------------------------------------------------

const drop = useFileDrop(root, () => s.ready, (paths) => void s.upload(paths))

// --- transfers: announce each finished one once (screen readers) ------------------------------

const live = ref('')
const announced = new Set<string>()
watch(
  () => s.transfers,
  (list) => {
    for (const x of list) {
      if (x.state === 'running' || announced.has(x.id)) continue
      announced.add(x.id)
      const key = x.state === 'done' ? 'announceDone' : x.state === 'error' ? 'announceFailed' : 'announceCancelled'
      live.value = t(`sftp.transfers.${key}`, { name: x.name })
    }
    // Forget transfers that left the list: the set must not grow for the lifetime of the panel.
    const present = new Set(list.map((x) => x.id))
    for (const id of announced) if (!present.has(id)) announced.delete(id)
  },
)

// --- lifecycle -------------------------------------------------------------------------------

let resizeObserver: ResizeObserver | undefined

onMounted(async () => {
  if (listEl.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(measure)
    resizeObserver.observe(listEl.value)
  }
  measure()
  await s.open()
  focusList()
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  s.dispose()
})

const columns = [
  { key: 'name', label: 'sftp.columns.name' },
  { key: 'size', label: 'sftp.columns.size' },
  { key: 'date', label: 'sftp.columns.modified' },
] as const
</script>

<template>
  <section
    ref="root"
    class="sftp"
    data-file-drop-target
    :class="{ dragging: drop.dragging.value }"
    :aria-label="t('sftp.panelLabel', { name: title })"
    @dragenter="drop.handlers.onDragenter"
    @dragleave="drop.handlers.onDragleave"
    @dragover="drop.handlers.onDragover"
    @drop="drop.handlers.onDrop"
  >
    <div class="content" :inert="!!s.pending">
      <header class="head">
        <h2 class="heading">
          <SftpIcon name="folder" :size="15" />
          <span class="heading-name">{{ t('sftp.title') }}</span>
          <span class="heading-server" :title="title">{{ title }}</span>
        </h2>
        <button type="button" class="ib" :disabled="!s.ready" :title="t('sftp.actions.uploadFiles')" :aria-label="t('sftp.actions.uploadFiles')" @click="s.pickUpload(false)">
          <SftpIcon name="upload" />
        </button>
        <button type="button" class="ib" :disabled="!s.ready" :title="t('sftp.actions.uploadFolder')" :aria-label="t('sftp.actions.uploadFolder')" @click="s.pickUpload(true)">
          <SftpIcon name="upload-folder" />
        </button>
        <button type="button" class="ib" :disabled="!s.ready" :title="t('sftp.actions.newFolder')" :aria-label="t('sftp.actions.newFolder')" @click="s.startMkdir()">
          <SftpIcon name="new-folder" />
        </button>
        <button
          type="button"
          class="ib"
          :class="{ on: s.showHidden }"
          :aria-pressed="s.showHidden"
          :title="s.showHidden ? t('sftp.actions.hideHidden') : t('sftp.actions.showHidden')"
          :aria-label="t('sftp.actions.showHidden')"
          @click="s.showHidden = !s.showHidden"
        >
          <SftpIcon :name="s.showHidden ? 'eye' : 'eye-off'" />
        </button>
        <button type="button" class="ib" :title="t('sftp.close')" :aria-label="t('sftp.close')" @click="emit('close')">
          <SftpIcon name="close" />
        </button>
      </header>

      <div class="nav">
        <button type="button" class="ib" :disabled="!s.canBack" :title="t('sftp.nav.back')" :aria-label="t('sftp.nav.back')" @click="s.goBack()">
          <SftpIcon name="back" />
        </button>
        <button type="button" class="ib" :disabled="!s.canUp" :title="t('sftp.nav.up')" :aria-label="t('sftp.nav.up')" @click="s.goUp()">
          <SftpIcon name="up" />
        </button>
        <button type="button" class="ib" :disabled="!s.ready" :title="t('sftp.nav.home')" :aria-label="t('sftp.nav.home')" @click="s.goHome()">
          <SftpIcon name="home" />
        </button>
        <button type="button" class="ib" :class="{ spin: s.loading }" :title="t('sftp.nav.refresh')" :aria-label="t('sftp.nav.refresh')" @click="s.refresh()">
          <SftpIcon name="refresh" />
        </button>
        <SftpPathBar ref="pathBar" :path="s.path" :ready="s.ready" @navigate="onNavigate" @done="focusList" />
      </div>

      <div v-if="s.error" class="banner" role="alert">
        <SftpIcon name="alert" :size="15" />
        <span class="banner-text">{{ s.error }}</span>
        <button type="button" class="btn banner-btn" @click="s.retry()">{{ t('sftp.error.retry') }}</button>
        <button type="button" class="ib small" :title="t('sftp.error.dismiss')" :aria-label="t('sftp.error.dismiss')" @click="s.dismissError()">
          <SftpIcon name="close" :size="13" />
        </button>
      </div>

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

      <footer class="status">
        <span class="count">{{ t('sftp.status.items', { count: s.visible.length }) }}</span>
        <span v-if="s.selectedEntries.length" class="count sel">{{ t('sftp.status.selected', { count: s.selectedEntries.length }) }}</span>
        <span class="notice" role="status">{{ s.notice }}</span>
        <span class="grow" />
        <button type="button" class="ib small" :disabled="!s.selectedEntries.length" :title="t('sftp.actions.download')" :aria-label="t('sftp.actions.download')" @click="s.download(s.selectedEntries)">
          <SftpIcon name="download" :size="14" />
        </button>
        <button type="button" class="ib small" :disabled="s.selectedEntries.length !== 1" :title="t('sftp.actions.rename')" :aria-label="t('sftp.actions.rename')" @click="s.startRename(s.selectedEntries[0])">
          <SftpIcon name="rename" :size="14" />
        </button>
        <button type="button" class="ib small" :disabled="!s.selectedEntries.length" :title="t('sftp.actions.copyPath')" :aria-label="t('sftp.actions.copyPath')" @click="s.copyPath(s.selectedEntries)">
          <SftpIcon name="copy" :size="14" />
        </button>
        <button type="button" class="ib small danger" :disabled="!s.selectedEntries.length" :title="t('sftp.actions.delete')" :aria-label="t('sftp.actions.delete')" @click="s.requestRemove(s.selectedEntries)">
          <SftpIcon name="trash" :size="14" />
        </button>
      </footer>

      <SftpTransferList
        v-if="s.transfers.length"
        :items="s.transfers"
        @cancel="s.cancelTransfer"
        @dismiss="s.dismissTransfer"
        @retry="s.retryTransfer"
      />
    </div>

    <SftpContextMenu v-if="menu" :items="menuItems" :x="menu.x" :y="menu.y" @close="closeMenu" @run="runMenu" />
    <SftpConfirmDialog v-if="s.pending" :pending="s.pending" @cancel="s.cancelPending()" @confirm="s.confirmPending()" />

    <div v-if="drop.dragging.value" class="drop" aria-hidden="true">
      <SftpIcon name="upload" :size="26" />
      <span>{{ t('sftp.drop.hint', { path: s.path }) }}</span>
    </div>

    <div class="sr-only" role="status" aria-live="polite">{{ live }}</div>
  </section>
</template>

<style scoped>
.sftp {
  position: relative;
  width: 100%;
  height: 100%;
  min-width: 320px;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  container-type: inline-size;
  background: var(--panel);
  color: var(--text);
  font-size: 13px;
}
.content { flex: 1; min-height: 0; display: flex; flex-direction: column; }

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
  border: 0;
}

.ib.on { color: var(--accent); }
.ib.danger:hover:not(:disabled) { color: var(--err); }
.col:focus-visible, .btn:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.ib.spin :deep(svg) { animation: spin 1s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }

/* header and navigation */
.head { display: flex; align-items: center; gap: 2px; padding: 6px 8px 4px 12px; }
.heading { flex: 1; min-width: 0; display: flex; align-items: center; gap: 6px; margin: 0; font-size: 13px; font-weight: 600; }
.heading :deep(svg) { flex: none; color: var(--accent); }
.heading-name { flex: none; }
.heading-server { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--muted); font-weight: 400; }
.nav { display: flex; align-items: center; gap: 2px; padding: 2px 8px 6px; }

/* error banner */
.banner {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 8px 6px;
  padding: 6px 6px 6px 10px;
  background: var(--err-bg);
  color: var(--err-fg);
  border: 1px solid var(--err);
  border-radius: var(--r-sm);
}
.banner :deep(svg) { flex: none; }
.banner-text { flex: 1; min-width: 0; max-height: 4.2em; overflow-y: auto; overflow-wrap: anywhere; user-select: text; }
.banner-btn { flex: none; padding: 3px 10px; font-size: 12px; }
.banner .ib { color: inherit; }

/* listing */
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

@container (max-width: 560px) {
  .table { --cols: minmax(0, 1fr) 70px 122px; }
  .c-mode { display: none; }
}
@container (max-width: 400px) {
  .table { --cols: minmax(0, 1fr) 70px; }
  .c-date { display: none; }
}

/* status line */
.status { flex: none; display: flex; align-items: center; gap: 10px; min-height: 30px; padding: 2px 8px 2px 12px; color: var(--muted); font-size: 12px; }
.count.sel { color: var(--text); }
.notice { color: var(--ok); white-space: nowrap; }
.grow { flex: 1; }

/* drag and drop highlight */
.drop {
  position: absolute;
  inset: 6px;
  z-index: 5;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 16px;
  text-align: center;
  background: var(--scrim);
  border: 2px dashed var(--accent);
  border-radius: var(--r-lg);
  color: var(--text);
  pointer-events: none;
}
.drop :deep(svg) { color: var(--accent); }

@media (prefers-reduced-motion: reduce) {
  .ib.spin :deep(svg), .loadbar::after { animation: none; }
}
</style>
