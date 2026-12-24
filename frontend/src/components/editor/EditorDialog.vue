<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '../../api'
import { useServers } from '../../composables/useServers'
import { fromDTO, issueCounts, snapshot, toConfig, type EditorState } from '../../models/editorModel'
import EditorGroupsTab from './EditorGroupsTab.vue'
import EditorRoutesTab from './EditorRoutesTab.vue'
import EditorServersTab from './EditorServersTab.vue'
import ModalPanel from '../ui/ModalPanel.vue'

/**
 * `start`: open with a new empty row of that kind selected (the sidebar's "+" button).
 * `server`: open with this saved server selected, with `tunnels` at its tunnels.
 */
const props = defineProps<{ start?: 'server' | 'route'; server?: string; tunnels?: boolean }>()
const emit = defineEmits<{ close: []; saved: [] }>()

const { t } = useI18n()
const { storage } = useServers()

type TabId = 'servers' | 'routes' | 'groups'
const TABS: TabId[] = ['servers', 'routes', 'groups']

const state = ref<EditorState | null>(null)
const initial = ref('')
const tab = ref<TabId>('servers')
const loading = ref(true)
const loadError = ref('')
const saving = ref(false)
const error = ref('')
const confirmDiscard = ref(false)
/** The list changed on disk (or in another window) since it was loaded: offer to reload it. */
const canReload = ref(false)
const tabButtons = ref<HTMLElement[]>([])
const serversTab = ref<InstanceType<typeof EditorServersTab>>()
const routesTab = ref<InstanceType<typeof EditorRoutesTab>>()

const dirty = computed(() => state.value !== null && snapshot(state.value) !== initial.value)
const issues = computed(() => (state.value ? issueCounts(state.value) : { servers: 0, routes: 0, groups: 0 }))

async function load() {
  loading.value = true
  loadError.value = ''
  error.value = ''
  canReload.value = false
  confirmDiscard.value = false
  try {
    const next = fromDTO(await api.editableConfig())
    initial.value = snapshot(next)
    state.value = next
    loading.value = false
    await startRow()
  } catch (e) {
    state.value = null
    loadError.value = `${t('editor.loadFailed')} ${errorText(e)}`
  } finally {
    loading.value = false
  }
}

/**
 * The first load only: the sidebar's "+" opens the editor with a new empty row selected. The change snapshot is taken
 * after the row is added, so closing the editor without typing anything does not ask to discard changes.
 */
async function startRow() {
  if ((!props.start && !props.server) || started) return
  started = true
  await nextTick()
  if (props.server) {
    await serversTab.value?.show(props.server, props.tunnels ? 'tunnels' : 'login')
    return
  }
  if (props.start === 'server') {
    tab.value = 'servers'
    await serversTab.value?.add()
  } else {
    tab.value = 'routes'
    await routesTab.value?.add()
  }
  if (state.value) initial.value = snapshot(state.value)
}
let started = false

onMounted(load)

/** Escape and Cancel: ask before throwing changes away (no window.confirm: it misbehaves in WebKitGTK). */
function requestClose() {
  if (confirmDiscard.value) {
    confirmDiscard.value = false // a second Escape means "keep editing"
    return
  }
  if (dirty.value) {
    confirmDiscard.value = true
    return
  }
  emit('close')
}

async function save() {
  if (!state.value || saving.value) return
  error.value = ''
  canReload.value = false
  saving.value = true
  try {
    await api.saveConfig(toConfig(state.value))
  } catch (e) {
    error.value = errorText(e)
    canReload.value = true // nothing was written: the editor can fetch the current list
    return
  } finally {
    saving.value = false
  }
  initial.value = snapshot(state.value)
  emit('saved')
  emit('close')
}

/**
 * Enter saves, as Save does. A button keeps its own Enter (add, delete, a select, Cancel), except an entry of the lists: it is
 * selected already. In the search box Enter is a habit that must not close the editor.
 */
function onEnter(e: KeyboardEvent) {
  if (e.defaultPrevented || e.isComposing || e.repeat || confirmDiscard.value) return
  const el = e.target as HTMLElement
  if (el.closest('button:not([role="option"]), input[type="search"]')) return
  e.preventDefault()
  void save()
}

function onTabKey(e: KeyboardEvent, i: number) {
  const delta = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0
  if (!delta) return
  e.preventDefault()
  const next = (i + delta + TABS.length) % TABS.length
  tab.value = TABS[next]!
  tabButtons.value[next]?.focus()
}
</script>

<template>
  <ModalPanel :title="t('editor.title')" width="min(1100px, 94vw)" name="editor" @close="requestClose" @keydown.enter="onEnter">
    <div class="editor">
      <p v-if="loading" class="status">{{ t('editor.loading') }}</p>
      <div v-else-if="loadError" class="status failed" role="alert">
        <p>{{ loadError }}</p>
        <button type="button" class="btn" @click="load">{{ t('editor.retry') }}</button>
      </div>
      <template v-else-if="state">
        <div class="tabs" role="tablist" :aria-label="t('editor.tab.label')">
          <button
            v-for="(id, i) in TABS"
            :id="`editor-tab-${id}`"
            :key="id"
            :ref="(el) => { if (el) tabButtons[i] = el as HTMLElement }"
            type="button"
            role="tab"
            class="tab"
            :class="{ active: tab === id }"
            :aria-selected="tab === id"
            :aria-controls="`editor-panel-${id}`"
            :tabindex="tab === id ? 0 : -1"
            @click="tab = id"
            @keydown="onTabKey($event, i)"
          >
            {{ t(`editor.tab.${id}`) }}
            <span class="count">{{ state[id].length }}</span>
            <span v-if="issues[id] > 0" class="mark" role="img" :title="t('editor.invalid')" :aria-label="t('editor.invalid')" />
          </button>
        </div>
        <div class="panels">
          <div v-show="tab === 'servers'" id="editor-panel-servers" class="panel" role="tabpanel" aria-labelledby="editor-tab-servers">
            <EditorServersTab ref="serversTab" :state="state" />
          </div>
          <div v-show="tab === 'routes'" id="editor-panel-routes" class="panel" role="tabpanel" aria-labelledby="editor-tab-routes">
            <EditorRoutesTab ref="routesTab" :state="state" />
          </div>
          <div v-show="tab === 'groups'" id="editor-panel-groups" class="panel" role="tabpanel" aria-labelledby="editor-tab-groups">
            <EditorGroupsTab :state="state" />
          </div>
        </div>
      </template>
    </div>

    <template #footer>
      <template v-if="confirmDiscard">
        <span class="error discard" role="alert">{{ t('editor.discard.text') }}</span>
        <button type="button" class="btn" @click="confirmDiscard = false">{{ t('editor.discard.keep') }}</button>
        <button type="button" class="btn danger" @click="emit('close')">{{ t('editor.discard.confirm') }}</button>
      </template>
      <template v-else>
        <span class="error" role="alert">{{ error }}</span>
        <button v-if="canReload" type="button" class="btn" :title="t('editor.reloadHint')" @click="load">{{ t('editor.reload') }}</button>
        <span class="note">{{ storage === 'file' ? t('editor.plaintextNote') : t('editor.secureNote') }}</span>
        <button type="button" class="btn" @click="requestClose">{{ t('editor.cancel') }}</button>
        <button type="button" class="btn primary" :disabled="saving || !state" @click="save">{{ saving ? t('editor.saving') : t('editor.save') }}</button>
      </template>
    </template>
  </ModalPanel>
</template>

<style scoped>
.editor { display: flex; flex-direction: column; height: var(--modal-h, 60vh); min-height: 260px; }
.status { margin: 12px 0; color: var(--muted); }
.status.failed { color: var(--err); }
.status.failed p { margin: 0 0 10px; white-space: pre-wrap; }
.tabs { display: flex; gap: 4px; flex: none; margin-bottom: 12px; border-bottom: 1px solid var(--line); }
.tab {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  background: none;
  border: 0;
  border-bottom: 2px solid transparent;
  color: var(--muted);
  font-weight: 500;
}
.tab:hover { color: var(--text); }
.tab.active { color: var(--text); border-bottom-color: var(--accent); }
.tab:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.count { padding: 0 6px; background: var(--panel-2); border-radius: 999px; color: var(--muted); font-size: 11px; }
.mark { width: 8px; height: 8px; border-radius: 50%; background: var(--err); }
.panels { flex: 1; min-height: 0; }
.panel { height: 100%; min-height: 0; }
.error { flex: 1; min-width: 0; color: var(--err); font-size: 12px; white-space: pre-wrap; overflow-wrap: anywhere; }
.error.discard { color: var(--text); font-size: 13px; }
.note { max-width: 40%; margin-right: 8px; color: var(--muted); font-size: 11px; }
.btn.danger { background: var(--err); border-color: var(--err); color: var(--danger-fg); }
</style>
