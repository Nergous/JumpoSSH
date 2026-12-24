<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useBroadcast } from '../../composables/useBroadcast'
import { useCloseConfirm } from '../../composables/useCloseConfirm'
import { useDockWidth } from '../../composables/useDockWidth'
import { useFun } from '../../composables/useFun'
import { useIdentity } from '../../composables/useIdentity'
import { openInTerminal } from '../../composables/useOpenInTerminal'
import { useContextMenu } from '../../composables/useContextMenu'
import { usePaneDrag } from '../../composables/usePaneDrag'
import { usePaneDrop } from '../../composables/usePaneDrop'
import { useSnippets } from '../../composables/useSnippets'
import { connectedSid, useSessions, type Pane, type Tab } from '../../composables/useSessions'
import { rectsOf } from '../../models/paneLayout'
import ConfettiBurst from '../fun/ConfettiBurst.vue'
import PacketGame from '../fun/PacketGame.vue'
import MacroStatus from '../snippets/MacroStatus.vue'
import PaneDividers from './PaneDividers.vue'
import PaneStatus from './PaneStatus.vue'
import SftpPanel from '../sftp/SftpPanel.vue'
import TerminalView from '../terminal/TerminalView.vue'
import ToolIcon from '../ui/ToolIcon.vue'

const props = defineProps<{ tab: Tab; visible: boolean }>()
const { t } = useI18n()
const { focusPane } = useSessions()
const { requestClosePane } = useCloseConfirm()
const dock = useDockWidth()
const { identity, colorOf, tint } = useIdentity()
const { hover } = usePaneDrop()
const paneDrag = usePaneDrag()
const broadcast = useBroadcast()
const menu = useContextMenu()
const snippets = useSnippets()
const { party, gamePane } = useFun()

function closeGame(pane: Pane) {
  gamePane.value = null
  pane.term.focus()
}

/** Right click on the header of a pane: its first snippets, and the way to all of them. */
const MENU_SNIPPETS = 8
async function openPaneMenu(e: MouseEvent, pane: Pane) {
  focusPane(props.tab, pane)
  await snippets.load()
  menu.open(e.clientX, e.clientY, [
    ...snippets.offered('').slice(0, MENU_SNIPPETS).map((s) => ({ id: `snippet-${s.id}`, label: s.name, run: () => snippets.start(s) })),
    { id: 'snippets-all', label: t('snippets.all'), run: snippets.openPicker },
  ], t('snippets.title'))
}

const broadcasting = computed(() => broadcast.isOn(props.tab))
const receiving = computed(() => broadcast.receivers(props.tab).length)
/** How a pane stands in the broadcast of its tab: it gets the input, is marked but has no connection, or is left out. */
function paneMode(pane: Pane): 'on' | 'skipped' | 'off' | null {
  if (!broadcasting.value) return null
  if (!broadcast.takesPart(props.tab, pane)) return 'off'
  return pane.status === 'connected' && !pane.ended ? 'on' : 'skipped'
}

/** The edge of this pane that what is being dragged would be dropped on, or null. */
const dropEdge = (paneKey: string) => (props.visible && hover.value?.paneKey === paneKey ? hover.value.edge : null)

const rects = computed(() => rectsOf(props.tab.layout))
/** The place of a pane; it leaves one pixel for the line on every side where another pane is. */
function place(key: string) {
  const r = rects.value.get(key)
  if (!r) return {}
  const gap = (yes: boolean) => (yes ? 1 : 0)
  const [left, right] = [gap(r.x > 0.001), gap(r.x + r.w < 0.999)]
  const [top, bottom] = [gap(r.y > 0.001), gap(r.y + r.h < 0.999)]
  return {
    left: `calc(${r.x * 100}% + ${left}px)`,
    top: `calc(${r.y * 100}% + ${top}px)`,
    width: `calc(${r.w * 100}% - ${left + right}px)`,
    height: `calc(${r.h * 100}% - ${top + bottom}px)`,
  }
}

const multi = computed(() => props.tab.panes.length > 1)
const focusedPane = computed(() => props.tab.panes.find((p) => p.key === props.tab.activePane) ?? null)
const sftpSid = computed(() => connectedSid(focusedPane.value))
</script>

<template>
  <div v-show="visible" class="tabview">
    <div class="main">
    <!-- Above every pane while input is broadcast: one line that says where the typing goes. -->
    <div v-if="broadcasting" class="bc-banner" role="status">
      <ToolIcon name="broadcast" :size="14" />
      <span class="text">{{ receiving > 1 ? t('broadcast.banner', { n: receiving }) : t('broadcast.bannerWaiting', { n: receiving }) }}</span>
      <button type="button" class="btn small" @click="broadcast.turnOff(tab)">{{ t('broadcast.turnOff') }}</button>
    </div>
    <div class="panes">
      <div
        v-for="pane in tab.panes"
        :key="pane.key"
        :data-pane-key="pane.key"
        class="pane"
        :class="[{ focused: multi && pane.key === tab.activePane }, paneMode(pane) ? `bc-${paneMode(pane)}` : '']"
        :style="{ '--hc': colorOf(pane.server), ...place(pane.key) }"
        @mousedown="focusPane(tab, pane)"
        @focusin="focusPane(tab, pane)"
      >
        <div v-if="colorOf(pane.server)" class="stripe" aria-hidden="true" />
        <header v-if="multi" :class="{ lifted: paneDrag.drag.value?.pane.key === pane.key }" :title="t('split.dragPane')" @pointerdown="paneDrag.down($event, tab, pane)" @contextmenu.prevent="openPaneMenu($event, pane)">
          <span class="dot" :class="pane.status" />
          <span v-if="colorOf(pane.server)" class="hc" aria-hidden="true" />
          <span class="name">{{ pane.server.name }}</span>
          <button
            v-if="paneMode(pane)"
            type="button"
            class="bc-badge"
            :class="paneMode(pane)"
            :aria-pressed="paneMode(pane) !== 'off'"
            :title="paneMode(pane) === 'off' ? t('broadcast.paneOff') : t('broadcast.paneOn')"
            @click.stop="broadcast.setPane(tab, pane, paneMode(pane) === 'off')"
          >
            <ToolIcon name="broadcast" :size="12" />
            {{ paneMode(pane) === 'on' ? t('broadcast.badge') : paneMode(pane) === 'skipped' ? t('broadcast.paneSkipped') : t('broadcast.paneOffLabel') }}
          </button>
          <button type="button" class="x" :title="t('tabs.closePane')" :aria-label="t('tabs.closePane')" @click.stop="requestClosePane(tab, pane)">
            <ToolIcon name="close" :size="13" />
          </button>
        </header>
        <!-- Always on screen while the pane is: the name of a production server cannot scroll away. -->
        <div v-if="identity(pane.server).production" class="prod-banner" role="note">
          <span class="prod-chip">{{ t('identity.prodChip') }}</span>
          <span class="text">{{ t('identity.banner', { name: pane.server.name }) }}</span>
        </div>
        <div class="body">
          <TerminalView :pane="pane" :visible="visible" :focused="pane.key === tab.activePane" />
          <div v-if="tint && colorOf(pane.server)" class="tint" aria-hidden="true" />
          <ConfettiBurst v-if="party === pane.key" />
          <div v-if="gamePane === pane.key" class="play">
            <PacketGame :connected="pane.status === 'connected'" :visible="visible" @close="closeGame(pane)" />
          </div>
          <PaneStatus :pane="pane" />
          <MacroStatus :pane="pane" />
        </div>
        <!-- Where a dragged server, tab or pane would go: the half of the pane on that edge. -->
        <div v-if="dropEdge(pane.key)" class="drop" :class="dropEdge(pane.key)" aria-hidden="true">
          <span>{{ t(hover?.moves ? 'split.moveHere' : 'split.dropHere', { name: hover?.name ?? '' }) }}</span>
        </div>
      </div>
      <PaneDividers :tab="tab" />
    </div>
    </div>

    <!-- The panel stays mounted while its tab is in the background, so path, history, selection and
         transfers survive tab switches. The file-drop registry (api.ts) lets hidden panels pass drops on. -->
    <aside v-if="tab.files" class="dock" :style="{ width: dock.width.value + 'px' }">
      <div
        class="grip"
        role="separator"
        aria-orientation="vertical"
        tabindex="0"
        :aria-label="t('tabs.resizeDock')"
        :aria-valuenow="dock.width.value"
        aria-valuemin="340"
        @pointerdown.prevent="dock.startResize"
        @keydown="dock.onKeydown"
      />
      <SftpPanel v-if="sftpSid" :key="sftpSid" :sid="sftpSid" :title="focusedPane?.server.name ?? ''" :cwd="focusedPane?.cwd ?? null" @close="tab.files = false" @terminal="focusedPane && openInTerminal(focusedPane, $event)" />
      <div v-else class="wait">{{ t('tabs.needConnection') }}</div>
    </aside>
  </div>
</template>

<style scoped>
.tabview { position: absolute; inset: 0; display: flex; background: var(--term-fill); }
.main { flex: 1; min-width: 0; display: flex; flex-direction: column; }
/* The lines between the panes are PaneDividers, not a background that shows in a gap: that would lie behind the
   panes and hide the picture or the effect of the window (terminal/TerminalBackdrop.vue). */
.panes { position: relative; flex: 1; min-width: 0; min-height: 0; }
/* Broadcast input: a frame and a badge on every pane that gets the typing, a line above them all. */
.bc-banner { flex: none; display: flex; align-items: center; gap: 8px; padding: 4px 10px; background: var(--broadcast); color: var(--broadcast-fg); font-size: 12px; font-weight: 600; }
.bc-banner .text { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.bc-banner .btn.small { padding: 1px 10px; font-size: 12px; }
.pane.bc-on::after { content: ''; position: absolute; inset: 0; z-index: 2; border: 2px solid var(--broadcast); pointer-events: none; }
.pane.bc-skipped::after { content: ''; position: absolute; inset: 0; z-index: 2; border: 2px dashed var(--broadcast); pointer-events: none; }
.bc-badge { flex: none; display: inline-flex; align-items: center; gap: 4px; height: 17px; padding: 0 7px; border: none; border-radius: 999px; background: var(--broadcast); color: var(--broadcast-fg); font-size: 10px; font-weight: 700; letter-spacing: .04em; cursor: pointer; }
.bc-badge.skipped, .bc-badge.off { background: none; box-shadow: inset 0 0 0 1px var(--muted); color: var(--muted); letter-spacing: 0; font-weight: 500; }
.pane { position: absolute; min-width: 0; min-height: 0; display: flex; flex-direction: column; background: var(--term-fill); }
.pane.focused { box-shadow: inset 0 0 0 1px var(--accent); }
header { flex: none; cursor: grab; touch-action: none; user-select: none; display: flex; align-items: center; gap: 8px; height: 24px; padding: 0 4px 0 10px; background: var(--panel); border-bottom: 1px solid var(--line); font-size: 12px; }
header.lifted { opacity: .55; }
.name { flex: 1; min-width: 0; overflow: hidden; color: var(--muted); text-overflow: ellipsis; white-space: nowrap; }
.pane.focused .name { color: var(--text); }
.dot { width: 7px; height: 7px; border-radius: 50%; background: var(--muted); }
.dot.connecting { background: var(--warn); }
.dot.connected { background: var(--ok); }
.dot.failed, .dot.lost { background: var(--err); }
.x { display: grid; place-items: center; width: 20px; height: 20px; padding: 0; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); }
.x:hover { background: var(--panel-2); color: var(--text); }
.body { position: relative; flex: 1; min-height: 0; }
/* Below the status chip and the failure strip: those are never covered. */
.play { position: absolute; inset: 56px 18px auto; z-index: 2; display: flex; justify-content: center; }
.stripe { flex: none; height: 3px; background: var(--hc); }
.hc { flex: none; width: 10px; height: 10px; border-radius: 3px; background: var(--hc); }
.drop { position: absolute; z-index: 3; display: grid; place-items: center; padding: 8px; background: var(--scrim); box-shadow: inset 0 0 0 2px var(--accent); pointer-events: none; transition: inset .12s var(--ease-out); animation: fade-in .1s ease; }
.drop span { max-width: 100%; padding: 4px 10px; overflow: hidden; background: var(--panel); border: 1px solid var(--accent); border-radius: var(--r-md); color: var(--text); font-size: 12px; text-overflow: ellipsis; white-space: nowrap; }
.drop.left { inset: 0 50% 0 0; }
.drop.right { inset: 0 0 0 50%; }
.drop.top { inset: 0 0 50% 0; }
.drop.bottom { inset: 50% 0 0 0; }
/* The banner is the panel colour under a light layer of the server's colour (red when it has none), so the
   text keeps the contrast of the theme; styles/themes.test.ts checks it for every colour and theme. */
.prod-banner { position: relative; flex: none; display: flex; align-items: center; gap: 8px; padding: 3px 10px; overflow: hidden; background: var(--panel); border-bottom: 1px solid var(--line); color: var(--text); font-size: 12px; font-weight: 600; }
.prod-banner::before { content: ''; position: absolute; inset: 0; background: var(--hc, var(--host-red)); opacity: .18; pointer-events: none; }
.prod-banner > * { position: relative; }
.prod-banner .text { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tint { position: absolute; inset: 0; background: var(--hc); opacity: .07; pointer-events: none; }
.dock { position: relative; flex: none; display: flex; flex-direction: column; min-width: 0; background: var(--panel); border-left: 1px solid var(--line); }
.grip { position: absolute; left: -3px; top: 0; bottom: 0; width: 6px; z-index: 2; cursor: col-resize; touch-action: none; }
.grip:hover, .grip:focus-visible { background: var(--accent); opacity: .5; outline: none; }
.wait { padding: 24px 18px; color: var(--muted); font-size: 13px; }
</style>
