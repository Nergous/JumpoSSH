<script setup lang="ts">
// Status over a pane that is not connected. While the program waits to reconnect: a chip at the top
// with a live countdown and "Reconnect now" / "Stop" (Enter in the terminal still works). After a
// failed attempt that is over: a strip at the bottom with what to do next (reconnect, copy the
// diagnostics, and for a changed host key replace it after a confirmation).
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '../../api'
import { writeClipboard } from '../../lib/clipboard'
import { MAX_RETRIES, secondsUntil, useSessions, type Pane } from '../../composables/useSessions'
import { useFun } from '../../composables/useFun'
import { useNow } from '../../composables/useNow'
import { useRoutes } from '../../composables/useRoutes'
import { pushToast, safe } from '../../composables/useToasts'
import HostKeyDialog from '../dialogs/HostKeyDialog.vue'
import RouteGraph from '../routes/RouteGraph.vue'

const props = defineProps<{ pane: Pane }>()
const { t } = useI18n()
const { reconnect, stopRetry } = useSessions()
const now = useNow()
const { settings: fun, gamePane } = useFun()
const { routeOf } = useRoutes()
/** How far the failed attempt came. */
const hops = computed(() => routeOf(props.pane.sid)?.hops ?? [])

const seconds = computed(() => secondsUntil(props.pane.retryAt, now.value))
const waiting = computed(() => seconds.value !== null)
const visible = computed(() => props.pane.ended || waiting.value)
const failure = computed(() => props.pane.failure)
/** The attempt failed for good (no automatic retry pending): offer the next steps. */
const showFailure = computed(() => props.pane.ended && !waiting.value && failure.value !== null)

const copying = ref(false)
const confirming = ref(false)
const replacing = ref(false)

async function copyDiagnostics() {
  const f = failure.value
  if (!f || copying.value) return
  copying.value = true
  try {
    const text = await safe(() => api.diagnostics(props.pane.server.id, f.kind, f.hop, f.message, hops.value), t('extra.failure.diagnosticsFailed'))
    if (text === undefined) return
    const ok = await writeClipboard(text)
    pushToast(ok ? t('extra.failure.diagnosticsCopied') : t('extra.failure.copyFailed'), ok ? 'info' : 'error')
  } finally {
    copying.value = false
  }
}

async function replaceKey() {
  const f = failure.value
  if (!f || replacing.value) return
  replacing.value = true
  try {
    await api.replaceHostKey(f.hostname)
  } catch (e) {
    pushToast(`${t('extra.hostKey.failed')}: ${errorText(e)}`)
    return
  } finally {
    replacing.value = false
  }
  confirming.value = false
  reconnect(props.pane) // a manual attempt: the next connection asks to trust the new key
}
</script>

<template>
  <div v-if="visible && !showFailure" class="chip" role="status" aria-live="polite">
    <span class="text">
      <template v-if="waiting">{{ t('reconnect.in', { seconds, n: pane.attempts, max: MAX_RETRIES }) }}</template>
      <template v-else>{{ pane.status === 'failed' ? t('reconnect.failed') : t('reconnect.ended') }}</template>
    </span>
    <button type="button" class="btn primary small" @click="reconnect(pane)">{{ t('reconnect.now') }}</button>
    <button v-if="waiting" type="button" class="btn small" @click="stopRetry(pane)">{{ t('reconnect.stop') }}</button>
    <button v-if="waiting && fun.game && gamePane !== pane.key" type="button" class="btn small" @click="gamePane = pane.key">{{ t('fun.play') }}</button>
  </div>

  <div v-if="showFailure && failure" class="strip" role="group" :aria-label="t('extra.failure.label')">
    <span class="text" role="status" aria-live="polite">
      {{ t(`extra.failure.hint.${failure.kind}`) }}
      <span v-if="failure.hop" class="hop">{{ t('extra.failure.hop', { hop: failure.hop }) }}</span>
    </span>
    <RouteGraph v-if="hops.some((h) => h.state === 'failed')" class="graph" :hops="hops" :status="pane.status" :name="pane.server.name" />
    <button type="button" class="btn primary small" @click="reconnect(pane)">{{ t('extra.failure.reconnect') }}</button>
    <button type="button" class="btn small" :disabled="copying" @click="copyDiagnostics">{{ t('extra.failure.copyDiagnostics') }}</button>
    <button v-if="failure.kind === 'hostkey_changed'" type="button" class="btn small" @click="confirming = true">{{ t('extra.failure.replaceKey') }}</button>
  </div>

  <Teleport to="body">
    <HostKeyDialog v-if="confirming && failure" :failure="failure" :busy="replacing" @cancel="confirming = false" @confirm="replaceKey" />
  </Teleport>
</template>

<style scoped>
.chip {
  animation: fade-in .18s ease;
  position: absolute; top: 10px; right: 18px; z-index: 3; display: flex; align-items: center; gap: 8px;
  max-width: calc(100% - 36px); padding: 6px 8px 6px 12px; background: var(--panel); border: 1px solid var(--line);
  border-radius: var(--r-md); box-shadow: var(--shadow); font-size: 12px;
}
.strip {
  animation: rise-in .2s var(--ease-out);
  position: absolute; left: 18px; right: 18px; bottom: 10px; z-index: 3; display: flex; flex-wrap: wrap; align-items: center; gap: 8px;
  padding: 8px 10px 8px 12px; background: var(--panel); border: 1px solid var(--err); border-radius: var(--r-md);
  box-shadow: var(--shadow); font-size: 12px;
}
.text { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-variant-numeric: tabular-nums; }
.strip .text { flex: 1 1 240px; white-space: normal; line-height: 1.4; }
.graph { order: 1; flex: 1 1 100%; padding-top: 6px; }
.hop { display: block; color: var(--muted); font-family: var(--mono); font-size: 11px; }
.small { padding: 3px 10px; font-size: 12px; white-space: nowrap; }
.small:disabled { opacity: .6; cursor: default; }
</style>
