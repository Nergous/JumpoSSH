<script setup lang="ts">
// File panel of one connected terminal session: browse, upload, download, rename, delete.
// State and logic live in composables/useSftp.ts (and composables/sftp/); the panel shares them with its
// parts (toolbar, file list, status bar, transfer list) and keeps what spans them: the context menu,
// the confirmations, file drops and the announcements for screen readers.
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { followTerminal, useSftpFollow } from '../../composables/sftp/follow'
import { provideSftpPanel } from '../../composables/sftp/panel'
import { createSftp } from '../../composables/useSftp'
import { useFileDrop } from '../../composables/useFileDrop'
import SftpConfirmDialog from './SftpConfirmDialog.vue'
import SftpContextMenu, { type MenuItem } from './SftpContextMenu.vue'
import SftpFileList from './SftpFileList.vue'
import SftpIcon from './SftpIcon.vue'
import SftpFollowHint from './SftpFollowHint.vue'
import SftpStatusBar from './SftpStatusBar.vue'
import SftpToolbar from './SftpToolbar.vue'
import SftpTransferList from './SftpTransferList.vue'

const props = defineProps<{
  sid: string
  title: string
  /** The folder of the shell in the terminal of this session, when the shell reports it. */
  cwd?: string | null
}>()
const emit = defineEmits<{
  close: []
  /** "Open in terminal" for a folder. */
  terminal: [path: string]
}>()

const { t } = useI18n()
const s = reactive(createSftp(props.sid, (key, params) => t(key, params ?? {})))
provideSftpPanel(s)
followTerminal(s, () => props.cwd ?? null)
const { follow, setFollow } = useSftpFollow()

const root = ref<HTMLElement>()
const toolbar = ref<InstanceType<typeof SftpToolbar>>()
const list = ref<InstanceType<typeof SftpFileList>>()

function focusList() {
  list.value?.focus()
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
      { id: 'terminal', icon: 'terminal', label: t('sftp.menu.openInTerminal'), run: () => emit('terminal', s.path) },
      { id: 'refresh', icon: 'refresh', label: t('sftp.menu.refresh'), run: () => void s.refresh() },
    ]
  }
  const sel = s.selectedEntries
  const items: MenuItem[] = []
  const only = sel.length === 1 ? sel[0]! : null
  if (only?.isDir) items.push({ id: 'open', icon: 'open', label: t('sftp.menu.open'), run: () => void s.openEntry(only) })
  if (only?.isDir) items.push({ id: 'terminal', icon: 'terminal', label: t('sftp.menu.openInTerminal'), run: () => emit('terminal', only.path) })
  items.push({ id: 'download', icon: 'download', label: t('sftp.menu.download'), run: () => void s.download(sel) })
  if (only && !only.isDir) items.push({ id: 'edit', icon: 'open', label: t('sftp.menu.editExternal'), run: () => void s.editExternally(only) })
  if (only) items.push({ id: 'rename', icon: 'rename', label: t('sftp.menu.rename'), run: () => s.startRename(only) })
  items.push({ id: 'copy', icon: 'copy', label: t('sftp.menu.copyPath'), run: () => void s.copyPath(sel) })
  items.push({ id: 'delete', icon: 'trash', label: t('sftp.menu.delete'), danger: true, run: () => s.requestRemove(sel) })
  return items
})

/** Opens the menu at a point of the window (the file list says where and over what). */
function showMenu(clientX: number, clientY: number, target: 'row' | 'blank') {
  const box = root.value?.getBoundingClientRect()
  if (!box) return
  menu.value = { x: clientX - box.left, y: clientY - box.top, target }
}

function closeMenu(refocus = false) {
  if (!menu.value) return
  menu.value = null
  if (refocus) focusList()
}

function runMenu(item: MenuItem) {
  closeMenu(false)
  item.run()
  // These put the focus somewhere themselves: into a name field or into the terminal.
  if (!['rename', 'mkdir', 'terminal'].includes(item.id)) focusList()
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
  (items) => {
    for (const x of items) {
      if (x.state === 'running' || announced.has(x.id)) continue
      announced.add(x.id)
      const key = x.state === 'done' ? 'announceDone' : x.state === 'error' ? 'announceFailed' : 'announceCancelled'
      live.value = t(`sftp.transfers.${key}`, { name: x.name })
    }
    // Forget transfers that left the list: the set must not grow for the lifetime of the panel.
    const present = new Set(items.map((x) => x.id))
    for (const id of announced) if (!present.has(id)) announced.delete(id)
  },
)

// --- lifecycle -------------------------------------------------------------------------------

onMounted(async () => {
  await s.open()
  focusList()
})

onBeforeUnmount(() => s.dispose())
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
      <SftpToolbar ref="toolbar" :title="title" :cwd="cwd ?? null" @close="emit('close')" @done="focusList" />

      <SftpFollowHint v-if="follow && s.ready && !cwd" @copy="s.copyText($event)" @off="setFollow(false)" />

      <div v-if="s.error" class="banner" role="alert">
        <SftpIcon name="alert" :size="15" />
        <span class="banner-text">{{ s.error }}</span>
        <button type="button" class="btn banner-btn" @click="s.retry()">{{ t('sftp.error.retry') }}</button>
        <button type="button" class="ib small" :title="t('sftp.error.dismiss')" :aria-label="t('sftp.error.dismiss')" @click="s.dismissError()">
          <SftpIcon name="close" :size="13" />
        </button>
      </div>

      <SftpFileList ref="list" @menu="showMenu" @edit-path="toolbar?.editPath()" />
      <SftpStatusBar />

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

.btn:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }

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
</style>
