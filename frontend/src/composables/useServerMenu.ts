import { useI18n } from 'vue-i18n'
import { api } from '../api'
import { writeClipboard } from '../lib/clipboard'
import { addressOf, buildAddMenu, buildServerMenu, buildTagMenu, toggledTags, type ServerMenuCtx } from '../models/serverMenuModel'
import type { ServerView } from '../types'
import { useAsk } from './useAsk'
import { useContextMenu } from './useContextMenu'
import { useServers } from './useServers'
import { useSessions } from './useSessions'
import { pushToast, safe } from './useToasts'

/**
 * The context menu of a server in the sidebar, of a tag in the tag filter and the "+" menu: what their entries do. The entries
 * themselves are data (models/serverMenuModel.ts). Call it in a component's setup.
 */
export function useServerMenu(on: { edit(serverId: string): void; add(what: 'server' | 'route'): void }) {
  const { t } = useI18n()
  const { groups, tags, tagColors, load, toggleFavorite } = useServers()
  const { openTab, openInSplit } = useSessions()
  const menu = useContextMenu()
  const { confirm, input } = useAsk()

  /** Runs a change of one server; the list is re-read afterwards, a failure becomes a toast. */
  async function change(call: () => Promise<void>, failed = t('extra.menu.failed')) {
    await safe(call, failed)
    await load()
  }

  const ctx: ServerMenuCtx = {
    t: (key, params) => t(key, params ?? {}),
    get groups() { return groups.value },
    get allTags() { return tags.value },
    connect: (s) => openTab(s),
    openInPane: (s) => openInSplit(s),
    toggleFavorite: (s) => void toggleFavorite(s),
    setGroup: (s, g) => void change(() => api.setServerGroup(s.id, g)),
    toggleTag: (s, x) => void change(() => api.setServerTags(s.id, toggledTags(s, x))),
    setColor: (s, c) => void change(() => api.setServerColor(s.id, c), t('identity.failed')),
    setMonitor: (s, on) => void change(() => api.setServerMonitor(s.id, on), t('monitor.failed')),
    newTag: (s) => void addTag(s),
    copyAddress: (s) => void copyAddress(s),
    edit: (s) => on.edit(s.id),
    remove: (s) => void removeServer(s),
    drill: (entries) => menu.replace(entries),
  }

  async function addTag(s: ServerView) {
    const name = await input({
      title: t('extra.menu.newTagTitle'), confirm: t('extra.menu.newTagConfirm'), input: { label: t('extra.menu.newTagLabel') },
    })
    if (!name) return
    const known = tags.value.find((x) => x.toLowerCase() === name.toLowerCase()) // keep the spelling already in use
    await change(() => api.setServerTags(s.id, toggledTags({ ...s, tags: s.tags.filter((x) => x.toLowerCase() !== name.toLowerCase()) }, known ?? name)))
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

  /** Opens the menu of a server at the pointer (a `contextmenu` event on its row). */
  function openServerMenu(e: MouseEvent, s: ServerView) {
    e.preventDefault()
    let { clientX: x, clientY: y } = e
    if (x === 0 && y === 0) {
      // The menu key or Shift+F10: there is no pointer, so open at the row.
      const r = (e.currentTarget as HTMLElement).getBoundingClientRect()
      x = r.left + 24
      y = r.top + r.height / 2
    }
    menu.open(x, y, buildServerMenu(s, ctx), s.name)
  }

  /** Opens the colour menu of a tag below its button in the tag filter (a `contextmenu` event). */
  function openTagMenu(e: MouseEvent, tag: string) {
    e.preventDefault()
    const entries = buildTagMenu(tagColors.value[tag.toLowerCase()] ?? '', (k) => t(k), (c) => void change(() => api.setTagColor(tag, c), t('identity.failed')))
    menu.openBelow(e.currentTarget as HTMLElement, entries, t('identity.tagColor', { tag }))
  }

  /** Opens the "+" menu below the button that was clicked. */
  function openAddMenu(e: MouseEvent) {
    menu.openBelow(e.currentTarget as HTMLElement, buildAddMenu((k) => t(k), { server: () => on.add('server'), route: () => on.add('route') }), t('extra.menu.add'))
  }

  return { openServerMenu, openTagMenu, openAddMenu, addTag, copyAddress, removeServer }
}
