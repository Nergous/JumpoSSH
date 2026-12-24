<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { groupHasIssues, moveItem, newGroup, removeGroup, setTagColor, tagsInUse, type EditorState } from '../../models/editorModel'
import ColorSwatches from '../ui/ColorSwatches.vue'
import EditorRouteSelect from './EditorRouteSelect.vue'

const props = defineProps<{ state: EditorState }>()
const { t } = useI18n()
const root = ref<HTMLElement>()
const tags = computed(() => tagsInUse(props.state))

async function add() {
  props.state.groups.push(newGroup())
  await nextTick()
  const rows = root.value?.querySelectorAll('.row')
  const last = rows?.[rows.length - 1]
  last?.scrollIntoView({ block: 'nearest' })
  last?.querySelector<HTMLInputElement>('input')?.focus()
}
</script>

<template>
  <div ref="root" class="groups">
    <p v-if="state.groups.length === 0" class="none">{{ t('editor.groups.empty') }}</p>
    <div v-for="(g, i) in state.groups" :key="g.key" class="row">
      <label :for="`gr${g.key}-name`">
        {{ t('editor.groups.name') }}
        <input
          :id="`gr${g.key}-name`"
          v-model="g.name"
          class="field"
          :class="{ bad: groupHasIssues(g) && g.name !== '' }"
          :placeholder="t('editor.ph.groupName')"
          autocomplete="off"
          spellcheck="false"
        >
      </label>
      <EditorRouteSelect v-model="g.route" :routes="state.routes" :id="`gr${g.key}-route`" :label="t('editor.groups.route')" />
      <div class="tools">
        <span v-if="groupHasIssues(g)" class="mark" role="img" :title="t('editor.invalid')" :aria-label="t('editor.invalid')" />
        <button type="button" class="icon" :title="t('editor.list.up')" :aria-label="t('editor.list.up')" :disabled="i === 0" @click="moveItem(state.groups, i, -1)">↑</button>
        <button type="button" class="icon" :title="t('editor.list.down')" :aria-label="t('editor.list.down')" :disabled="i === state.groups.length - 1" @click="moveItem(state.groups, i, 1)">↓</button>
        <button type="button" class="icon del" :title="t('editor.groups.remove')" :aria-label="t('editor.groups.remove')" @click="removeGroup(state, g.id)">×</button>
      </div>
      <div class="marks">
        <span class="lbl">{{ t('identity.editor.groupColor') }}</span>
        <ColorSwatches v-model="g.color" :label="`${t('identity.editor.groupColor')}: ${g.name || t('editor.unnamed')}`" :none-label="t('identity.colorNone')" />
        <label class="check" :title="t('identity.editor.groupProductionTitle')">
          <input v-model="g.production" type="checkbox">
          {{ t('identity.editor.groupProduction') }}
        </label>
      </div>
    </div>
    <button type="button" class="add" @click="add">{{ t('editor.groups.add') }}</button>

    <section class="tagcolors" :aria-label="t('identity.editor.tagColors')">
      <h3>{{ t('identity.editor.tagColors') }}</h3>
      <p class="none">{{ tags.length ? t('identity.editor.tagColorsHint') : t('identity.editor.tagColorsEmpty') }}</p>
      <div v-for="tag in tags" :key="tag.toLowerCase()" class="tagrow">
        <span class="tagname">{{ tag }}</span>
        <ColorSwatches
          :model-value="state.tagColors[tag.toLowerCase()] ?? ''"
          :label="t('identity.tagColor', { tag })"
          :none-label="t('identity.colorNone')"
          @update:model-value="setTagColor(state, tag, $event)"
        />
      </div>
    </section>
  </div>
</template>

<style scoped>
.groups { height: 100%; overflow-y: auto; padding: 3px 6px 3px 3px; }
.row { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) auto; gap: 8px 12px; align-items: end; margin-bottom: 14px; }
label, .lbl { display: block; color: var(--muted); font-size: 12px; }
.marks { grid-column: 1 / -1; display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; }
label.check { display: flex; align-items: center; gap: 6px; margin-left: 8px; color: var(--text); font-size: 13px; }
.tagcolors { margin-top: 22px; padding-top: 14px; border-top: 1px solid var(--line); }
.tagcolors h3 { margin: 0 0 6px; font-size: 13px; font-weight: 600; }
.tagrow { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; margin-bottom: 8px; }
.tagname { flex: none; width: 150px; overflow: hidden; font-size: 13px; text-overflow: ellipsis; white-space: nowrap; }
.field { display: block; margin-top: 4px; }
.field.bad { border-color: var(--err); }
.tools { display: flex; align-items: center; gap: 2px; height: 34px; }
.mark { width: 8px; height: 8px; margin-right: 6px; border-radius: 50%; background: var(--err); }
.icon {
  display: grid;
  place-items: center;
  width: 28px;
  height: 28px;
  padding: 0;
  background: none;
  border: 1px solid transparent;
  border-radius: var(--r-sm);
  color: var(--muted);
  font-size: 16px;
  line-height: 1;
}
.icon:hover:not(:disabled) { background: var(--panel-2); color: var(--text); }
.icon:disabled { opacity: .3; cursor: default; }
.icon.del:hover:not(:disabled) { color: var(--err); }
.none { margin: 4px 0 10px; color: var(--muted); font-size: 12px; }
.add {
  padding: 7px 12px;
  background: none;
  border: 1px dashed var(--line);
  border-radius: var(--r-sm);
  color: var(--muted);
}
.add:hover { color: var(--text); border-color: var(--muted); }
</style>
