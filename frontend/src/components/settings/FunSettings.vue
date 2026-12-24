<script setup lang="ts">
// Settings, General: sounds and the other small extras.
import { useI18n } from 'vue-i18n'
import { useFun } from '../../composables/useFun'

const { t } = useI18n()
const { settings, set, test } = useFun()
const checked = (e: Event) => (e.target as HTMLInputElement).checked
</script>

<template>
  <section>
    <h3>{{ t('fun.settings.title') }}</h3>
    <label class="check"><input type="checkbox" :checked="settings.soundConnected" @change="set({ soundConnected: checked($event) })"> {{ t('fun.settings.soundConnected') }}</label>
    <label class="check"><input type="checkbox" :checked="settings.soundFailed" @change="set({ soundFailed: checked($event) })"> {{ t('fun.settings.soundFailed') }}</label>
    <div v-if="settings.soundConnected || settings.soundFailed" class="row">
      <label for="settings-volume">{{ t('fun.settings.volume') }}</label>
      <input id="settings-volume" type="range" min="0" max="100" step="5" :value="settings.volume" @input="set({ volume: Number(($event.target as HTMLInputElement).value) })">
      <button type="button" class="btn small" @click="test">{{ t('fun.settings.test') }}</button>
    </div>
    <label class="check"><input type="checkbox" :checked="settings.confetti" @change="set({ confetti: checked($event) })"> {{ t('fun.settings.confetti') }}</label>
    <label class="check"><input type="checkbox" :checked="settings.game" @change="set({ game: checked($event) })"> {{ t('fun.settings.game') }}</label>
  </section>
</template>

<style scoped>
section { margin-bottom: 8px; }
h3 { margin: 14px 0 8px; font-size: 13px; font-weight: 600; }
.check { display: flex; align-items: center; gap: 8px; padding: 2px 0; }
.row { display: flex; align-items: center; gap: 10px; padding: 4px 0 6px 24px; font-size: 12px; }
.row input { width: 180px; accent-color: var(--accent); }
.small { padding: 3px 10px; font-size: 12px; }
</style>
