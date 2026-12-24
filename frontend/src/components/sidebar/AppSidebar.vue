<script setup lang="ts">
// The sidebar: actions, search, tag filter and the saved servers by group. The rows are SidebarRow,
// quick connect is SidebarQuickConnect; what the menus and the reload button do lives in composables.
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '../../api'
import { useHotkeyBindings } from '../../composables/useHotkeyBindings'
import { useListReload } from '../../composables/useListReload'
import { useMonitor } from '../../composables/useMonitor'
import { useRovingRows } from '../../composables/useRovingRows'
import { useQuickConnect } from '../../composables/useQuickConnect'
import { useServerDrag } from '../../composables/useServerDrag'
import { useServerMenu } from '../../composables/useServerMenu'
import { useServers } from '../../composables/useServers'
import { MAX_PANES, useSessions } from '../../composables/useSessions'
import { registerSearch } from '../../composables/useSidebarFocus'
import { safe } from '../../composables/useToasts'
import { useUpdates } from '../../composables/useUpdates'
import { hue, initials } from '../../lib/utils'
import { hostColorVar } from '../../models/hostColors'
import { addressOf } from '../../models/serverMenuModel'
import type { ServerView } from '../../types'
import AppIcon from '../ui/AppIcon.vue'
import ToolIcon from '../ui/ToolIcon.vue'
import SidebarQuickConnect from './SidebarQuickConnect.vue'
import ServerLoad from './ServerLoad.vue'
import SidebarRow from './SidebarRow.vue'

const emit = defineEmits<{ edit: []; add: [what: 'server' | 'route']; settings: []; help: [] }>()

const { t } = useI18n()
const { titleWith } = useHotkeyBindings()
const { servers, error, filter, tag, tags, tagColors, sections, isCollapsed, toggleCollapsed, toggleFavorite, onlyMatch } = useServers()
const { openTab, openInSplit } = useSessions()
const { info, open: openUpdate } = useUpdates()
const { spec, showRow, connectTo } = useQuickConnect()
const { reloading, reload } = useListReload()
const { loadOf } = useMonitor()
const list = ref<HTMLElement>()
useRovingRows(list, '.server')
const { openServerMenu, openTagMenu, openAddMenu } = useServerMenu({ edit: () => emit('edit'), add: (what) => emit('add', what) })

const serverDrag = useServerDrag()

const updateVersion = computed(() => (info.value?.available ? info.value.version : ''))
const searchInput = ref<HTMLInputElement>()

onMounted(() => registerSearch(searchInput.value ?? null))
onBeforeUnmount(() => registerSearch(null))

/** The CSS colour of a tag, or undefined when it has none. */
const tagColor = (x: string) => hostColorVar(tagColors.value[x.toLowerCase()])

function sectionTitle(kind: string, title: string): string {
  if (kind === 'favorites') return t('sidebar.favorites')
  if (kind === 'ungrouped') return t('sidebar.ungrouped')
  return title
}

function connect(s: ServerView, e?: MouseEvent | KeyboardEvent) {
  if (serverDrag.swallowClick()) return // the click that ends a drag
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
</script>

<template>
  <aside>
    <header>
      <h1>{{ t('sidebar.title') }}</h1>
      <div class="actions">
        <button type="button" :title="t('extra.menu.add')" :aria-label="t('extra.menu.add')" aria-haspopup="menu" @click="openAddMenu"><AppIcon name="plus" /></button>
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
      <button
        v-for="x in tags"
        :key="x"
        type="button"
        class="tag"
        :class="{ on: tag.toLowerCase() === x.toLowerCase() }"
        :aria-pressed="tag.toLowerCase() === x.toLowerCase()"
        :title="t('identity.tagColorHint')"
        @click="tag = tag.toLowerCase() === x.toLowerCase() ? '' : x"
        @contextmenu="openTagMenu($event, x)"
      >
        <span v-if="tagColor(x)" class="tag-dot" :style="{ background: tagColor(x) }" aria-hidden="true" />{{ x }}
      </button>
    </div>
    <div v-if="error" class="error" role="alert">{{ error }}</div>
    <div ref="list" class="list" data-row-list>
      <SidebarQuickConnect />
      <p v-if="servers.length === 0 && !error" class="empty">{{ t('sidebar.emptyList') }}</p>
      <p v-else-if="sections.length === 0 && !error && !showRow" class="empty">{{ t('sidebar.noMatches') }}</p>
      <!-- One listbox per group; the rows are drawn by SidebarRow, the group header is a sibling of the listbox. -->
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
          <SidebarRow
            v-for="s in sec.servers"
            :key="sec.key + s.id"
            :label="s.name"
            :detail="addressOf(s)"
            :title="t('sidebar.splitHere')"
            :hue="hue(s.name)"
            :mark="hostColorVar(s.color)"
            @activate="connect(s, $event)"
            @contextmenu="openServerMenu($event, s)"
            @pointerdown="serverDrag.down($event, s)"
            @pointermove="serverDrag.move"
            @pointerup="serverDrag.up"
            @pointercancel="serverDrag.cancel"
          >
            <template #avatar>{{ initials(s.name) }}</template>
            <template v-if="s.routeName || s.tags.length || s.production" #meta>
              <div class="meta">
                <span v-if="s.production" class="prod-chip" :title="t('identity.prodTitle')">{{ t('identity.prodChip') }}</span>
                <span v-if="s.routeName" class="route">{{ t('sidebar.via', { route: s.routeName }) }}</span>
                <span v-for="x in s.tags" :key="x" class="chip">{{ x }}</span>
              </div>
            </template>
            <template v-if="s.hasPassword" #badge>
              <span class="key" role="img" :title="t('sidebar.passwordSaved')" :aria-label="t('sidebar.passwordSaved')"><AppIcon name="key" :size="14" /></span>
            </template>
            <template #after>
              <ServerLoad v-if="loadOf(s.id)" :load="loadOf(s.id)!" :name="s.name" />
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
            </template>
          </SidebarRow>
        </ul>
      </section>
    </div>
    <!-- Follows the pointer while a server is dragged onto a pane (the pane shows where it would open). -->
    <Teleport to="body">
      <div
        v-if="serverDrag.drag.value"
        class="server-ghost"
        :class="{ ok: serverDrag.drag.value.target, no: serverDrag.drag.value.full }"
        :style="{ left: serverDrag.drag.value.x + 14 + 'px', top: serverDrag.drag.value.y + 14 + 'px' }"
        aria-hidden="true"
      >
        <strong>{{ serverDrag.drag.value.server.name }}</strong>
        <span>{{ serverDrag.drag.value.full ? t('split.full', { max: MAX_PANES }) : t('split.dragHint') }}</span>
      </div>
    </Teleport>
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
.empty { margin: 0; padding: 10px 12px; color: var(--muted); font-size: 12px; }
.section { margin-top: 6px; }
.sec-btn { display: flex; align-items: center; gap: 6px; width: 100%; padding: 4px 6px; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); font-size: 11px; font-weight: 600; letter-spacing: .04em; text-transform: uppercase; text-align: left; }
.sec-btn:hover { color: var(--text); }
.sec-title { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.sec-count { font-weight: 400; }
.meta { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 2px; }
.route { color: var(--muted); font-size: 11px; }
.chip { padding: 0 6px; background: var(--panel-2); border-radius: 999px; color: var(--muted); font-size: 10px; line-height: 15px; }
li.server:hover .chip { background: var(--bg); }
.tag-dot { display: inline-block; width: 7px; height: 7px; margin-right: 5px; border-radius: 50%; vertical-align: 1px; }
.tag.on .tag-dot { box-shadow: 0 0 0 1px var(--accent-fg); }
.key { display: flex; color: var(--warn); }
.star { position: absolute; right: 6px; top: 50%; transform: translateY(-50%); display: grid; place-items: center; width: 24px; height: 24px; padding: 0; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); opacity: 0; }
li.server:hover .star, li.server:focus-within .star, .star.on { opacity: 1; }
.star.on { color: var(--warn); }
.star:hover { background: var(--bg); }
</style>
<style>
/* Drawn on <body>, outside the sidebar. */
.server-ghost {
  position: fixed; z-index: 70; display: flex; flex-direction: column; gap: 2px; max-width: 280px; padding: 6px 12px;
  background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-md); box-shadow: var(--shadow);
  color: var(--muted); font-size: 12px; pointer-events: none;
}
.server-ghost strong { overflow: hidden; color: var(--text); font-weight: 600; text-overflow: ellipsis; white-space: nowrap; }
.server-ghost.ok { border-color: var(--accent); }
.server-ghost.ok span { display: none; }
.server-ghost.no { border-color: var(--err); }
</style>
