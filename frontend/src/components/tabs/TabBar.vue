<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useBroadcast } from '../../composables/useBroadcast'
import { useCloseConfirm } from '../../composables/useCloseConfirm'
import { useContextMenu } from '../../composables/useContextMenu'
import { useHotkeyBindings } from '../../composables/useHotkeyBindings'
import { useIdentity } from '../../composables/useIdentity'
import { useNow } from '../../composables/useNow'
import { useRoutes } from '../../composables/useRoutes'
import { useSnippets } from '../../composables/useSnippets'
import { useSplitPicker } from '../../composables/useSplitPicker'
import { useTabDrag } from '../../composables/useTabDrag'
import { useTabWindows } from '../../composables/useTabWindows'
import { isMainWindow } from '../../lib/windowRole'
import { MAX_PANES, secondsUntil, useSessions, type SplitDirection, type Tab } from '../../composables/useSessions'
import { useTransfers } from '../../composables/useTransfers'
import { useTunnels } from '../../composables/useTunnels'
import { overallState } from '../../models/tunnelModel'
import { combinedFraction, isRunning } from '../../models/transferModel'
import ToolIcon from '../ui/ToolIcon.vue'
import TransfersPopover from '../sftp/TransfersPopover.vue'
import SnippetPicker from '../snippets/SnippetPicker.vue'
import RoutePopover from '../routes/RoutePopover.vue'
import TunnelsPopover from '../tunnels/TunnelsPopover.vue'
import SplitPicker from './SplitPicker.vue'

const { t } = useI18n()
const emit = defineEmits<{ editTunnels: [serverId: string]; map: [] }>()
const { tabs, active, activePane, activeKey, activate, split, toggleFiles } = useSessions()
const { requestCloseTab } = useCloseConfirm()
const { titleWith } = useHotkeyBindings()
const transfers = useTransfers()
const windows = useTabWindows()
const barEl = ref<HTMLElement>()
const tabDrag = useTabDrag(barEl, (tab, dx, dy) => void windows.dropTab(tab, dx, dy))
const now = useNow()
const { stripeOf, productionOf } = useIdentity()
const picker = useSplitPicker()
const { pickerOpen: snippetsOpen, openPicker: openSnippets } = useSnippets()
const broadcast = useBroadcast()
const tunnels = useTunnels()
const { traces } = useRoutes()
const tunnelsOpen = ref(false)
const routeOpen = ref(false)
/** The tunnels of the focused server in one word; it colours the button. */
const tunnelState = computed(() => overallState(activePane.value ? tunnels.statesOf(activePane.value.server.id) : []))
/** A tab that came from another window: its tunnels were started before this window listened. */
watch(() => activePane.value?.server.id, (id) => id && void tunnels.refresh(id), { immediate: true })
/** The server the pane shows may already be connected in another one, and a tunnel belongs to the server. */
const tunnelsUsable = computed(() => {
  const id = activePane.value?.server.id
  return tabs.value.some((tab) => tab.panes.some((p) => p.server.id === id && p.status === 'connected'))
})
const menu = useContextMenu()

/** Right click (or the menu key) on a split button: the same server, or the picker for another one. */
function openSplitMenu(e: MouseEvent, direction: SplitDirection) {
  e.preventDefault()
  if (!canSplit.value) return
  menu.openBelow(e.currentTarget as HTMLElement, [
    { id: 'split-same', label: t('split.menuSame'), run: () => void split(direction) },
    { id: 'split-other', label: t('split.menuOther'), run: () => picker.show(direction) },
  ], direction === 'row' ? t('tabs.splitRight') : t('tabs.splitDown'))
}

const serversOf = (tab: Tab) => tab.panes.map((p) => p.server)

const canSplit = computed(() => !!active.value && active.value.panes.length < MAX_PANES)
const tabEls = ref<HTMLElement[]>([])
const popover = ref(false)

const runningTransfers = computed(() => transfers.entries.value.filter(isRunning))
const failedTransfers = computed(() => transfers.entries.value.filter((e) => e.state === 'error').length)
const overall = computed(() => combinedFraction(transfers.entries.value))

function status(tab: Tab): string {
  return (tab.panes.find((p) => p.key === tab.activePane) ?? tab.panes[0])?.status ?? 'closed'
}

/** Seconds until the next automatic reconnect of any pane of the tab, or null. */
function reconnectIn(tab: Tab): number | null {
  const waits = tab.panes.map((p) => secondsUntil(p.retryAt, now.value)).filter((x): x is number => x !== null)
  return waits.length ? Math.min(...waits) : null
}

/** Arrow keys, Home and End move between tabs (selection follows focus, as in the ARIA tabs pattern). */
async function onTabKey(e: KeyboardEvent, i: number) {
  const last = tabs.value.length - 1
  const next =
    e.key === 'ArrowRight' ? (i + 1) % tabs.value.length
    : e.key === 'ArrowLeft' ? (i - 1 + tabs.value.length) % tabs.value.length
    : e.key === 'Home' ? 0
    : e.key === 'End' ? last
    : -1
  if (next < 0) return
  e.preventDefault()
  activate(tabs.value[next]!)
  await nextTick()
  tabEls.value[next]?.focus()
}

function tabLabel(tab: Tab): string {
  const name = tab.panes[0]?.server.name ?? ''
  return tab.panes.length > 1 ? `${name} (${t('tabs.panes', { n: tab.panes.length })})` : name
}
</script>

<template>
  <div ref="barEl" class="tabbar">
    <div class="tabs" role="tablist" :aria-label="t('tabs.list')">
      <div
        v-for="(tab, i) in tabs"
        :key="tab.key"
        class="tab"
        :class="[status(tab), { active: tab.key === activeKey, lifted: tabDrag.drag.value?.tab === tab }]"
        role="presentation"
        @auxclick.middle.prevent="requestCloseTab(tab)"
      >
        <!-- The colours of the servers in the tab; several when its panes are of differently marked servers. -->
        <span v-if="stripeOf(serversOf(tab))" class="stripe" :style="{ background: stripeOf(serversOf(tab)) }" aria-hidden="true" />
        <button
          :ref="(el) => { if (el) tabEls[i] = el as HTMLElement }"
          type="button"
          role="tab"
          class="label"
          :aria-selected="tab.key === activeKey"
          :tabindex="tab.key === activeKey ? 0 : -1"
          :title="tabLabel(tab)"
          @click="!tabDrag.swallowClick() && activate(tab)"
          @pointerdown="tabDrag.down($event, tab)"
          @pointermove="tabDrag.move"
          @pointerup="tabDrag.up"
          @pointercancel="tabDrag.cancel"
          @keydown="onTabKey($event, i)"
        >
          <span class="dot" aria-hidden="true" />
          <span class="title">{{ tab.panes[0]?.server.name }}</span>
          <span v-if="productionOf(serversOf(tab)).length" class="prod-chip" :title="t('identity.tabProd')">{{ t('identity.prodChip') }}</span>
          <span v-if="broadcast.isOn(tab)" class="bc" :title="t('broadcast.tabTitle')">
            <ToolIcon name="broadcast" :size="13" /><span class="sr-only">{{ t('broadcast.tabTitle') }}</span>
          </span>
          <span v-if="tab.panes.length > 1" class="count" :title="t('tabs.panes', { n: tab.panes.length })">{{ tab.panes.length }}</span>
          <span v-if="reconnectIn(tab) !== null" class="retry" :title="t('reconnect.chip', { seconds: reconnectIn(tab) ?? 0 })">↻ {{ reconnectIn(tab) }}{{ t('reconnect.secondsShort') }}</span>
        </button>
        <button type="button" class="x" tabindex="-1" :title="t('main.closeTab')" :aria-label="`${t('main.closeTab')}: ${tabLabel(tab)}`" @click="requestCloseTab(tab)">
          <ToolIcon name="close" :size="13" />
        </button>
      </div>
    </div>
    <div class="tools">
      <div class="transfers-wrap">
        <button
          v-if="transfers.entries.value.length"
          type="button"
          class="xfer"
          :class="{ on: popover, busy: runningTransfers.length > 0, failed: failedTransfers > 0 && runningTransfers.length === 0 }"
          :title="t('transfers.title')"
          :aria-label="runningTransfers.length ? t('transfers.indicatorRunning', { n: runningTransfers.length }) : t('transfers.title')"
          aria-haspopup="dialog"
          :aria-expanded="popover"
          @click="popover = !popover"
        >
          <ToolIcon name="download" />
          <span v-if="runningTransfers.length" class="badge">{{ runningTransfers.length }}</span>
          <span v-if="runningTransfers.length" class="progress" :class="{ indeterminate: overall === null }" aria-hidden="true">
            <i :style="overall === null ? undefined : { width: `${Math.round(overall * 100)}%` }" />
          </span>
        </button>
        <TransfersPopover v-if="popover && transfers.entries.value.length" @close="popover = false" />
      </div>
      <button v-if="traces.size" type="button" :title="titleWith(t('routes.map'), 'map.open')" :aria-label="t('routes.map')" @click="emit('map')">
        <ToolIcon name="map" />
      </button>
      <template v-if="active">
        <button
          type="button"
          :disabled="windows.busy.value"
          :title="isMainWindow ? t('windows.popOut') : t('windows.popIn')"
          :aria-label="isMainWindow ? t('windows.popOut') : t('windows.popIn')"
          @click="isMainWindow ? windows.popOut(active!) : windows.popIn(active!)"
        >
          <ToolIcon :name="isMainWindow ? 'popOut' : 'popIn'" />
        </button>
        <button type="button" :disabled="!canSplit" :title="titleWith(t('tabs.splitRight'), 'split.right')" :aria-label="t('tabs.splitRight')" @click="split('row')" @contextmenu="openSplitMenu($event, 'row')">
          <ToolIcon name="splitRight" />
        </button>
        <button type="button" :disabled="!canSplit" :title="titleWith(t('tabs.splitDown'), 'split.down')" :aria-label="t('tabs.splitDown')" @click="split('column')" @contextmenu="openSplitMenu($event, 'column')">
          <ToolIcon name="splitDown" />
        </button>
        <button
          type="button"
          :class="{ on: broadcast.isOn(active), bcast: broadcast.isOn(active) }"
          :disabled="active.panes.length < 2"
          :title="active.panes.length < 2 ? t('broadcast.needPanes') : titleWith(t('broadcast.toggle'), 'broadcast.toggle')"
          :aria-label="t('broadcast.toggle')"
          :aria-pressed="broadcast.isOn(active)"
          @click="broadcast.toggle(active)"
        >
          <ToolIcon name="broadcast" />
        </button>
        <div class="picker-wrap">
          <button
            type="button"
            data-split-picker-toggle
            :class="{ on: picker.open.value !== null }"
            :disabled="!canSplit"
            :title="titleWith(t('split.pick'), 'split.pick')"
            :aria-label="t('split.pick')"
            aria-haspopup="dialog"
            :aria-expanded="picker.open.value !== null"
            @click="picker.open.value === null ? picker.show(active.direction) : picker.close()"
          >
            <ToolIcon name="splitPick" />
          </button>
          <SplitPicker v-if="picker.open.value !== null" :direction="picker.open.value" @close="picker.close()" />
        </div>
        <div class="picker-wrap">
          <button
            type="button"
            data-snippet-picker-toggle
            :class="{ on: snippetsOpen }"
            :title="titleWith(t('snippets.button'), 'snippets.open')"
            :aria-label="t('snippets.button')"
            aria-haspopup="dialog"
            :aria-expanded="snippetsOpen"
            @click="snippetsOpen ? (snippetsOpen = false) : openSnippets()"
          >
            <ToolIcon name="snippets" />
          </button>
          <SnippetPicker v-if="snippetsOpen" />
        </div>
        <div v-if="activePane" class="picker-wrap">
          <button type="button" data-route-toggle :class="{ on: routeOpen }" :title="t('routes.button')" :aria-label="t('routes.button')" aria-haspopup="dialog" :aria-expanded="routeOpen" @click="routeOpen = !routeOpen">
            <ToolIcon name="route" />
          </button>
          <RoutePopover v-if="routeOpen" :pane="activePane" @close="routeOpen = false" />
        </div>
        <div v-if="activePane" class="picker-wrap">
          <button
            type="button"
            data-tunnels-toggle
            :class="[{ on: tunnelsOpen }, `tunnel-${tunnelState}`]"
            :title="tunnelState === 'off' ? t('tunnels.button') : `${t('tunnels.button')} (${t(`tunnels.state.${tunnelState}`)})`"
            :aria-label="tunnelState === 'off' ? t('tunnels.button') : `${t('tunnels.button')} (${t(`tunnels.state.${tunnelState}`)})`"
            aria-haspopup="dialog"
            :aria-expanded="tunnelsOpen"
            @click="tunnelsOpen = !tunnelsOpen"
          >
            <ToolIcon name="tunnel" />
          </button>
          <TunnelsPopover v-if="tunnelsOpen" :server="activePane.server" :connected="tunnelsUsable" @close="tunnelsOpen = false" @edit="((tunnelsOpen = false), emit('editTunnels', activePane!.server.id))" />
        </div>
        <button
          type="button"
          :class="{ on: active.files }"
          :title="titleWith(t('tabs.files'), 'files.toggle')"
          :aria-label="t('tabs.files')"
          :aria-pressed="active.files"
          @click="toggleFiles(active)"
        >
          <ToolIcon name="files" />
        </button>
      </template>
    </div>
    <!-- Follows the pointer while a tab is dragged; it is highlighted once letting go would open a window. -->
    <div v-if="tabDrag.drag.value" class="ghost" :class="{ torn: tabDrag.drag.value.torn }" :style="{ left: tabDrag.drag.value.x + 14 + 'px', top: tabDrag.drag.value.y + 14 + 'px' }" aria-hidden="true">
      {{ tabDrag.drag.value.tab.panes[0]?.server.name }}
    </div>
  </div>
</template>

<style scoped>
.tabbar { position: relative; display: flex; align-items: center; min-height: 40px; background: var(--panel); border-bottom: 1px solid var(--line); }
.tabs { flex: 1; min-width: 0; display: flex; gap: 4px; align-items: center; padding: 6px 8px; overflow-x: auto; }
.tab {
  animation: tab-in .18s var(--ease-out);
  position: relative;
  display: flex; align-items: center; gap: 2px; padding-right: 4px;
  border: 1px solid transparent; border-radius: var(--r-md); color: var(--muted); white-space: nowrap;
}
.tab { transition: background-color .14s ease, color .14s ease, border-color .14s ease, box-shadow .14s ease, opacity .14s ease; }
.tab:hover { background: var(--panel-2); color: var(--text); }
.tab.active { background: var(--tab-active-bg); border-color: var(--line); box-shadow: var(--tab-shadow); color: var(--text); }
.label { display: flex; align-items: center; gap: 8px; padding: 5px 4px 5px 12px; background: none; border: none; border-radius: var(--r-md); color: inherit; touch-action: none; }
.tab.lifted { opacity: .55; }
.stripe { position: absolute; left: 7px; right: 7px; bottom: -1px; height: 3px; border-radius: 2px; pointer-events: none; }
.ghost { position: fixed; z-index: 40; max-width: 260px; padding: 5px 12px; overflow: hidden; background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-md); box-shadow: var(--shadow); color: var(--muted); font-size: 12px; text-overflow: ellipsis; white-space: nowrap; pointer-events: none; }
.ghost.torn { border-color: var(--accent); color: var(--text); }
.label:focus-visible { outline-offset: -2px; }
.dot { width: 8px; height: 8px; border-radius: 50%; background: var(--muted); }
.connecting .dot { background: var(--warn); }
.connected .dot { background: var(--ok); }
.failed .dot, .lost .dot { background: var(--err); }
.count { padding: 0 6px; border-radius: 999px; background: var(--panel-2); font-size: 11px; line-height: 16px; }
.retry { color: var(--warn); font-size: 11px; font-variant-numeric: tabular-nums; }
.x { display: grid; place-items: center; width: 20px; height: 20px; padding: 0; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); }
.x:hover { background: var(--panel-2); color: var(--text); }
.tools { display: flex; gap: 2px; padding: 0 8px; }
.picker-wrap { position: relative; display: flex; }
.bc { display: inline-flex; flex: none; padding: 1px 4px; border-radius: 999px; background: var(--broadcast); color: var(--broadcast-fg); }
.tools > button.bcast { background: var(--broadcast); color: var(--broadcast-fg); }
.tools > button, .picker-wrap > button, .xfer { display: grid; place-items: center; width: 30px; height: 28px; background: none; border: 1px solid transparent; border-radius: var(--r-sm); color: var(--muted); }
.tools > button:hover:not(:disabled), .picker-wrap > button:hover:not(:disabled), .xfer:hover { background: var(--panel-2); color: var(--text); }
.tools > button:disabled, .picker-wrap > button:disabled { opacity: .35; cursor: default; }
.tools > button.on, .picker-wrap > button.on, .xfer.on { background: var(--panel-2); color: var(--accent); }
.picker-wrap > button.tunnel-on { color: var(--ok); }
.picker-wrap > button.tunnel-starting { color: var(--warn); }
.picker-wrap > button.tunnel-failed { color: var(--err); }
.transfers-wrap { position: relative; }
.xfer { position: relative; }
.xfer.busy { color: var(--accent); }
.xfer.failed { color: var(--err); }
.badge { position: absolute; top: -3px; right: -3px; min-width: 15px; padding: 0 4px; border-radius: 999px; background: var(--accent); color: var(--accent-fg); font-size: 10px; line-height: 15px; text-align: center; }
.progress { position: absolute; left: 4px; right: 4px; bottom: 1px; height: 2px; overflow: hidden; border-radius: 1px; background: var(--line); }
.progress i { display: block; height: 100%; background: var(--accent); transition: width .2s linear; }
.progress.indeterminate i { width: 40%; animation: slide 1.1s ease-in-out infinite; }
@keyframes slide { from { transform: translateX(-100%); } to { transform: translateX(260%); } }
@media (prefers-reduced-motion: reduce) { .progress.indeterminate i { animation: none; } }
</style>
