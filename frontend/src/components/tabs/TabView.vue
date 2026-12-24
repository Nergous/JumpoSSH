<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCloseConfirm } from '../../composables/useCloseConfirm'
import { useDockWidth } from '../../composables/useDockWidth'
import { useIdentity } from '../../composables/useIdentity'
import { useServerDrag } from '../../composables/useServerDrag'
import { connectedSid, useSessions, type Tab } from '../../composables/useSessions'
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
const { drag } = useServerDrag()

/** The edge of this pane a dragged server would be dropped on, or null. */
const dropEdge = (paneKey: string) => (props.visible && drag.value?.target?.paneKey === paneKey ? drag.value.target.edge : null)

const multi = computed(() => props.tab.panes.length > 1)
const focusedPane = computed(() => props.tab.panes.find((p) => p.key === props.tab.activePane) ?? null)
const sftpSid = computed(() => connectedSid(focusedPane.value))
</script>

<template>
  <div v-show="visible" class="tabview">
    <div class="panes" :class="tab.direction">
      <div
        v-for="pane in tab.panes"
        :key="pane.key"
        :data-pane-key="pane.key"
        class="pane"
        :class="{ focused: multi && pane.key === tab.activePane }"
        :style="{ '--hc': colorOf(pane.server) }"
        @mousedown="focusPane(tab, pane)"
        @focusin="focusPane(tab, pane)"
      >
        <div v-if="colorOf(pane.server)" class="stripe" aria-hidden="true" />
        <header v-if="multi">
          <span class="dot" :class="pane.status" />
          <span v-if="colorOf(pane.server)" class="hc" aria-hidden="true" />
          <span class="name">{{ pane.server.name }}</span>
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
          <PaneStatus :pane="pane" />
        </div>
        <!-- Where a server dragged from the sidebar would open: the half of the pane on that edge. -->
        <div v-if="dropEdge(pane.key)" class="drop" :class="dropEdge(pane.key)" aria-hidden="true">
          <span>{{ t('split.dropHere', { name: drag?.server.name ?? '' }) }}</span>
        </div>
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
      <SftpPanel v-if="sftpSid" :key="sftpSid" :sid="sftpSid" :title="focusedPane?.server.name ?? ''" @close="tab.files = false" />
      <div v-else class="wait">{{ t('tabs.needConnection') }}</div>
    </aside>
  </div>
</template>

<style scoped>
.tabview { position: absolute; inset: 0; display: flex; background: var(--term-bg); }
.panes { flex: 1; min-width: 0; display: flex; gap: 2px; background: var(--line); }
.panes.column { flex-direction: column; }
.pane { position: relative; flex: 1; min-width: 0; min-height: 0; display: flex; flex-direction: column; background: var(--term-bg); }
.pane.focused { box-shadow: inset 0 0 0 1px var(--accent); }
header { display: flex; align-items: center; gap: 8px; height: 24px; padding: 0 4px 0 10px; background: var(--panel); border-bottom: 1px solid var(--line); font-size: 12px; }
.name { flex: 1; min-width: 0; overflow: hidden; color: var(--muted); text-overflow: ellipsis; white-space: nowrap; }
.pane.focused .name { color: var(--text); }
.dot { width: 7px; height: 7px; border-radius: 50%; background: var(--muted); }
.dot.connecting { background: var(--warn); }
.dot.connected { background: var(--ok); }
.dot.failed, .dot.lost { background: var(--err); }
.x { display: grid; place-items: center; width: 20px; height: 20px; padding: 0; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); }
.x:hover { background: var(--panel-2); color: var(--text); }
.body { position: relative; flex: 1; min-height: 0; }
.stripe { flex: none; height: 3px; background: var(--hc); }
.hc { flex: none; width: 10px; height: 10px; border-radius: 3px; background: var(--hc); }
.drop { position: absolute; z-index: 3; display: grid; place-items: center; padding: 8px; background: var(--scrim); box-shadow: inset 0 0 0 2px var(--accent); pointer-events: none; }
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
