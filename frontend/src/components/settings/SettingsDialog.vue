<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '../../api'
import { backupNote, clearBackupNote } from '../../composables/useBackupNote'
import { useBroadcast } from '../../composables/useBroadcast'
import { useCloseConfirm } from '../../composables/useCloseConfirm'
import { useIdentity } from '../../composables/useIdentity'
import { useLanguage } from '../../composables/useLanguage'
import { useMonitor } from '../../composables/useMonitor'
import { useServers } from '../../composables/useServers'
import { useSessionRestore } from '../../composables/useSessionRestore'
import { FONT_MAX, FONT_MIN, useTerminalSettings } from '../../composables/useTerminalSettings'
import { useTheme } from '../../composables/useTheme'
import { useUpdates } from '../../composables/useUpdates'
import { LANGUAGES } from '../../i18n'
import { createSerialSaver } from '../../lib/saver'
import { MONITOR_INTERVALS } from '../../models/monitorModel'
import { THEMES } from '../../models/themes'
import AppearanceSettings from './AppearanceSettings.vue'
import FunSettings from './FunSettings.vue'
import HotkeySettings from './HotkeySettings.vue'
import ModalPanel from '../ui/ModalPanel.vue'
import SelectBox from '../ui/SelectBox.vue'
import ThemeCard from './ThemeCard.vue'

const emit = defineEmits<{ close: []; export: []; import: []; update: [] }>()
const { t } = useI18n()
const { themeId, setTheme } = useTheme()
const { lang, setLanguage } = useLanguage()
const { settings, version, load } = useServers()
const { info, checking, checkError, check } = useUpdates()
const { restoreAuto, setRestoreAuto } = useSessionRestore()
const { askBeforeClose, setAsk } = useCloseConfirm()
const { fontSize, hardware, setFontSize, stepFontSize, setHardware } = useTerminalSettings()
const { tint, setTint } = useIdentity()
const monitor = useMonitor()
const intervals = () => MONITOR_INTERVALS.map((n) => ({ value: String(n), label: n ? t('monitor.settings.every', { n }) : t('monitor.settings.off') }))
const { autoOff: broadcastAutoOff, setAutoOff: setBroadcastAutoOff } = useBroadcast()

type TabId = 'appearance' | 'terminal' | 'general' | 'backup' | 'keys'
const TABS: TabId[] = ['appearance', 'terminal', 'general', 'backup', 'keys']
const tab = ref<TabId>('appearance')
const tabButtons = ref<HTMLElement[]>([])
clearBackupNote()

function onTabKey(e: KeyboardEvent, i: number) {
  const delta = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0
  const to = e.key === 'Home' ? 0 : e.key === 'End' ? TABS.length - 1 : (i + delta + TABS.length) % TABS.length
  if (!delta && e.key !== 'Home' && e.key !== 'End') return
  e.preventDefault()
  tab.value = TABS[to]!
  tabButtons.value[to]?.focus()
}

const error = ref('')
const autoReconnect = ref(settings.value.autoReconnect)
const checkUpdates = ref(settings.value.checkUpdates)
const updateUrl = ref(settings.value.updateUrl)
const editor = ref(settings.value.editor)
const checkNote = ref('')

async function browseEditor() {
  try {
    const path = await api.pickEditor()
    if (path) editor.value = path // an empty answer = the dialog was cancelled
  } catch (e) {
    error.value = errorText(e)
  }
}

async function save() {
  error.value = ''
  try {
    await api.saveSettings({
      defaultRoute: settings.value.defaultRoute,
      autoReconnect: autoReconnect.value,
      checkUpdates: checkUpdates.value,
      updateUrl: updateUrl.value.trim(),
      editor: editor.value.trim(),
      defaultUpdateUrl: settings.value.defaultUpdateUrl, // read-only: ignored by the program
    })
    await load()
  } catch (e) {
    error.value = `${t('settings.saveFailed')} ${errorText(e)}`
  }
}

// Every change goes through one debounced, serialized saver: typing in the address field, a toggle
// and the final flush on close never run two saves at once and the last edit is never lost.
const saver = createSerialSaver(save, 500)
watch([autoReconnect, checkUpdates, updateUrl, editor], () => saver.schedule())

const checked = (e: Event) => (e.target as HTMLInputElement).checked

/** Typed font size: clamped, and the field shows the value that was actually kept. */
function onFontSize(e: Event) {
  const input = e.target as HTMLInputElement
  setFontSize(input.value)
  input.value = String(fontSize.value)
}

/** Close (button, Escape, backdrop): write what is pending first. */
async function close() {
  await saver.flush()
  emit('close')
}

// Safety net: the dialog is removed by its parent for other reasons too (opening Export, Import, Update).
onBeforeUnmount(() => void saver.flush())

async function checkNow() {
  checkNote.value = ''
  await saver.flush()
  if (error.value) return
  const u = await check()
  if (!u) return
  if (!u.configured) checkNote.value = t('update.notConfigured')
  else if (u.available) {
    emit('update')
    return
  } else checkNote.value = t('update.upToDate', { current: u.current })
}
</script>

<template>
  <ModalPanel :title="t('settings.title')" width="min(720px, 94vw)" name="settings" @close="close">
    <div class="settings">
    <div class="tabs" role="tablist" :aria-label="t('settings.tabs')">
      <button
        v-for="(id, i) in TABS"
        :id="`settings-tab-${id}`"
        :key="id"
        :ref="(el) => { if (el) tabButtons[i] = el as HTMLElement }"
        type="button"
        role="tab"
        class="tab"
        :class="{ active: tab === id }"
        :aria-selected="tab === id"
        :aria-controls="`settings-panel-${id}`"
        :tabindex="tab === id ? 0 : -1"
        @click="tab = id"
        @keydown="onTabKey($event, i)"
      >
        {{ t(`settings.tab.${id}`) }}
      </button>
    </div>
    <div :id="`settings-panel-${tab}`" class="content" role="tabpanel" :aria-labelledby="`settings-tab-${tab}`">
      <template v-if="tab === 'appearance'">
        <section>
          <h3>{{ t('settings.colorTheme') }}</h3>
          <div class="grid">
            <ThemeCard v-for="id in THEMES" :key="id" :theme="id" :selected="id === themeId" @select="setTheme(id)" />
          </div>
        </section>
        <section>
          <h3>{{ t('settings.language') }}</h3>
          <div class="row" role="radiogroup" :aria-label="t('settings.language')">
            <button
              v-for="l in LANGUAGES"
              :key="l.id"
              type="button"
              role="radio"
              class="lang"
              :class="{ selected: l.id === lang }"
              :aria-checked="l.id === lang"
              @click="setLanguage(l.id)"
            >
              {{ l.name }}
            </button>
          </div>
        </section>
      </template>
      <template v-else-if="tab === 'terminal'">
        <section>
          <h3>{{ t('termx.settings.title') }}</h3>
          <div class="row">
            <span class="lbl">{{ t('termx.settings.fontSize') }}</span>
            <button type="button" class="btn step" :disabled="fontSize <= FONT_MIN" :title="t('termx.settings.fontSmaller')" :aria-label="t('termx.settings.fontSmaller')" @click="stepFontSize(-1)">A−</button>
            <input class="field size" type="number" :min="FONT_MIN" :max="FONT_MAX" step="1" :value="fontSize" :aria-label="t('termx.settings.fontSize')" @change="onFontSize">
            <button type="button" class="btn step" :disabled="fontSize >= FONT_MAX" :title="t('termx.settings.fontLarger')" :aria-label="t('termx.settings.fontLarger')" @click="stepFontSize(1)">A+</button>
          </div>
          <label class="check"><input type="checkbox" :checked="hardware" @change="setHardware(checked($event))"> {{ t('termx.settings.hardware') }}</label>
          <p class="hint">{{ t('termx.settings.hardwareHint') }}</p>
          <label class="check"><input type="checkbox" :checked="tint" @change="setTint(checked($event))"> {{ t('identity.settings.tint') }}</label>
          <p class="hint">{{ t('identity.settings.tintHint') }}</p>
          <label class="check"><input type="checkbox" :checked="broadcastAutoOff" @change="setBroadcastAutoOff(checked($event))"> {{ t('broadcast.settings.autoOff') }}</label>
          <p class="hint">{{ t('broadcast.settings.autoOffHint') }}</p>
        </section>
        <AppearanceSettings />
      </template>
      <template v-else-if="tab === 'general'">
        <section>
          <h3>{{ t('settings.connections') }}</h3>
          <label class="check"><input v-model="autoReconnect" type="checkbox"> {{ t('settings.autoReconnect') }}</label>
          <p class="hint">{{ t('settings.autoReconnectHint') }}</p>
        </section>
        <section>
          <h3>{{ t('monitor.settings.title') }}</h3>
          <label class="url" for="settings-monitor">{{ t('monitor.settings.interval') }}</label>
          <SelectBox id="settings-monitor" :model-value="String(monitor.interval.value)" :options="intervals()" @update:model-value="monitor.setInterval(Number($event))" />
          <p class="hint">{{ t('monitor.settings.hint') }}</p>
        </section>
        <section>
          <h3>{{ t('settings.session') }}</h3>
          <label class="check"><input type="checkbox" :checked="restoreAuto" @change="setRestoreAuto(checked($event))"> {{ t('settings.restoreAuto') }}</label>
          <p class="hint">{{ t('settings.restoreAutoHint') }}</p>
          <label class="check"><input type="checkbox" :checked="askBeforeClose" @change="setAsk(checked($event))"> {{ t('settings.confirmClose') }}</label>
        </section>
        <section>
          <h3>{{ t('settings.files') }}</h3>
          <label class="url" for="settings-editor">{{ t('settings.editor') }}</label>
          <div class="row editor">
            <input id="settings-editor" v-model="editor" class="field" type="text" spellcheck="false" :placeholder="t('settings.editorPlaceholder')">
            <button type="button" class="btn" @click="browseEditor">{{ t('settings.editorBrowse') }}</button>
            <button type="button" class="btn" :disabled="!editor" @click="editor = ''">{{ t('settings.editorReset') }}</button>
          </div>
          <p class="hint">{{ t('settings.editorHint') }}</p>
        </section>
        <section>
          <h3>{{ t('settings.updates') }}</h3>
          <label class="check"><input v-model="checkUpdates" type="checkbox"> {{ t('settings.checkUpdates') }}</label>
          <label class="url">
            {{ t('settings.updateUrl') }}
            <input v-model="updateUrl" class="field" type="url" spellcheck="false" :placeholder="settings.defaultUpdateUrl || 'https://example.com/jumpossh/latest.json'">
          </label>
          <p class="hint">{{ t('settings.updateUrlHint') }}</p>
          <div class="row">
            <button type="button" class="btn" :disabled="checking" @click="checkNow">{{ checking ? t('update.checking') : t('update.check') }}</button>
            <span class="note" aria-live="polite">{{ checkError || checkNote }}</span>
          </div>
          <p v-if="info?.available" class="hint">{{ t('update.available', { version: info.version, current: info.current }) }}</p>
        </section>
        <FunSettings />
      </template>
      <template v-else-if="tab === 'backup'">
        <section>
          <h3>{{ t('settings.backup') }}</h3>
          <p class="hint">{{ t('settings.backupHint') }}</p>
          <div class="row">
            <button type="button" class="btn" @click="emit('import')">{{ t('settings.import') }}</button>
            <button type="button" class="btn" @click="emit('export')">{{ t('settings.export') }}</button>
          </div>
          <p class="result" role="status" aria-live="polite">
            <template v-if="backupNote"><span class="ok" aria-hidden="true">✓</span> {{ backupNote }}</template>
          </p>
        </section>
      </template>
      <template v-else>
        <section>
          <h3>{{ t('keys.title') }}</h3>
          <HotkeySettings />
        </section>
      </template>
    </div>
    </div>
    <template #footer>
      <span class="error">{{ error }}</span>
      <span class="ver">{{ t('settings.version', { version: version || '—' }) }}</span>
      <button type="button" class="btn primary" @click="close">{{ t('settings.done') }}</button>
    </template>
  </ModalPanel>
</template>
<style scoped>
.tabs { display: flex; gap: 4px; margin: 4px 0 8px; border-bottom: 1px solid var(--line); overflow-x: auto; }
.tab { flex: none; padding: 8px 14px; background: none; border: 0; border-bottom: 2px solid transparent; color: var(--muted); font-weight: 500; }
.tab:hover { color: var(--text); }
.tab.active { color: var(--text); border-bottom-color: var(--accent); }
.tab:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.settings { display: flex; flex-direction: column; height: var(--modal-h, auto); }
.content { flex: 1 1 var(--modal-basis, min(460px, 56vh)); min-height: 0; overflow-y: auto; padding: 3px; }
.tabs { flex: none; }
.result { min-height: 20px; margin: 12px 0 0; color: var(--text); font-size: 13px; overflow-wrap: anywhere; }
.ok { color: var(--ok); font-weight: 700; }
section { margin-bottom: 8px; }h3 { margin: 14px 0 8px; font-size: 13px; font-weight: 600; }
.grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(190px, 1fr)); gap: 12px; }
.row { display: flex; align-items: center; gap: 8px; }
.lang { min-width: 120px; padding: 8px 16px; background: none; border: 2px solid var(--line); border-radius: var(--r-md); font-weight: 500; }
.lang:hover { border-color: var(--muted); }
.lang.selected { border-color: var(--accent); color: var(--accent); }
.lbl { margin-right: 4px; color: var(--muted); font-size: 12px; }
.step { min-width: 36px; padding: 4px 8px; }
.size { width: 64px; text-align: center; }
.row + .check { margin-top: 10px; }
.hint { margin: 4px 0 8px; color: var(--muted); font-size: 12px; }
.check { display: flex; align-items: center; gap: 8px; }
.url { display: block; margin-top: 10px; color: var(--muted); font-size: 12px; }
.url .field { margin-top: 4px; }
.editor { margin-top: 4px; }
.editor .field { flex: 1; min-width: 0; }
.editor .btn { flex: none; padding: 6px 12px; }
.note { color: var(--muted); font-size: 12px; }
.error { flex: 1; color: var(--err); font-size: 12px; }
.ver { margin-left: auto; margin-right: 8px; color: var(--muted); font-size: 12px; }
</style>