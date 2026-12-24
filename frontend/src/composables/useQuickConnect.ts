import { computed, ref } from 'vue'
import { api } from '../api'
import { parseRecent, pushRecent, RECENT_KEY, showQuickRow } from '../models/quickModel'
import { readJson, removeKey, writeJson } from '../lib/storage'
import { useServers } from './useServers'
import { useSessions } from './useSessions'
import { safe } from './useToasts'

/** Recent quick specs, newest first; shared by every user of the composable and kept in localStorage. */
const recent = ref<string[]>(parseRecent(readJson(RECENT_KEY)))
const busy = ref(false)

function remember(spec: string) {
  recent.value = pushRecent(recent.value, spec)
  writeJson(RECENT_KEY, recent.value)
}

function clearRecent() {
  recent.value = []
  removeKey(RECENT_KEY)
}

/**
 * "Connect to user@host:port" without saving the server: the search text (or a recent spec) is turned
 * into a temporary server by Go and opened like any other. A bad spec is reported by a toast.
 */
export function useQuickConnect() {
  const { filter, tag, sections } = useServers()
  const { openTab, openInSplit } = useSessions()

  const spec = computed(() => filter.value.trim())
  const matchCount = computed(() => new Set(sections.value.flatMap((sec) => sec.servers.map((s) => s.id))).size)
  /** The extra "Connect to <text>" row above the list. */
  const showRow = computed(() => showQuickRow(spec.value, matchCount.value))
  /** Recent specs are offered while the search box is empty. */
  const showRecent = computed(() => spec.value === '' && tag.value === '' && recent.value.length > 0)

  /** Resolves to true when a tab was opened. */
  async function connectTo(text: string, split = false): Promise<boolean> {
    const value = text.trim()
    if (!value || busy.value) return false
    busy.value = true
    try {
      const server = await safe(() => api.quickConnect(value))
      if (!server) return false
      remember(value)
      if (split) openInSplit(server)
      else openTab(server)
      if (filter.value.trim() === value) filter.value = ''
      return true
    } finally {
      busy.value = false
    }
  }

  return { recent, spec, showRow, showRecent, busy, connectTo, clearRecent }
}
