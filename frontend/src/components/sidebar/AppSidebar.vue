<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '../../api'
import { writeClipboard } from '../../lib/clipboard'
import { useAsk } from '../../composables/useAsk'
import { useContextMenu } from '../../composables/useContextMenu'
import { useHotkeyBindings } from '../../composables/useHotkeyBindings'
import { registerSearch } from '../../composables/useSidebarFocus'
import { useQuickConnect } from '../../composables/useQuickConnect'
import { useServers } from '../../composables/useServers'
import { useSessions } from '../../composables/useSessions'
import { pushToast, safe } from '../../composables/useToasts'
import { useUpdates } from '../../composables/useUpdates'
import { describeReload, diffLists } from '../../models/reloadModel'
import { addressOf, buildAddMenu, buildServerMenu, toggledTags, type ServerMenuCtx } from '../../models/serverMenuModel'
import type { ServerView } from '../../types'
import { hue, initials } from '../../lib/utils'
import AppIcon from '../ui/AppIcon.vue'
import ToolIcon from '../ui/ToolIcon.vue'

const emit = defineEmits<{ edit: []; add: [what: 'server' | 'route']; settings: []; help: [] }>()

const { t } = useI18n()
const { titleWith } = useHotkeyBindings()
const { servers, groups, routes, error, filter, tag, tags, sections, isCollapsed, toggleCollapsed, load, toggleFavorite, onlyMatch } = useServers()
const { openTab, openInSplit } = useSessions()
const { info, open: openUpdate } = useUpdates()
const { recent, spec, showRow, showRecent, connectTo, clearRecent } = useQuickConnect()

const updateVersion = computed(() => (info.value?.available ? info.value.version : ''))
const searchInput = ref<HTMLInputElement>()
const listEl = ref<HTMLElement>()

onMounted(() => registerSearch(searchInput.value ?? null))
onBeforeUnmount(() => registerSearch(null))

function sectionTitle(kind: string, title: string): string {
  if (kind === 'favorites') return t('sidebar.favorites')
  if (kind === 'ungrouped') return t('sidebar.ungrouped')
  return title
}

function connect(s: ServerView, e?: MouseEvent | KeyboardEvent) {
  if (e?.shiftKey) openInSplit(s)
  else openTab(s)
}

/** Enter in the search box: the only saved match, else the "Connect to <text>" row when it is shown. */
function onSearchEnter(e: KeyboardEvent) {
  const only = onlyMatch()
  if (only) {
    openTab(only)
    filter.value = ''
  } else if (showRow.value) {
    void connectTo(spec.value, e.shiftKey)
  }
}

function openFolder() {
  void safe(() => api.openConfigDir(), t('sidebar.openFolderFailed'))
}

// --- reload: always say what happened -------------------------------------------------------------
const reloading = ref(false)

async function reload() {
  if (reloading.value) return
  reloading.value = true
  const before = { servers: servers.value, groups: groups.value, routes: routes.value } // load() replaces the arrays
  try {
    const ok = await load()
    if (!ok) {
      if (error.value) pushToast(t('extra.reload.failed'))
      return
    }
    const d = diffLists(before, { servers: servers.value, groups: groups.value, routes: routes.value })
    pushToast(describeReload(d, servers.value.length, t), 'info')
  } finally {
    reloading.value = false
  }
}

// --- context menu of a server and the "+" menu -----------------------------------------------------
const menu = useContextMenu()
const { confirm, input } = useAsk()

/** Runs a change of one server; the list is re-read afterwards, a failure becomes a toast. */
async function change(call: () => Promise<void>) {
  await safe(call, t('extra.menu.failed'))
  await load()
}

const menuCtx: ServerMenuCtx = {
  t: (key, params) => t(key, params ?? {}),
  get groups() { return groups.value },
  get allTags() { return tags.value },
  connect: (s) => openTab(s),
  openInPane: (s) => openInSplit(s),
  toggleFavorite: (s) => void toggleFavorite(s),
  setGroup: (s, g) => void change(() => api.setServerGroup(s.id, g)),
  toggleTag: (s, x) => void change(() => api.setServerTags(s.id, toggledTags(s, x))),
  newTag: (s) => void addTag(s),
  copyAddress: (s) => void copyAddress(s),
  edit: () => emit('edit'),
  remove: (s) => void removeServer(s),
  drill: (entries) => menu.replace(entries),
}

async function addTag(s: ServerView) {
  const name = await input({
    title: t('extra.menu.newTagTitle'), confirm: t('extra.menu.newTagConfirm'), input: { label: t('extra.menu.newTagLabel') },
  })
  if (!name) return
  const known = tags.value.find((x) => x.toLowerCase() === name.toLowerCase()) // keep the spelling already in use
  void change(() => api.setServerTags(s.id, toggledTags({ ...s, tags: s.tags.filter((x) => x.toLowerCase() !== name.toLowerCase()) }, known ?? name)))
}

async function copyAddress(s: ServerView) {
  const text = addressOf(s)
  if (await writeClipboard(text)) pushToast(t('extra.menu.copied', { text }), 'info')
  else pushToast(t('extra.copyFailed'))
}

async function removeServer(s: ServerView) {
  const ok = await confirm({
    title: t('extra.menu.deleteTitle', { name: s.name }), text: t('extra.menu.deleteText'), confirm: t('extra.menu.deleteConfirm'), danger: true,
  })
  if (ok) await change(() => api.deleteServer(s.id))
}

function onServerMenu(e: MouseEvent, s: ServerView) {
  e.preventDefault()
  let { clientX: x, clientY: y } = e
  if (x === 0 && y === 0) {
    // The menu key or Shift+F10: there is no pointer, so open at the row.
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect()
    x = r.left + 24
    y = r.top + r.height / 2
  }
  menu.open(x, y, buildServerMenu(s, menuCtx), s.name)
}

function onAddMenu(e: MouseEvent) {
  menu.openBelow(e.currentTarget as HTMLElement, buildAddMenu((k) => t(k), { server: () => emit('add', 'server'), route: () => emit('add', 'route') }), t('extra.menu.add'))
}
/** Arrow keys move between servers (across groups); Enter/Space connect. */
function onRowKey(e: KeyboardEvent, activate: (e: KeyboardEvent) => void) {
  const row = e.currentTarget as HTMLElement
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    activate(e)
  } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp' || e.key === 'Home' || e.key === 'End') {
    e.preventDefault()
    const rows = [...(listEl.value?.querySelectorAll<HTMLElement>('[role="option"]') ?? [])]
    const i = rows.indexOf(row)
    const next = e.key === 'Home' ? rows[0] : e.key === 'End' ? rows[rows.length - 1] : rows[i + (e.key === 'ArrowDown' ? 1 : -1)]
    next?.focus()
  }
}
</script>

<template>
  <aside>
    <header>
      <h1>{{ t('sidebar.title') }}</h1>
      <div class="actions">
        <button type="button" :title="t('extra.menu.add')" :aria-label="t('extra.menu.add')" aria-haspopup="menu" @click="onAddMenu"><AppIcon name="plus" /></button>
        <button type="button" :title="t('sidebar.edit')" :aria-label="t('sidebar.edit')" @click="$emit('edit')"><AppIcon name="edit" /></button>
        <button type="button" :title="t('sidebar.reload')" :aria-label="t('sidebar.reload')" :aria-busy="reloading" :disabled="reloading" @click="reload"><AppIcon name="reload" /></button>
        <button type="button" :title="t('sidebar.openFolder')" :aria-label="t('sidebar.openFolder')" @click="openFolder"><AppIcon name="folder" /></button>
        <button type="button" :title="titleWith(t('sidebar.settings'), 'settings.open')" :aria-label="t('sidebar.settings')" @click="$emit('settings')"><AppIcon name="settings" /></button>
        <button type="button" :title="titleWith(t('sidebar.help'), 'help.open')" :aria-label="t('sidebar.help')" @click="$emit('help')"><AppIcon name="help" /></button>
      </div>
    </header>
    <button v-if="updateVersion" type="button" class="update" @click="openUpdate()">
      <ToolIcon name="download" :size="14" /> {{ t('sidebar.updateAvailable', { version: updateVersion }) }}
    </button>
    <input
      ref="searchInput"
      v-model="filter"
      class="field filter"
      type="search"
      :placeholder="t('sidebar.search')"
      :aria-label="t('sidebar.search')"
      :title="titleWith(t('sidebar.search'), 'search.focus')"
      autocomplete="off"
      spellcheck="false"
      @keydown.enter="onSearchEnter"
    >
    <div v-if="tags.length" class="tags" role="group" :aria-label="t('sidebar.allTags')">
      <button type="button" class="tag" :class="{ on: tag === '' }" :aria-pressed="tag === ''" @click="tag = ''">{{ t('sidebar.allTags') }}</button>
      <button v-for="x in tags" :key="x" type="button" class="tag" :class="{ on: tag.toLowerCase() === x.toLowerCase() }" :aria-pressed="tag.toLowerCase() === x.toLowerCase()" @click="tag = tag.toLowerCase() === x.toLowerCase() ? '' : x">
        {{ x }}
      </button>
    </div>
    <div v-if="error" class="error" role="alert">{{ error }}</div>
    <div ref="listEl" class="list">
      <!-- Quick connect: the typed "user@host:port" as an extra row, or the recent specs while the box is empty. -->
      <section v-if="showRow" class="group">
        <ul role="listbox" :aria-label="t('extra.quick.listLabel')">
          <li class="server" role="presentation">
            <div
              class="option"
              role="option"
              tabindex="0"
              :aria-selected="false"
              :title="t('extra.quick.hint')"
              @click="connectTo(spec, $event.shiftKey)"
              @keydown="onRowKey($event, (ev) => connectTo(spec, ev.shiftKey))"
            >
              <span class="avatar quick-avatar" aria-hidden="true"><AppIcon name="key" :size="14" /></span>
              <div class="info">
                <div class="name">{{ t('extra.quick.connectTo', { spec }) }}</div>
                <div class="addr">{{ t('extra.quick.hint') }}</div>
              </div>
            </div>
          </li>
        </ul>
      </section>
      <section v-if="showRecent" class="group">
        <div class="section recent-head">
          <span class="sec-btn static"><span class="sec-title">{{ t('extra.quick.recent') }}</span></span>
          <button type="button" class="clear" :title="t('extra.quick.clearRecent')" :aria-label="t('extra.quick.clearRecent')" @click="clearRecent">
            <ToolIcon name="close" :size="12" />
          </button>
        </div>
        <ul role="listbox" :aria-label="t('extra.quick.recentLabel')">
          <li v-for="r in recent" :key="r" class="server" role="presentation">
            <div
              class="option"
              role="option"
              tabindex="0"
              :aria-selected="false"
              :title="t('sidebar.splitHere')"
              @click="connectTo(r, $event.shiftKey)"
              @keydown="onRowKey($event, (ev) => connectTo(r, ev.shiftKey))"
            >
              <span class="avatar quick-avatar" aria-hidden="true"><ToolIcon name="chevronRight" :size="14" /></span>
              <div class="info">
                <div class="name">{{ r }}</div>
              </div>
            </div>
          </li>
        </ul>
      </section>
      <p v-if="servers.length === 0 && !error" class="empty">{{ t('sidebar.emptyList') }}</p>
      <p v-else-if="sections.length === 0 && !error && !showRow" class="empty">{{ t('sidebar.noMatches') }}</p>
      <!-- One listbox per group: options hold text only, the group header and the favourite star are
           siblings, so no interactive element sits inside an option. -->
      <section v-for="sec in sections" :key="sec.key" class="group">
        <div class="section">
          <button
            type="button"
            class="sec-btn"
            :aria-expanded="!isCollapsed(sec.key)"
            :title="isCollapsed(sec.key) ? t('sidebar.expand') : t('sidebar.collapse')"
            @click="toggleCollapsed(sec.key)"
          >
            <ToolIcon :name="isCollapsed(sec.key) ? 'chevronRight' : 'chevronDown'" :size="13" />
            <span class="sec-title">{{ sectionTitle(sec.kind, sec.title) }}</span>
            <span class="sec-count">{{ sec.servers.length }}</span>
          </button>
        </div>
        <ul v-if="!isCollapsed(sec.key)" role="listbox" :aria-label="sectionTitle(sec.kind, sec.title)">
          <li v-for="s in sec.servers" :key="sec.key + s.id" class="server" role="presentation" @contextmenu="onServerMenu($event, s)">
            <div
              class="option"
              role="option"
              tabindex="0"
              :aria-selected="false"
              :title="t('sidebar.splitHere')"
              @click="connect(s, $event)"
              @keydown="onRowKey($event, () => connect(s, $event))"
            >
              <span class="avatar" :style="{ '--h': hue(s.name) }" aria-hidden="true">{{ initials(s.name) }}</span>
              <div class="info">
                <div class="name">{{ s.name }}</div>
                <div class="addr">{{ s.user }}@{{ s.host }}:{{ s.port }}</div>
                <div v-if="s.routeName || s.tags.length" class="meta">
                  <span v-if="s.routeName" class="route">{{ t('sidebar.via', { route: s.routeName }) }}</span>
                  <span v-for="x in s.tags" :key="x" class="chip">{{ x }}</span>
                </div>
              </div>
              <span v-if="s.hasPassword" class="key" role="img" :title="t('sidebar.passwordSaved')" :aria-label="t('sidebar.passwordSaved')"><AppIcon name="key" :size="14" /></span>
            </div>
            <button
              type="button"
              class="star"
              :class="{ on: s.favorite }"
              :title="s.favorite ? t('sidebar.unfavorite') : t('sidebar.favorite')"
              :aria-label="`${s.favorite ? t('sidebar.unfavorite') : t('sidebar.favorite')}: ${s.name}`"
              :aria-pressed="s.favorite"
              @click="toggleFavorite(s)"
            >
              <ToolIcon :name="s.favorite ? 'starFilled' : 'star'" :size="14" />
            </button>
          </li>
        </ul>
      </section>
    </div>
  </aside>
</template>

<style scoped>
aside {
  flex: none;
  width: 300px;
  display: flex;
  flex-direction: column;
  background: var(--panel);
  border-right: 1px solid var(--line);
}
header { display: flex; align-items: center; justify-content: space-between; padding: 14px 14px 6px; }
h1 { margin: 0; font-size: 15px; font-weight: 600; letter-spacing: .02em; }
.actions button {
  display: inline-grid; place-items: center; width: 30px; height: 28px;
  background: none; border: 1px solid transparent; border-radius: var(--r-sm); color: var(--muted);
}
.actions button:hover { background: var(--panel-2); color: var(--text); }
.actions button:disabled { opacity: .6; cursor: default; }
.update {
  display: flex; align-items: center; gap: 8px; margin: 4px 14px 8px; padding: 6px 10px;
  background: var(--panel-2); border: 1px solid var(--accent); border-radius: var(--r-sm); color: var(--accent); font-size: 12px;
}
.filter { width: auto; margin: 4px 14px 8px; padding: 7px 10px; }
.tags { display: flex; flex-wrap: wrap; gap: 4px; max-height: 76px; margin: 0 14px 8px; overflow-y: auto; }
.tag { padding: 1px 8px; background: none; border: 1px solid var(--line); border-radius: 999px; color: var(--muted); font-size: 11px; line-height: 18px; }
.tag:hover { color: var(--text); }
.tag.on { background: var(--accent); border-color: var(--accent); color: var(--accent-fg); }
.error { margin: 0 14px 10px; padding: 8px 10px; border-radius: var(--r-sm); background: var(--err-bg); color: var(--err-fg); font-size: 12px; white-space: pre-wrap; }
/* The scrollbar track is always reserved: rows keep their width whether or not the list scrolls. */
.list { flex: 1; margin: 0; padding: 0 0 12px 8px; overflow-y: scroll; }
ul { margin: 0; padding: 0; list-style: none; }
li.server { position: relative; display: flex; align-items: center; border-radius: var(--r-md); }
li.server:hover { background: var(--panel-2); }
.option { flex: 1; min-width: 0; display: flex; align-items: center; gap: 10px; padding: 7px 34px 7px 10px; border-radius: var(--r-md); cursor: pointer; }
.option:focus-visible { outline-offset: -2px; }
.empty { margin: 0; padding: 10px 12px; color: var(--muted); font-size: 12px; }
.section { margin-top: 6px; }
.sec-btn { display: flex; align-items: center; gap: 6px; width: 100%; padding: 4px 6px; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); font-size: 11px; font-weight: 600; letter-spacing: .04em; text-transform: uppercase; text-align: left; }
.sec-btn:hover { color: var(--text); }
.sec-btn.static { cursor: default; }
.sec-btn.static:hover { color: var(--muted); }
.recent-head { display: flex; align-items: center; }
.recent-head .sec-btn { flex: 1; width: auto; min-width: 0; }
.clear { display: grid; place-items: center; flex: none; width: 22px; height: 22px; padding: 0; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); }
.clear:hover { background: var(--bg); color: var(--text); }
.quick-avatar { background: var(--panel-2); border: 1px solid var(--line); color: var(--muted); }
li.server:hover .quick-avatar { background: var(--bg); }
.sec-title { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.sec-count { font-weight: 400; }
.avatar {
  display: grid; place-items: center; flex: none; width: 32px; height: 32px; border-radius: 50%;
  background: hsl(var(--h) var(--av-s) var(--av-l)); color: var(--av-fg); font-size: 12px; font-weight: 600; letter-spacing: .02em;
}
.info { flex: 1; min-width: 0; }
.name { overflow: hidden; font-weight: 500; text-overflow: ellipsis; white-space: nowrap; }
.addr { overflow: hidden; color: var(--muted); font-size: 12px; text-overflow: ellipsis; white-space: nowrap; }
.meta { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 2px; }
.route { color: var(--muted); font-size: 11px; }
.chip { padding: 0 6px; background: var(--panel-2); border-radius: 999px; color: var(--muted); font-size: 10px; line-height: 15px; }
li.server:hover .chip { background: var(--bg); }
.key { display: flex; color: var(--warn); }
.star { position: absolute; right: 6px; top: 50%; transform: translateY(-50%); display: grid; place-items: center; width: 24px; height: 24px; padding: 0; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); opacity: 0; }
li.server:hover .star, li.server:focus-within .star, .star.on { opacity: 1; }
.star.on { color: var(--warn); }
.star:hover { background: var(--bg); }
</style>
