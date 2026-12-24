<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppSidebar from './components/sidebar/AppSidebar.vue'
import AskDialog from './components/dialogs/AskDialog.vue'
import CloseDialog from './components/dialogs/CloseDialog.vue'
import ContextMenu from './components/ui/ContextMenu.vue'
import CloseTabDialog from './components/dialogs/CloseTabDialog.vue'
import EditorDialog from './components/editor/EditorDialog.vue'
import ExportDialog from './components/dialogs/ExportDialog.vue'
import HelpDialog from './components/help/HelpDialog.vue'
import ImportDialog from './components/dialogs/ImportDialog.vue'
import PromptDialog from './components/dialogs/PromptDialog.vue'
import RestoreDialog from './components/dialogs/RestoreDialog.vue'
import SettingsDialog from './components/settings/SettingsDialog.vue'
import StorageBanner from './components/window/StorageBanner.vue'
import TabBar from './components/tabs/TabBar.vue'
import TabView from './components/tabs/TabView.vue'
import TitleBar from './components/window/TitleBar.vue'
import ToastHost from './components/ui/ToastHost.vue'
import UpdateDialog from './components/dialogs/UpdateDialog.vue'
import UpdateNotice from './components/window/UpdateNotice.vue'
import WindowCloseDialog from './components/dialogs/WindowCloseDialog.vue'
import { useAsk } from './composables/useAsk'
import { useCloseConfirm } from './composables/useCloseConfirm'
import { useCloseGuard } from './composables/useCloseGuard'
import { useHotkeyBindings } from './composables/useHotkeyBindings'
import { useHotkeys } from './composables/useHotkeys'
import { initLanguage } from './composables/useLanguage'
import { useOpenRequests } from './composables/useOpenRequests'
import { usePrompts } from './composables/usePrompts'
import { useRemoteEdits } from './composables/useRemoteEdits'
import { useRoutes } from './composables/useRoutes'
import { useServers } from './composables/useServers'
import { useSessionRestore } from './composables/useSessionRestore'
import { MAX_PANES, useSessions } from './composables/useSessions'
import { useSplitPicker } from './composables/useSplitPicker'
import { useBroadcast } from './composables/useBroadcast'
import { useSftpFollow } from './composables/sftp/follow'
import { useSnippets } from './composables/useSnippets'
import ConnectionMap from './components/routes/ConnectionMap.vue'
import TerminalBackdrop from './components/terminal/TerminalBackdrop.vue'
import SnippetsDialog from './components/snippets/SnippetsDialog.vue'
import SnippetSendDialog from './components/snippets/SnippetSendDialog.vue'
import BroadcastPasteDialog from './components/dialogs/BroadcastPasteDialog.vue'
import { useTabWindows } from './composables/useTabWindows'
import { focusSearch } from './composables/useSidebarFocus'
import { pushToast } from './composables/useToasts'
import { useTransfers } from './composables/useTransfers'
import { useAppearance } from './composables/useAppearance'
import { useFun } from './composables/useFun'
import { useMonitor } from './composables/useMonitor'
import { useTunnels } from './composables/useTunnels'
import { useUpdates } from './composables/useUpdates'
import { DIGITS } from './models/hotkeys'
import { hasCustomTitleBar } from './lib/platform'
import { isMainWindow } from './lib/windowRole'
import { errorText } from './lib/utils'

const { t } = useI18n()
const { tabs, active, activeKey, listen: listenSessions, activateNumber, cycleTab, focusNeighbor, split, toggleFiles } = useSessions()
const { current: prompt, error: promptError, busy: promptBusy, listen: listenPrompts, answer } = usePrompts()
const { pending: closeCount, listen: listenClose, stay, confirm: confirmClose } = useCloseGuard()
const { dialogOpen: updateOpen, listen: listenUpdates, close: closeUpdate, open: openUpdate } = useUpdates()
const { load, loaded } = useServers()
const { request: closeRequest, requestCloseTab, confirm: confirmCloseTab, cancel: cancelCloseTab } = useCloseConfirm()
const { offer: restoreOffer, start: startRestore, accept: acceptRestore, discard: discardRestore, flush: flushLayout } = useSessionRestore()
const transfers = useTransfers()
const remoteEdits = useRemoteEdits()
const tunnels = useTunnels()
const routes = useRoutes()
const openRequests = useOpenRequests()
const windows = useTabWindows()
const splitPicker = useSplitPicker()
const broadcast = useBroadcast()
const { follow, setFollow } = useSftpFollow()
const { pickerOpen: snippetPicker, openPicker: openSnippets, managerOpen: snippetManager, request: snippetRequest } = useSnippets()

/** The follow hotkey: with the file manager closed it opens it, following. */
function toggleFollow() {
  const tab = active.value
  if (!tab) return
  setFollow(!tab.files || !follow.value)
  tab.files = true
}

const editorOpen = ref(false)
/** What the editor opens with: '' (as it was), a new server or a new route. */
const editorStart = ref<'' | 'server' | 'route'>('')
const { current: askRequest } = useAsk()
function openEditor(start: '' | 'server' | 'route' = '') {
  editorStart.value = start
  editorTunnels.value = ''
  editorOpen.value = true
}
/** The server whose tunnels the editor opens with, or ''. */
const editorTunnels = ref('')
function editTunnels(serverId: string) {
  openEditor()
  editorTunnels.value = serverId
}
const settingsOpen = ref(false)
const exportOpen = ref(false)
const importOpen = ref(false)
const helpOpen = ref(false)
const mapOpen = ref(false)

const { keyText } = useHotkeyBindings()
/** The copy / paste hint of the empty screen, quoting the current hotkeys; hidden when both are removed. */
const clipboardHint = computed(() => {
  const copy = keyText('clipboard.copy')
  const paste = keyText('clipboard.paste')
  return copy || paste ? t('main.clipboardHint', { copy: copy || t('keys.none'), paste: paste || t('keys.none') }) : ''
})

const closeName = computed(() => closeRequest.value?.pane?.server.name ?? closeRequest.value?.tab.panes[0]?.server.name ?? '')
const restoreTabs = computed(() => restoreOffer.value?.layout.tabs.length ?? 0)
const restorePanes = computed(() => restoreOffer.value?.layout.tabs.reduce((n, x) => n + x.panes.length, 0) ?? 0)

useHotkeys({
  ...Object.fromEntries(DIGITS.map((n) => [`tab.goto.${n}`, () => activateNumber(n)])),
  'tab.next': () => cycleTab(1),
  'tab.next.alt': () => cycleTab(1),
  'tab.prev': () => cycleTab(-1),
  'tab.prev.alt': () => cycleTab(-1),
  'search.focus': () => void focusSearch(),
  'tab.close': () => active.value && requestCloseTab(active.value),
  'pane.left': () => void focusNeighbor('left'),
  'pane.right': () => void focusNeighbor('right'),
  'pane.up': () => void focusNeighbor('up'),
  'pane.down': () => void focusNeighbor('down'),
  'split.right': () => void split('row'),
  'split.down': () => void split('column'),
  'split.pick': () => active.value && active.value.panes.length < MAX_PANES && (splitPicker.open.value === null ? splitPicker.show(active.value.direction) : splitPicker.close()),
  'broadcast.toggle': () => void broadcast.toggle(active.value),
  'files.toggle': () => active.value && toggleFiles(active.value),
  'files.follow': toggleFollow,
  'snippets.open': () => active.value && (snippetPicker.value ? (snippetPicker.value = false) : openSnippets()),
  'map.open': () => (mapOpen.value = !mapOpen.value),
  'settings.open': () => isMainWindow && (settingsOpen.value = true),
  'help.open': () => (helpOpen.value = true),
})

/** Subscribes to one kind of Go events; a missing Wails runtime (plain browser) is reported, not fatal. */
function tryListen(fn: () => () => void): () => void {
  try {
    return fn()
  } catch (e) {
    pushToast(errorText(e))
    return () => {}
  }
}

/** The window is going away: write the tab layout now instead of after the debounce. */
const onUnload = () => void flushLayout()

let stop: Array<() => void> = []
onMounted(async () => {
  // All listeners are in place before initLanguage: Go sends a queued "open this server" request right after it.
  // A window opened for a tab only shows that tab; the servers, updates and the restore question are the main window's.
  const listeners = isMainWindow
    ? [listenSessions, listenPrompts, listenClose, listenUpdates, transfers.listen, remoteEdits.listen, tunnels.listen, routes.listen, useAppearance().listen, useFun().listen, useMonitor().listen, openRequests.listen, windows.listen]
    : [listenSessions, listenPrompts, transfers.listen, remoteEdits.listen, tunnels.listen, routes.listen, useAppearance().listen, useFun().listen, windows.listen]
  stop = listeners.map(tryListen)
  // Go must know the language before it produces any text (list errors, prompts).
  await initLanguage()
  void load()
  if (!isMainWindow) await windows.claim()
  window.addEventListener('beforeunload', onUnload)
})
onBeforeUnmount(() => {
  stop.forEach((off) => off())
  window.removeEventListener('beforeunload', onUnload)
})

// Once the list is known, offer to bring the previous tabs back.
if (isMainWindow) watch(loaded, (ok) => ok && startRestore(), { immediate: true })
</script>

<template>
  <div class="app">
    <TitleBar v-if="hasCustomTitleBar" />
    <StorageBanner v-if="isMainWindow" />
    <div class="body">
      <AppSidebar v-if="isMainWindow" @edit="openEditor()" @add="openEditor($event)" @settings="settingsOpen = true" @help="helpOpen = true" />
      <main>
        <TabBar @edit-tunnels="editTunnels" @map="mapOpen = true" />
        <div class="terminals">
          <TerminalBackdrop />
          <TabView v-for="tab in tabs" :key="tab.key" :tab="tab" :visible="tab.key === activeKey" />
          <div v-if="tabs.length === 0" class="empty">
            <div>
              <div class="big">{{ t('main.pick') }}</div>
              <div>
                {{ t('main.tabsHint') }}<br>
                <template v-if="clipboardHint">{{ clipboardHint }}</template>
              </div>
            </div>
          </div>
        </div>
      </main>
    </div>

    <EditorDialog v-if="editorOpen" :start="editorStart || undefined" :tunnels-of="editorTunnels || undefined" @close="editorOpen = false" @saved="load" />
    <SettingsDialog
      v-if="settingsOpen"
      @close="settingsOpen = false"
      @export="exportOpen = true"
      @import="importOpen = true"
      @update="((settingsOpen = false), openUpdate())"
    />
    <HelpDialog v-if="helpOpen" @close="helpOpen = false" />
    <ExportDialog v-if="exportOpen" @close="exportOpen = false" />
    <ImportDialog v-if="importOpen" @close="importOpen = false" @imported="load" />
    <UpdateDialog v-if="updateOpen" @close="closeUpdate" />
    <RestoreDialog v-if="restoreOffer" :tabs="restoreTabs" :panes="restorePanes" :skipped="restoreOffer.skipped" @restore="acceptRestore" @discard="discardRestore" />
    <CloseTabDialog v-if="closeRequest" :request="closeRequest" :name="closeName" @cancel="cancelCloseTab" @confirm="confirmCloseTab" />
    <PromptDialog
      v-if="prompt"
      :key="prompt.id"
      :prompt="prompt"
      :error="promptError"
      :busy="promptBusy"
      @answer="(ok, values) => answer(ok, values)"
    />
    <CloseDialog v-if="closeCount !== null" :count="closeCount" @stay="stay" @confirm="confirmClose" />
    <UpdateNotice v-if="isMainWindow" />
    <WindowCloseDialog v-if="windows.closeAsk.value" :sessions="windows.liveSessions.value" @cancel="windows.closeAsk.value = false" @back="windows.returnAll" @close="windows.closeAndDisconnect" />
    <BroadcastPasteDialog v-if="broadcast.pasteQuestion.value" :question="broadcast.pasteQuestion.value" />
    <ConnectionMap v-if="mapOpen" @close="mapOpen = false" />
    <SnippetsDialog v-if="snippetManager" @close="snippetManager = false" />
    <SnippetSendDialog v-if="snippetRequest" :request="snippetRequest" />
    <AskDialog v-if="askRequest" :request="askRequest" />
    <ContextMenu />
    <ToastHost />
  </div>
</template>
<style scoped>
.app { display: flex; flex-direction: column; height: 100%; }
.body { flex: 1; min-height: 0; display: flex; }
main { flex: 1; min-width: 0; display: flex; flex-direction: column; }
.terminals { flex: 1; position: relative; min-height: 0; background: var(--term-fill); }
.empty { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; color: var(--muted); text-align: center; }
.big { margin-bottom: 8px; color: var(--text); font-size: 18px; }
</style>