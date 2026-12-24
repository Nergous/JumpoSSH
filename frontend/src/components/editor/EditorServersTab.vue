<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { effectiveColor, moveItem, newServer, removeItem, serverIssues, type EditorState } from '../../models/editorModel'
import { hostColorVar } from '../../models/hostColors'
import ColorSwatches from '../ui/ColorSwatches.vue'
import EditorEndpointFields from './EditorEndpointFields.vue'
import EditorList from './EditorList.vue'
import EditorRouteSelect from './EditorRouteSelect.vue'
import EditorTunnels from './EditorTunnels.vue'
import SelectBox from '../ui/SelectBox.vue'
import ToolIcon from '../ui/ToolIcon.vue'

const props = defineProps<{ state: EditorState }>()

/** What the form shows of the selected server. It stays when another one is selected. */
type Part = 'login' | 'tunnels'
const PARTS: Part[] = ['login', 'tunnels']
const part = ref<Part>('login')
const { t } = useI18n()

const selected = ref<number | null>(props.state.servers[0]?.key ?? null)
const list = ref<InstanceType<typeof EditorList>>()
const detail = ref<HTMLElement>()

const current = computed(() => props.state.servers.find((s) => s.key === selected.value) ?? null)
const index = computed(() => props.state.servers.findIndex((s) => s.key === selected.value))
/** The colour the group or a tag gives while the server has none of its own. */
const inherited = computed(() => (current.value && !current.value.color ? effectiveColor(props.state, current.value) : ''))
const groupOptions = computed(() => [
  { value: '', label: t('editor.noGroup') },
  ...props.state.groups.map((g) => ({ value: g.id, label: g.name || t('editor.unnamed') })),
])
const items = computed(() =>
  props.state.servers.map((s) => ({
    key: s.key,
    label: s.name.trim() || t('editor.unnamed'),
    sub: s.user.trim() || s.host.trim() ? `${s.user.trim()}@${s.host.trim()}` : '',
    // The same as the search of the sidebar, and the port, so that a copied address is found.
    search: `${s.name} ${s.user}@${s.host}:${s.port} ${s.tags} ${props.state.groups.find((g) => g.id === s.group)?.name ?? ''}`,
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

defineExpose({ add, show })

/** Selects a saved server and opens a part of its form; the login part is ready for typing. */
async function show(serverId: string, which: Part) {
  const row = props.state.servers.find((s) => s.id === serverId)
  if (!row) return
  selected.value = row.key
  part.value = which
  await nextTick()
  void list.value?.reveal()
  if (which === 'login') detail.value?.querySelector<HTMLInputElement>('input')?.focus()
}

function onPartKey(e: KeyboardEvent) {
  if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return
  e.preventDefault()
  part.value = part.value === 'login' ? 'tunnels' : 'login'
  void nextTick(() => detail.value?.querySelector<HTMLElement>('.part.on')?.focus())
}

async function add() {
  const row = newServer()
  props.state.servers.push(row)
  selected.value = row.key
  part.value = 'login'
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
      :search-label="t('sidebar.search')"
      @select="selected = $event"
      @add="add"
      @remove="remove"
      @move="move"
    />
    <div ref="detail" class="detail">
      <p v-if="!current" class="none">{{ t('editor.servers.pick') }}</p>
      <div v-if="current" class="top">
      <div class="parts" role="tablist" :aria-label="current.name || t('editor.unnamed')" @keydown="onPartKey">
        <button v-for="p in PARTS" :id="`sv-part-${p}`" :key="p" type="button" role="tab" class="part" :class="{ on: part === p }" :aria-selected="part === p" aria-controls="sv-part-panel" :tabindex="part === p ? 0 : -1" @click="part = p">
          {{ p === 'login' ? t('tunnels.connection') : t('tunnels.title') }}<span v-if="p === 'tunnels' && current.tunnels.length" class="n">{{ current.tunnels.length }}</span>
        </button>
      </div>
      <button type="button" class="delete" @click="remove"><ToolIcon name="trash" :size="14" /> {{ t('editor.servers.remove') }}</button>
      </div>
      <div v-if="current && part === 'tunnels'" id="sv-part-panel" :key="`t${current.key}`" role="tabpanel" aria-labelledby="sv-part-tunnels">
        <EditorTunnels :rows="current.tunnels" />
      </div>
      <div v-else-if="current" id="sv-part-panel" :key="current.key" class="form" role="tabpanel" aria-labelledby="sv-part-login">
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
          <div class="wide">
            <span :id="`sv${current.key}-color`" class="lbl">{{ t('identity.color') }}</span>
            <div class="color">
              <ColorSwatches v-model="current.color" :label="t('identity.color')" :none-label="t('identity.colorInherit')" />
              <span v-if="inherited" class="hint inherited">
                <span class="dot" :style="{ background: hostColorVar(inherited) }" aria-hidden="true" />{{ t('identity.editor.inherited', { color: t(`identity.colors.${inherited}`) }) }}
              </span>
            </div>
          </div>
          <label class="check wide">
            <input v-model="current.favorite" type="checkbox">
            {{ t('editor.field.favorite') }}
          </label>
          <div class="wide">
            <label class="check">
              <input v-model="current.production" type="checkbox" :aria-describedby="`sv${current.key}-prod-hint`">
              {{ t('identity.editor.production') }}
            </label>
            <span :id="`sv${current.key}-prod-hint`" class="hint">{{ t('identity.editor.productionHint') }}</span>
          </div>
          <div class="wide">
            <label class="check">
              <input type="checkbox" :checked="!current.noMonitor" :aria-describedby="`sv${current.key}-load-hint`" @change="current.noMonitor = !($event.target as HTMLInputElement).checked">
              {{ t('monitor.editor') }}
            </label>
            <span :id="`sv${current.key}-load-hint`" class="hint">{{ t('monitor.editorHint') }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.split { display: grid; grid-template-columns: 280px minmax(0, 1fr); gap: 16px; height: 100%; min-height: 0; }
.detail { min-height: 0; overflow-y: auto; padding: 3px 6px 3px 3px; }
.form { display: grid; gap: 14px; }
.top { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 14px; }
.parts { display: flex; gap: 4px; }
.delete { display: inline-flex; align-items: center; gap: 6px; padding: 4px 12px; background: none; border: 1px solid var(--line); border-radius: 999px; color: var(--err); font-size: 12px; }
.delete:hover { border-color: var(--err); }
.part { padding: 4px 12px; background: none; border: 1px solid var(--line); border-radius: 999px; color: var(--muted); font-size: 12px; }
.part:hover { color: var(--text); }
.part.on { background: var(--panel-2); border-color: var(--accent); color: var(--text); }
.n { margin-left: 6px; color: var(--muted); }
label, .lbl { display: block; color: var(--muted); font-size: 12px; }
.color { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 14px; margin-top: 6px; }
.hint.inherited { margin: 0; color: var(--muted); }
.dot { display: inline-block; width: 9px; height: 9px; margin-right: 6px; border-radius: 50%; }
.field { display: block; margin-top: 4px; }
.extra { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 10px 12px; }
.wide { grid-column: 1 / -1; }
.hint { display: block; margin-top: 4px; color: var(--muted); font-size: 11px; }
label.check { display: flex; align-items: center; gap: 8px; color: var(--text); font-size: 13px; }
.none { margin: 12px 0; color: var(--muted); font-size: 12px; }
</style>
