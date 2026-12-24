<script setup lang="ts">
// Header of the SFTP panel (title and actions) and the navigation row with the path bar.
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSftpFollow } from '../../composables/sftp/follow'
import { useSftpPanel } from '../../composables/sftp/panel'
import { useHotkeyBindings } from '../../composables/useHotkeyBindings'
import SftpIcon from './SftpIcon.vue'
import SftpPathBar from './SftpPathBar.vue'

defineProps<{
  title: string
  /** The folder of the shell in the terminal; null while it is not known. */
  cwd: string | null
}>()
const emit = defineEmits<{
  close: []
  /** The path bar is done (a path was entered or the edit was left): the list takes the focus back. */
  done: []
}>()

const { t } = useI18n()
const s = useSftpPanel()
const { follow, setFollow } = useSftpFollow()
const { titleWith } = useHotkeyBindings()
const pathBar = ref<InstanceType<typeof SftpPathBar>>()

async function onNavigate(path: string) {
  await s.navigate(path)
}

defineExpose({
  /** Turns the path bar into an input (Ctrl+L). */
  editPath: () => void pathBar.value?.startEdit(),
})
</script>

<template>
  <header class="head">
    <h2 class="heading">
      <SftpIcon name="folder" :size="15" />
      <span class="heading-name">{{ t('sftp.title') }}</span>
      <span class="heading-server" :title="title">{{ title }}</span>
    </h2>
    <button type="button" class="ib" :disabled="!s.ready" :title="t('sftp.actions.uploadFiles')" :aria-label="t('sftp.actions.uploadFiles')" @click="s.pickUpload(false)">
      <SftpIcon name="upload" />
    </button>
    <button type="button" class="ib" :disabled="!s.ready" :title="t('sftp.actions.uploadFolder')" :aria-label="t('sftp.actions.uploadFolder')" @click="s.pickUpload(true)">
      <SftpIcon name="upload-folder" />
    </button>
    <button type="button" class="ib" :disabled="!s.ready" :title="t('sftp.actions.newFolder')" :aria-label="t('sftp.actions.newFolder')" @click="s.startMkdir()">
      <SftpIcon name="new-folder" />
    </button>
    <button
      type="button"
      class="ib"
      :class="{ on: s.showHidden }"
      :aria-pressed="s.showHidden"
      :title="s.showHidden ? t('sftp.actions.hideHidden') : t('sftp.actions.showHidden')"
      :aria-label="t('sftp.actions.showHidden')"
      @click="s.showHidden = !s.showHidden"
    >
      <SftpIcon :name="s.showHidden ? 'eye' : 'eye-off'" />
    </button>
    <button type="button" class="ib" :title="t('sftp.close')" :aria-label="t('sftp.close')" @click="emit('close')">
      <SftpIcon name="close" />
    </button>
  </header>

  <div class="nav">
    <button type="button" class="ib" :disabled="!s.canBack" :title="t('sftp.nav.back')" :aria-label="t('sftp.nav.back')" @click="s.goBack()">
      <SftpIcon name="back" />
    </button>
    <button type="button" class="ib" :disabled="!s.canUp" :title="t('sftp.nav.up')" :aria-label="t('sftp.nav.up')" @click="s.goUp()">
      <SftpIcon name="up" />
    </button>
    <button type="button" class="ib" :disabled="!s.ready" :title="t('sftp.nav.home')" :aria-label="t('sftp.nav.home')" @click="s.goHome()">
      <SftpIcon name="home" />
    </button>
    <button type="button" class="ib" :class="{ spin: s.loading }" :title="t('sftp.nav.refresh')" :aria-label="t('sftp.nav.refresh')" @click="s.refresh()">
      <SftpIcon name="refresh" />
    </button>
    <SftpPathBar ref="pathBar" :path="s.path" :ready="s.ready" @navigate="onNavigate" @done="emit('done')" />
    <button type="button" class="ib" :disabled="!cwd" :title="cwd ? t('sftp.follow.copy', { path: cwd }) : t('sftp.follow.unknown')" :aria-label="t('sftp.follow.copyLabel')" @click="cwd && s.copyText(cwd)">
      <SftpIcon name="terminal" />
    </button>
    <button type="button" class="ib" :class="{ on: follow }" :aria-pressed="follow" :title="titleWith(t('sftp.follow.toggle'), 'files.follow')" :aria-label="t('sftp.follow.toggle')" @click="setFollow(!follow)">
      <SftpIcon name="follow" />
    </button>
  </div>
</template>

<style scoped>
.ib.on { color: var(--accent); }
.ib.spin :deep(svg) { animation: spin 1s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }

.head { display: flex; align-items: center; gap: 2px; padding: 6px 8px 4px 12px; }
.heading { flex: 1; min-width: 0; display: flex; align-items: center; gap: 6px; margin: 0; font-size: 13px; font-weight: 600; }
.heading :deep(svg) { flex: none; color: var(--accent); }
.heading-name { flex: none; }
.heading-server { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--muted); font-weight: 400; }
.nav { display: flex; align-items: center; gap: 2px; padding: 2px 8px 6px; }

@media (prefers-reduced-motion: reduce) {
  .ib.spin :deep(svg) { animation: none; }
}
</style>
