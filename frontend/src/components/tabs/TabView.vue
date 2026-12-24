<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCloseConfirm } from '../../composables/useCloseConfirm'
import { useDockWidth } from '../../composables/useDockWidth'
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
        class="pane"
        :class="{ focused: multi && pane.key === tab.activePane }"
        @mousedown="focusPane(tab, pane)"
        @focusin="focusPane(tab, pane)"
      >
        <header v-if="multi">
          <span class="dot" :class="pane.status" />
          <span class="name">{{ pane.server.name }}</span>
          <button type="button" class="x" :title="t('tabs.closePane')" :aria-label="t('tabs.closePane')" @click.stop="requestClosePane(tab, pane)">
            <ToolIcon name="close" :size="13" />
          </button>
        </header>
        <div class="body">
          <TerminalView :pane="pane" :visible="visible" :focused="pane.key === tab.activePane" />
          <PaneStatus :pane="pane" />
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
.dock { position: relative; flex: none; display: flex; flex-direction: column; min-width: 0; background: var(--panel); border-left: 1px solid var(--line); }
.grip { position: absolute; left: -3px; top: 0; bottom: 0; width: 6px; z-index: 2; cursor: col-resize; touch-action: none; }
.grip:hover, .grip:focus-visible { background: var(--accent); opacity: .5; outline: none; }
.wait { padding: 24px 18px; color: var(--muted); font-size: 13px; }
</style>
