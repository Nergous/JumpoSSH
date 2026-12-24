<script setup lang="ts">
// Quick connect in the sidebar list: the typed "user@host:port" as an extra row, or the recent
// addresses while the search box is empty.
import { useI18n } from 'vue-i18n'
import { useQuickConnect } from '../../composables/useQuickConnect'
import AppIcon from '../ui/AppIcon.vue'
import ToolIcon from '../ui/ToolIcon.vue'
import SidebarRow from './SidebarRow.vue'

const { t } = useI18n()
const { recent, spec, showRow, showRecent, connectTo, clearRecent } = useQuickConnect()
</script>

<template>
  <section v-if="showRow" class="group">
    <ul role="listbox" :aria-label="t('extra.quick.listLabel')">
      <SidebarRow :label="t('extra.quick.connectTo', { spec })" :detail="t('extra.quick.hint')" :title="t('extra.quick.hint')" @activate="connectTo(spec, $event.shiftKey)">
        <template #avatar><AppIcon name="key" :size="14" /></template>
      </SidebarRow>
    </ul>
  </section>
  <section v-if="showRecent" class="group">
    <div class="section recent-head">
      <span class="sec-btn static"><span class="sec-title">{{ t('extra.quick.recent') }}</span></span>
      <button type="button" class="clear" :title="t('extra.quick.clearRecent')" :aria-label="t('extra.quick.clearRecent')" @click="clearRecent">
        <ToolIcon name="close" :size="12" />
      </button>
    </div>
    <ul role="listbox" :aria-label="t('extra.quick.recentLabel')">
      <SidebarRow v-for="r in recent" :key="r" :label="r" :title="t('sidebar.splitHere')" @activate="connectTo(r, $event.shiftKey)">
        <template #avatar><ToolIcon name="chevronRight" :size="14" /></template>
      </SidebarRow>
    </ul>
  </section>
</template>

<style scoped>
ul { margin: 0; padding: 0; list-style: none; }
/* The heading of the recent addresses looks like a group heading of the list (AppSidebar.vue) but is not a button. */
.section { margin-top: 6px; }
.sec-btn { display: flex; align-items: center; gap: 6px; width: 100%; padding: 4px 6px; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); font-size: 11px; font-weight: 600; letter-spacing: .04em; text-transform: uppercase; text-align: left; }
.sec-btn.static { cursor: default; }
.recent-head { display: flex; align-items: center; }
.recent-head .sec-btn { flex: 1; width: auto; min-width: 0; }
.clear { display: grid; place-items: center; flex: none; width: 22px; height: 22px; padding: 0; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); }
.clear:hover { background: var(--bg); color: var(--text); }
.sec-title { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
