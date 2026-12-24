<script setup lang="ts">
// Settings, Terminal: the picture behind the terminal, the effects of the cursor (both of the current
// colour theme) and the effect of the window.
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppearance } from '../../composables/useAppearance'
import { useTheme } from '../../composables/useTheme'
import { pushToast } from '../../composables/useToasts'
import { BLUR, COVER, GLASS } from '../../models/appearance'
import type { WindowEffect } from '../../types'
import SelectBox from '../ui/SelectBox.vue'

const { t } = useI18n()
const { themeId } = useTheme()
const { current, picture, effect, set, setPicture, removePicture, setEffect } = useAppearance()

const file = ref<HTMLInputElement>()
const busy = ref(false)
async function onFile() {
  const chosen = file.value?.files?.[0]
  if (!chosen) return
  busy.value = true
  try {
    await setPicture(chosen)
  } catch {
    pushToast(t('appearance.badPicture'))
  } finally {
    busy.value = false
    if (file.value) file.value.value = '' // the same file can be chosen again
  }
}

const EFFECTS: WindowEffect[] = ['', 'mica', 'acrylic']
const effects = computed(() => EFFECTS.map((e) => ({ value: e, label: t(`appearance.effect.${e || 'none'}`) })))
const checked = (e: Event) => (e.target as HTMLInputElement).checked
const number = (e: Event) => Number((e.target as HTMLInputElement).value)
</script>

<template>
  <section>
    <h3>{{ t('appearance.title') }}</h3>
    <p class="hint">{{ t('appearance.perTheme', { theme: t(`themes.${themeId}`) }) }}</p>
    <div class="row">
      <span class="lbl">{{ t('appearance.picture') }}</span>
      <input ref="file" class="sr-only" type="file" accept="image/*" tabindex="-1" :aria-label="t('appearance.choose')" @change="onFile">
      <button type="button" class="btn small" :disabled="busy" @click="file?.click()">{{ t('appearance.choose') }}</button>
      <button v-if="picture" type="button" class="btn small" @click="removePicture">{{ t('appearance.remove') }}</button>
    </div>
    <template v-if="picture">
      <label class="row slide">
        <span class="lbl">{{ t('appearance.cover') }}</span>
        <input type="range" v-bind="COVER" :value="current.cover" @input="set({ cover: number($event) })">
        <output>{{ current.cover }}%</output>
      </label>
      <label class="row slide">
        <span class="lbl">{{ t('appearance.blur') }}</span>
        <input type="range" v-bind="BLUR" :value="current.blur" @input="set({ blur: number($event) })">
        <output>{{ current.blur }}</output>
      </label>
      <p class="hint">{{ t('appearance.coverHint') }}</p>
    </template>
  </section>
  <section>
    <h3>{{ t('appearance.cursor') }}</h3>
    <label class="check"><input type="checkbox" :checked="current.smooth" @change="set({ smooth: checked($event) })"> {{ t('appearance.smooth') }}</label>
    <label class="check"><input type="checkbox" :checked="current.trail" @change="set({ trail: checked($event) })"> {{ t('appearance.trail') }}</label>
    <label class="check"><input type="checkbox" :checked="current.glow" @change="set({ glow: checked($event) })"> {{ t('appearance.glow') }}</label>
    <p class="hint">{{ t('appearance.cursorHint') }}</p>
  </section>
  <section v-if="effect.supported">
    <h3>{{ t('appearance.window') }}</h3>
    <SelectBox id="settings-window-effect" :aria-label="t('appearance.window')" :model-value="effect.chosen" :options="effects" @update:model-value="setEffect($event as WindowEffect, t('appearance.effectFailed'))" />
    <label v-if="effect.chosen" class="row slide">
      <span class="lbl">{{ t('appearance.glass') }}</span>
      <input type="range" v-bind="GLASS" :value="current.glass" @input="set({ glass: number($event) })">
      <output>{{ current.glass }}%</output>
    </label>
    <p v-if="effect.chosen && picture" class="hint">{{ t('appearance.glassHidden') }}</p>
    <p class="hint" role="status">{{ effect.chosen !== effect.active ? t('appearance.restart') : t('appearance.windowHint') }}</p>
  </section>
</template>

<style scoped>
section { margin-bottom: 8px; }
h3 { margin: 14px 0 8px; font-size: 13px; font-weight: 600; }
.row { display: flex; align-items: center; gap: 8px; }
.lbl { flex: 0 0 170px; color: var(--muted); font-size: 12px; }
.small { padding: 5px 12px; }
.slide { margin-top: 8px; }
.slide input { flex: 1; max-width: 260px; accent-color: var(--accent); }
output { min-width: 40px; font-size: 12px; font-variant-numeric: tabular-nums; }
.check { display: flex; align-items: center; gap: 8px; padding: 2px 0; }
.hint { margin: 4px 0 8px; color: var(--muted); font-size: 12px; }
</style>
