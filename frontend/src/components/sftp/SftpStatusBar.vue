<script setup lang="ts">
// Status line of the SFTP panel: counts, the short notice and the actions on the selection.
import { useI18n } from 'vue-i18n'
import { useSftpPanel } from '../../composables/sftp/panel'
import SftpIcon from './SftpIcon.vue'

const { t } = useI18n()
const s = useSftpPanel()
</script>

<template>
  <footer class="status">
    <span class="count">{{ t('sftp.status.items', { count: s.visible.length }) }}</span>
    <span v-if="s.selectedEntries.length" class="count sel">{{ t('sftp.status.selected', { count: s.selectedEntries.length }) }}</span>
    <span class="notice" role="status">{{ s.notice }}</span>
    <span class="grow" />
    <button type="button" class="ib small" :disabled="!s.selectedEntries.length" :title="t('sftp.actions.download')" :aria-label="t('sftp.actions.download')" @click="s.download(s.selectedEntries)">
      <SftpIcon name="download" :size="14" />
    </button>
    <button type="button" class="ib small" :disabled="s.selectedEntries.length !== 1" :title="t('sftp.actions.rename')" :aria-label="t('sftp.actions.rename')" @click="s.startRename(s.selectedEntries[0])">
      <SftpIcon name="rename" :size="14" />
    </button>
    <button type="button" class="ib small" :disabled="!s.selectedEntries.length" :title="t('sftp.actions.copyPath')" :aria-label="t('sftp.actions.copyPath')" @click="s.copyPath(s.selectedEntries)">
      <SftpIcon name="copy" :size="14" />
    </button>
    <button type="button" class="ib small danger" :disabled="!s.selectedEntries.length" :title="t('sftp.actions.delete')" :aria-label="t('sftp.actions.delete')" @click="s.requestRemove(s.selectedEntries)">
      <SftpIcon name="trash" :size="14" />
    </button>
  </footer>
</template>

<style scoped>
.ib.danger:hover:not(:disabled) { color: var(--err); }

.status { flex: none; display: flex; align-items: center; gap: 10px; min-height: 30px; padding: 2px 8px 2px 12px; color: var(--muted); font-size: 12px; }
.count.sel { color: var(--text); }
.notice { color: var(--ok); white-space: nowrap; }
.grow { flex: 1; }
</style>
