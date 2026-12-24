<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  moveItem,
  newHop,
  newRoute,
  removeItem,
  removeRoute,
  routeHasIssues,
  routeUsage,
  type EditorState,
} from '../../models/editorModel'
import EditorEndpointFields from './EditorEndpointFields.vue'
import EditorList from './EditorList.vue'
import SelectBox from '../ui/SelectBox.vue'

const props = defineProps<{ state: EditorState }>()
const { t } = useI18n()

const selected = ref<number | null>(props.state.routes[0]?.key ?? null)
const confirming = ref(false)
const list = ref<InstanceType<typeof EditorList>>()
const detail = ref<HTMLElement>()

const current = computed(() => props.state.routes.find((r) => r.key === selected.value) ?? null)
const index = computed(() => props.state.routes.findIndex((r) => r.key === selected.value))
const usage = computed(() => (current.value ? routeUsage(props.state, current.value.id) : null))
const routeOptions = computed(() => [
  { value: '', label: t('editor.routes.noDefault') },
  ...props.state.routes.map((r) => ({ value: r.id, label: r.name || t('editor.unnamed') })),
])
const items = computed(() =>
  props.state.routes.map((r) => {
    const u = routeUsage(props.state, r.id)
    return {
      key: r.key,
      label: r.name.trim() || t('editor.unnamed'),
      sub: u.total > 0 ? usageText(u.servers, u.groups, u.isDefault) : t('editor.routes.unused'),
      search: `${r.name} ${r.hops.map((h) => `@${h.host}:${h.port}`).join(' ')}`,
      invalid: routeHasIssues(r),
    }
  }),
)

watch(
  () => props.state.routes,
  (routes) => {
    if (!routes.some((r) => r.key === selected.value)) selected.value = routes[0]?.key ?? null
  },
)
watch(selected, () => (confirming.value = false))

function usageText(servers: number, groups: number, isDefault: boolean): string {
  return t(isDefault ? 'editor.routes.usageDefault' : 'editor.routes.usage', { servers, groups })
}

defineExpose({ add })

async function add() {
  const row = newRoute()
  props.state.routes.push(row)
  selected.value = row.key
  await nextTick()
  void list.value?.reveal()
  detail.value?.querySelector<HTMLInputElement>('input')?.focus()
}

function remove() {
  const route = current.value
  if (!route) return
  if (routeUsage(props.state, route.id).total > 0 && !confirming.value) {
    confirming.value = true
    return
  }
  doRemove()
}

function doRemove() {
  const route = current.value
  if (!route) return
  const i = index.value
  removeRoute(props.state, route.id) // replaces the array and resets every reference
  confirming.value = false
  selected.value = props.state.routes[Math.min(i, props.state.routes.length - 1)]?.key ?? null
}

function move(delta: number) {
  moveItem(props.state.routes, index.value, delta)
  void list.value?.reveal()
}

async function addHop() {
  const route = current.value
  if (!route) return
  route.hops.push(newHop())
  await nextTick()
  const hops = detail.value?.querySelectorAll('.hop')
  const last = hops?.[hops.length - 1]
  last?.scrollIntoView({ block: 'nearest' })
  last?.querySelector<HTMLInputElement>('input')?.focus()
}

function moveHop(i: number, delta: number) {
  if (current.value) moveItem(current.value.hops, i, delta)
}

function removeHop(i: number) {
  if (current.value) removeItem(current.value.hops, i)
}
</script>

<template>
  <div class="split">
    <EditorList
      ref="list"
      :items="items"
      :selected="selected"
      :list-label="t('editor.routes.list')"
      :add-label="t('editor.routes.add')"
      :remove-label="t('editor.routes.remove')"
      :empty-text="t('editor.routes.empty')"
      :search-label="t('editor.routes.search')"
      @select="selected = $event"
      @add="add"
      @remove="remove"
      @move="move"
    />
    <div ref="detail" class="detail">
      <p v-if="!current" class="none">{{ t('editor.routes.pick') }}</p>
      <div v-else :key="current.key" class="form">
        <div v-if="confirming && usage" class="warn" role="alert">
          <span>{{ t(usage.isDefault ? 'editor.routes.deleteWarnDefault' : 'editor.routes.deleteWarn', { servers: usage.servers, groups: usage.groups }) }}</span>
          <span class="warn-actions">
            <button type="button" class="btn" @click="confirming = false">{{ t('editor.routes.deleteKeep') }}</button>
            <button type="button" class="btn danger" @click="doRemove">{{ t('editor.routes.deleteConfirm') }}</button>
          </span>
        </div>
        <label :for="`rt${current.key}-name`">
          {{ t('editor.routes.name') }}
          <input
            :id="`rt${current.key}-name`"
            v-model="current.name"
            class="field"
            :placeholder="t('editor.ph.routeName')"
            autocomplete="off"
            spellcheck="false"
          >
        </label>
        <p v-if="usage" class="usage">{{ usage.total > 0 ? usageText(usage.servers, usage.groups, usage.isDefault) : t('editor.routes.unused') }}</p>
        <h4>{{ t('editor.routes.hops') }}</h4>
        <p v-if="current.hops.length === 0" class="none">{{ t('editor.routes.noHops') }}</p>
        <div v-for="(hop, i) in current.hops" :key="hop.key" class="hop">
          <div class="hop-head">
            <strong>{{ t('editor.routes.hop', { n: i + 1 }) }}</strong>
            <span class="hop-tools">
              <button type="button" class="icon" :title="t('editor.list.up')" :aria-label="t('editor.list.up')" :disabled="i === 0" @click="moveHop(i, -1)">↑</button>
              <button type="button" class="icon" :title="t('editor.list.down')" :aria-label="t('editor.list.down')" :disabled="i === current.hops.length - 1" @click="moveHop(i, 1)">↓</button>
              <button type="button" class="icon del" :title="t('editor.routes.removeHop')" :aria-label="t('editor.routes.removeHop')" @click="removeHop(i)">×</button>
            </span>
          </div>
          <EditorEndpointFields :row="hop" />
        </div>
        <button type="button" class="add" @click="addHop">{{ t('editor.routes.addHop') }}</button>
      </div>
      <div class="default">
        <label for="editor-default-route">{{ t('editor.routes.defaultRoute') }}</label>
        <SelectBox id="editor-default-route" v-model="state.defaultRoute" :options="routeOptions" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.split { display: grid; grid-template-columns: 280px minmax(0, 1fr); gap: 16px; height: 100%; min-height: 0; }
.detail { min-height: 0; overflow-y: auto; padding: 3px 6px 3px 3px; }
.form { display: grid; gap: 12px; }
label { display: block; color: var(--muted); font-size: 12px; }
.field { display: block; margin-top: 4px; }
h4 { margin: 4px 0 0; font-size: 13px; font-weight: 600; }
.usage { margin: -6px 0 0; color: var(--muted); font-size: 12px; }
.none { margin: 4px 0; color: var(--muted); font-size: 12px; }
.hop { padding: 10px 12px 12px; background: var(--panel-2); border: 1px solid var(--line); border-radius: var(--r-sm); }
.hop-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; font-size: 12px; }
.hop-tools { display: flex; gap: 2px; }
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
.icon:hover:not(:disabled) { background: var(--panel); color: var(--text); }
.icon:disabled { opacity: .3; cursor: default; }
.icon.del:hover:not(:disabled) { color: var(--err); }
.add {
  justify-self: start;
  padding: 7px 12px;
  background: none;
  border: 1px dashed var(--line);
  border-radius: var(--r-sm);
  color: var(--muted);
}
.add:hover { color: var(--text); border-color: var(--muted); }
.warn { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 12px; border: 1px solid var(--err); border-radius: var(--r-sm); font-size: 12px; }
.warn-actions { display: flex; flex: none; gap: 8px; }
.warn .btn { padding: 5px 12px; font-size: 12px; }
.btn.danger { background: var(--err); border-color: var(--err); color: var(--danger-fg); }
.default { margin-top: 18px; padding-top: 14px; border-top: 1px solid var(--line); }
</style>
