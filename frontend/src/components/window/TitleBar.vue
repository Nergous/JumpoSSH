<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { windowControls } from '../../api'
import icon from '../../assets/icon.png'
import { useTabWindows } from '../../composables/useTabWindows'
import { safe } from '../../composables/useToasts'
import { isMainWindow } from '../../lib/windowRole'

const { t } = useI18n()
const windows = useTabWindows()
const maximised = ref(false)
// For the styles: a maximised window has no resize edges (base.css).
watch(maximised, (on) => document.documentElement.toggleAttribute('data-maximised', on))

async function refresh() {
  try {
    maximised.value = await windowControls.isMaximised()
  } catch {
    /* no window (tests, plain browser) */
  }
}

// The window can be maximised by double click, snap or keyboard, so follow its size.
onMounted(() => {
  void refresh()
  window.addEventListener('resize', refresh)
})
let refreshTimer: ReturnType<typeof setTimeout> | undefined
onBeforeUnmount(() => {
  window.removeEventListener('resize', refresh)
  clearTimeout(refreshTimer)
})

function close() {
  // The main window asks to quit the program; an extra window only closes itself.
  if (isMainWindow) void safe(() => windowControls.close(), t('titlebar.closeFailed'))
  else windows.requestClose()
}

function toggle() {
  windowControls.toggleMaximise()
  clearTimeout(refreshTimer)
  refreshTimer = setTimeout(refresh, 150)
}
</script>

<template>
  <div class="titlebar">
    <!-- The framework turns elements with --wails-draggable:drag into window drag handles; double click maximises (done here). -->
    <div class="drag" @dblclick="toggle">
      <img :src="icon" alt="" width="16" height="16" draggable="false">
      <span class="title">{{ t('app.title') }}</span>
    </div>
    <div class="controls">
      <button type="button" :title="t('titlebar.minimize')" :aria-label="t('titlebar.minimize')" @click="windowControls.minimise()">
        <svg aria-hidden="true" viewBox="0 0 10 10" width="10" height="10"><path d="M0 5h10" /></svg>
      </button>
      <button
        type="button"
        :title="maximised ? t('titlebar.restore') : t('titlebar.maximize')"
        :aria-label="maximised ? t('titlebar.restore') : t('titlebar.maximize')"
        @click="toggle"
      >
        <svg aria-hidden="true" v-if="!maximised" viewBox="0 0 10 10" width="10" height="10"><rect x=".5" y=".5" width="9" height="9" /></svg>
        <svg aria-hidden="true" v-else viewBox="0 0 10 10" width="10" height="10">
          <path d="M2.5 2.5V.5h7v7h-2" /><rect x=".5" y="2.5" width="7" height="7" />
        </svg>
      </button>
      <button type="button" class="close" :title="t('titlebar.close')" :aria-label="t('titlebar.close')" @click="close">
        <svg aria-hidden="true" viewBox="0 0 10 10" width="10" height="10"><path d="M0 0l10 10M10 0L0 10" /></svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
.titlebar {
  display: flex;
  flex: none;
  height: var(--titlebar-h);
  background: var(--panel);
  border-bottom: 1px solid var(--line);
  user-select: none;
}
.drag {
  --wails-draggable: drag;
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  padding-left: 12px;
}
.drag img { pointer-events: none; }
.title { color: var(--muted); font-size: 12px; white-space: nowrap; }
.controls { --wails-draggable: no-drag; display: flex; }
.controls button {
  display: grid;
  place-items: center;
  width: 46px;
  background: none;
  border: none;
  border-radius: 0;
  color: var(--text);
}
.controls button:hover { background: var(--panel-2); }
.controls button.close:hover { background: #c42b1c; color: #fff; }
svg { fill: none; stroke: currentColor; stroke-width: 1; }
</style>
