import { computed, ref, watch } from 'vue'
import { t } from '../i18n'
import { createSerialSaver } from '../lib/saver'
import { emptyLayout, loadLayout, resolveLayout, saveLayout, serializeLayout, type ResolvedLayout } from '../models/sessionLayout'
import { readFlag, writeFlag } from '../lib/storage'
import { pushToast } from './useToasts'
import { useServers } from './useServers'
import { useSessions } from './useSessions'

/** localStorage flag: "1" = bring the previous tabs back at start without asking. */
export const RESTORE_AUTO_KEY = 'jumpossh.restoreAuto'
export const LAYOUT_SAVE_DELAY_MS = 500

const restoreAuto = ref(readFlag(RESTORE_AUTO_KEY, false))
/** The offered layout while the "Restore previous session?" question is open. */
const offer = ref<ResolvedLayout | null>(null)
/** Saving starts only after the start-up decision: until then the empty workspace must not overwrite the saved one. */
let saving = false
let started = false

const { tabs, activeKey, restoreLayout } = useSessions()
const { servers } = useServers()

const saver = createSerialSaver(() => saveLayout(serializeLayout(tabs.value, activeKey.value)), LAYOUT_SAVE_DELAY_MS)

// Any change of tabs, panes, direction, active tab or pane, or the file dock schedules a save.
const layoutJson = computed(() => JSON.stringify(serializeLayout(tabs.value, activeKey.value)))
watch(layoutJson, () => {
  if (saving) saver.schedule()
})

function startSaving() {
  saving = true
  saver.schedule() // also replaces a discarded layout by the current (empty) one
}

function setRestoreAuto(value: boolean) {
  restoreAuto.value = value
  writeFlag(RESTORE_AUTO_KEY, value)
}

function doRestore(resolved: ResolvedLayout) {
  restoreLayout(resolved.layout, servers.value)
  if (resolved.skipped > 0) pushToast(t('restore.skipped', { n: resolved.skipped }), 'info')
  startSaving()
}

/**
 * Call once the server list has loaded: offers (or silently performs) the restore of the layout
 * saved by the previous run. Does nothing the second time.
 */
function start() {
  if (started) return
  started = true
  const saved = loadLayout()
  if (!saved || saved.tabs.length === 0) return startSaving()
  const resolved = resolveLayout(saved, new Set(servers.value.map((s) => s.id)))
  if (resolved.layout.tabs.length === 0) {
    // Every saved server is gone: nothing to restore.
    if (resolved.skipped > 0) pushToast(t('restore.skipped', { n: resolved.skipped }), 'info')
    return startSaving()
  }
  if (restoreAuto.value) doRestore(resolved)
  else offer.value = resolved
}

function accept() {
  const resolved = offer.value
  offer.value = null
  if (resolved) doRestore(resolved)
  else startSaving()
}

function discard() {
  offer.value = null
  saveLayout(emptyLayout())
  startSaving()
}

/** Writes the layout at once (the window is going away). */
function flush(): Promise<void> {
  return saving ? saver.flush() : Promise.resolve()
}

/** For tests: forget the start-up state. */
function reset() {
  saver.cancel()
  offer.value = null
  saving = false
  started = false
}

export function useSessionRestore() {
  return { offer, restoreAuto, setRestoreAuto, start, accept, discard, flush, reset }
}
