<script setup lang="ts">
// Shown while "Follow terminal" is on but the shell has not said where it is: what to add to its start file.
import { useI18n } from 'vue-i18n'
import { SHELL_SNIPPETS, type ShellName } from '../../models/shellIntegration'

const emit = defineEmits<{ copy: [text: string]; off: [] }>()
const { t } = useI18n()
const SHELLS: { id: ShellName; file: string }[] = [
  { id: 'bash', file: '~/.bashrc' },
  { id: 'zsh', file: '~/.zshrc' },
]
</script>

<template>
  <div class="hint" role="note">
    <p>{{ t('sftp.follow.hint') }}</p>
    <div class="actions">
      <button v-for="s in SHELLS" :key="s.id" type="button" class="btn small" :title="t('sftp.follow.snippetTitle', { file: s.file })" @click="emit('copy', SHELL_SNIPPETS[s.id])">
        {{ t('sftp.follow.snippet', { shell: s.id }) }}
      </button>
      <button type="button" class="btn small" @click="emit('off')">{{ t('sftp.follow.off') }}</button>
    </div>
  </div>
</template>

<style scoped>
.hint { margin: 0 8px 6px; padding: 7px 10px; background: var(--panel-2); border: 1px solid var(--line); border-radius: var(--r-sm); font-size: 12px; }
p { margin: 0 0 6px; }
.actions { display: flex; flex-wrap: wrap; gap: 6px; }
.btn.small { padding: 2px 10px; font-size: 12px; }
</style>