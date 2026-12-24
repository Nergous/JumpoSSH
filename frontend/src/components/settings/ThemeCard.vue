<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ThemeId } from '../../models/themes'

defineProps<{ theme: ThemeId; selected: boolean }>()
defineEmits<{ select: [] }>()
const { t } = useI18n()
</script>

<template>
  <button
    type="button"
    class="card"
    :class="{ selected }"
    :aria-label="t(`themes.${theme}`)"
    :aria-pressed="selected"
    @click="$emit('select')"
  >
    <!-- data-theme re-scopes the colour tokens, so the mini preview shows this theme's colours -->
    <div class="preview" :data-theme="theme">
      <div class="side"><i /><i /><i /><i /></div>
      <div class="term"><i /><i /><i /></div>
    </div>
    <div class="name">
      <span>{{ t(`themes.${theme}`) }}</span>
      <span class="check">✓</span>
    </div>
  </button>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 8px;
  text-align: left;
  background: none;
  border: 2px solid var(--line);
  border-radius: var(--r-md);
}
.card:hover { border-color: var(--muted); }
.card.selected { border-color: var(--accent); }
.name { display: flex; align-items: center; justify-content: space-between; padding: 0 2px 2px; font-weight: 500; }
.check { color: var(--accent); visibility: hidden; }
.selected .check { visibility: visible; }

.preview {
  display: flex;
  height: 84px;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--r-sm);
  background: var(--term-bg);
}
.side {
  width: 34%;
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 8px 7px;
  background: var(--panel);
  border-right: 1px solid var(--line);
}
.side i { display: block; height: 8px; border-radius: 4px; background: var(--panel-2); }
.side i:first-child { width: 60%; background: var(--accent); }
.term { flex: 1; display: flex; flex-direction: column; gap: 6px; padding: 8px; }
.term i { display: block; height: 6px; border-radius: 3px; background: var(--muted); opacity: .55; }
.term i:nth-child(1) { width: 70%; }
.term i:nth-child(2) { width: 90%; background: var(--text); opacity: .8; }
.term i:nth-child(3) { width: 45%; background: var(--accent); opacity: 1; }
</style>
