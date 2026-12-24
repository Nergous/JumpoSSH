import { computed, ref } from 'vue'
import { api, errorText } from '../api'
import { t } from '../i18n'
import { allTags, buildSections } from '../models/sidebarModel'
import { readJson, writeJson } from '../lib/storage'
import type { GroupView, RouteView, ServerView, SettingsView } from '../types'

const servers = ref<ServerView[]>([])
const groups = ref<GroupView[]>([])
const routes = ref<RouteView[]>([])
/** Colours of tags: lower-case tag -> colour name. */
const tagColors = ref<Record<string, string>>({})
const settings = ref<SettingsView>({ defaultRoute: '', autoReconnect: false, updateUrl: '', defaultUpdateUrl: '', checkUpdates: true, editor: '' })
const error = ref('')
const dir = ref('')
const version = ref('')
const storage = ref<'system' | 'file'>('system')
const storageReason = ref('')
const storageError = ref('')
/** True once the list was read successfully at least once (before that the lists are just empty). */
const loaded = ref(false)
const filter = ref('')
const tag = ref('')

/** Only the newest load may write the lists: an older answer arriving late is dropped. */
let loadSeq = 0

const COLLAPSED_KEY = 'jumpossh.collapsed'
function loadCollapsed(): Set<string> {
  const saved = readJson(COLLAPSED_KEY)
  return new Set(Array.isArray(saved) ? saved.filter((x): x is string => typeof x === 'string') : [])
}
const collapsed = ref<Set<string>>(loadCollapsed())

const tags = computed(() => allTags(servers.value))
const sections = computed(() => buildSections(servers.value, groups.value, filter.value, tag.value))
const searching = computed(() => filter.value.trim() !== '' || tag.value !== '')

function isCollapsed(key: string): boolean {
  return !searching.value && collapsed.value.has(key)
}

function toggleCollapsed(key: string) {
  const next = new Set(collapsed.value)
  if (!next.delete(key)) next.add(key)
  collapsed.value = next
  writeJson(COLLAPSED_KEY, [...next])
}

/**
 * Reads the list from Go. Resolves to true when this call updated the lists. A failed read keeps the
 * previous lists on screen and only shows the error.
 */
async function load(): Promise<boolean> {
  const mine = ++loadSeq
  try {
    const ov = await api.servers()
    if (mine !== loadSeq) return false
    servers.value = ov.servers ?? []
    groups.value = ov.groups ?? []
    routes.value = ov.routes ?? []
    tagColors.value = ov.tagColors ?? {}
    settings.value = ov.settings
    error.value = ov.error ? `${ov.error}\n\n${t('sidebar.folder', { dir: ov.dir })}` : ''
    dir.value = ov.dir
    version.value = ov.version
    storage.value = ov.storage === 'file' ? 'file' : 'system'
    storageReason.value = ov.storageReason ?? ''
    storageError.value = ov.storageError ?? ''
    loaded.value = true
    if (tag.value && !tags.value.some((x) => x.toLowerCase() === tag.value.toLowerCase())) tag.value = ''
    return true
  } catch (e) {
    if (mine === loadSeq) error.value = errorText(e)
    return false
  }
}

async function toggleFavorite(s: ServerView) {
  try {
    await api.setFavorite(s.id, !s.favorite)
    await load()
  } catch (e) {
    error.value = errorText(e)
  }
}

/** The only server matching the current filter, or null. */
function onlyMatch(): ServerView | null {
  const seen = new Map<string, ServerView>()
  for (const sec of sections.value) for (const s of sec.servers) seen.set(s.id, s)
  return seen.size === 1 ? [...seen.values()][0]! : null
}

/** Saved servers, groups, routes and preferences as shown by the sidebar (no passwords). */
export function useServers() {
  return {
    servers, groups, routes, tagColors, settings, error, dir, version, storage, storageReason, storageError, loaded, filter, tag, tags, sections, searching,
    isCollapsed, toggleCollapsed, load, toggleFavorite, onlyMatch,
  }
}
