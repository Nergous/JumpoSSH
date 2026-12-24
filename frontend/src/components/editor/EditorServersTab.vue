<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { moveItem, newServer, removeItem, serverIssues, type EditorState } from '../../models/editorModel'
import EditorEndpointFields from './EditorEndpointFields.vue'
import EditorList from './EditorList.vue'
import EditorRouteSelect from './EditorRouteSelect.vue'
import SelectBox from '../ui/SelectBox.vue'

const props = defineProps<{ state: EditorState }>()
const { t } = useI18n()

const selected = ref<number | null>(props.state.servers[0]?.key ?? null)
const list = ref<InstanceType<typeof EditorList>>()
const detail = ref<HTMLElement>()

const current = computed(() => props.state.servers.find((s) => s.key === selected.value) ?? null)
const index = computed(() => props.state.servers.findIndex((s) => s.key === selected.value))
const groupOptions = computed(() => [
  { value: '', label: t('editor.noGroup') },
  ...props.state.groups.map((g) => ({ value: g.id, label: g.name || t('editor.unnamed') })),
])
const items = computed(() =>
  props.state.servers.map((s) => ({
    key: s.key,
    label: s.name.trim() || t('editor.unnamed'),
    sub: s.user.trim() || s.host.trim() ? `${s.user.trim()}@${s.host.trim()}` : '',
    invalid: serverIssues(s).length > 0,
  })),
)

// The editor reloads its state (retry): keep the selection valid.
watch(
  () => props.state.servers,
  (list) => {
    if (!list.some((s) => s.key === selected.value)) selected.value = list[0]?.key ?? null
  },
)

defineExpose({ add })

async function add() {
  const row = newServer()
  props.state.servers.push(row)
  selected.value = row.key
  await nextTick()
  void list.value?.reveal()
  detail.value?.querySelector<HTMLInputElement>('input')?.focus()
}

function remove() {
  const i = index.value
  if (i < 0) return
  const next = removeItem(props.state.servers, i)
  selected.value = props.state.servers[next]?.key ?? null
}

function move(delta: number) {
  moveItem(props.state.servers, index.value, delta)
  void list.value?.reveal()
}
</script>

<template>
  <div class="split">
    <EditorList
      ref="list"
      :items="items"
      :selected="selected"
      :list-label="t('editor.servers.list')"
      :add-label="t('editor.servers.add')"
      :remove-label="t('editor.servers.remove')"
      :empty-text="t('editor.servers.empty')"
      @select="selected = $event"
      @add="add"
      @remove="remove"
      @move="move"
    />
    <div ref="detail" class="detail">
      <p v-if="!current" class="none">{{ t('editor.servers.pick') }}</p>
      <div v-else :key="current.key" class="form">
        <label class="name" :for="`sv${current.key}-name`">
          {{ t('editor.field.name') }}
          <input
            :id="`sv${current.key}-name`"
            v-model="current.name"
            class="field"
            :placeholder="t('editor.ph.name')"
            autocomplete="off"
            spellcheck="false"
          >
        </label>
        <EditorEndpointFields :row="current" />
        <div class="extra">
          <div>
            <label :for="`sv${current.key}-group`">{{ t('editor.field.group') }}</label>
            <SelectBox :id="`sv${current.key}-group`" v-model="current.group" :options="groupOptions" />
          </div>
          <EditorRouteSelect v-model="current.route" :routes="state.routes" :id="`sv${current.key}-route`" :label="t('editor.field.route')" />
          <label class="wide" :for="`sv${current.key}-tags`">
            {{ t('editor.field.tags') }}
            <input
              :id="`sv${current.key}-tags`"
              v-model="current.tags"
              class="field"
              :placeholder="t('editor.ph.tags')"
              autocomplete="off"
              spellcheck="false"
            >
            <span class="hint">{{ t('editor.tagsHint') }}</span>
          </label>
          <label class="check wide">
            <input v-model="current.favorite" type="checkbox">
            {{ t('editor.field.favorite') }}
          </label>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.split { display: grid; grid-template-columns: 280px minmax(0, 1fr); gap: 16px; height: 100%; min-height: 0; }
.detail { min-height: 0; overflow-y: auto; padding: 3px 6px 3px 3px; }
.form { display: grid; gap: 14px; }
label { display: block; color: var(--muted); font-size: 12px; }
.field { display: block; margin-top: 4px; }
.extra { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 10px 12px; }
.wide { grid-column: 1 / -1; }
.hint { display: block; margin-top: 4px; font-size: 11px; }
label.check { display: flex; align-items: center; gap: 8px; color: var(--text); font-size: 13px; }
.none { margin: 12px 0; color: var(--muted); font-size: 12px; }
</style>
