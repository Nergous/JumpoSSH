// The entries of the context menu of a server in the sidebar, as data. The menu has a main list and
// sub-lists (group, tags, colour) that replace it in place; "Back" returns. Pure: everything the entries do comes in
// through `ctx`, so the structure can be unit-tested.

import { HOST_COLORS } from './hostColors'
import type { MenuEntry } from './menuModel'
import type { GroupView, ServerView } from '../types'

export interface ServerMenuCtx {
  t: (key: string, params?: Record<string, unknown>) => string
  groups: readonly GroupView[]
  /** Every tag in use, for the tag list. */
  allTags: readonly string[]
  connect(s: ServerView): void
  openInPane(s: ServerView): void
  toggleFavorite(s: ServerView): void
  setGroup(s: ServerView, groupId: string): void
  toggleTag(s: ServerView, tag: string): void
  /** '' removes the server's own colour. */
  setColor(s: ServerView, color: string): void
  /** Whether the load of the server is measured. */
  setMonitor(s: ServerView, on: boolean): void
  newTag(s: ServerView): void
  copyAddress(s: ServerView): void
  edit(s: ServerView): void
  remove(s: ServerView): void
  /** Shows another list in the same open menu. */
  drill(entries: MenuEntry[]): void
}

const sep = (id: string): MenuEntry => ({ id, label: '', separator: true })

export function hasTag(s: ServerView, tag: string): boolean {
  const low = tag.toLowerCase()
  return (s.tags ?? []).some((x) => x.toLowerCase() === low)
}

/** The tags of `s` with `tag` switched on or off (comparison ignores case). */
export function toggledTags(s: ServerView, tag: string): string[] {
  const low = tag.toLowerCase()
  return hasTag(s, tag) ? (s.tags ?? []).filter((x) => x.toLowerCase() !== low) : [...(s.tags ?? []), tag]
}

export function addressOf(s: ServerView): string {
  return `${s.user}@${s.host}:${s.port}`
}

export function buildServerMenu(s: ServerView, ctx: ServerMenuCtx): MenuEntry[] {
  const { t } = ctx
  const back: MenuEntry = { id: 'back', label: t('extra.menu.back'), keepOpen: true, run: () => ctx.drill(buildServerMenu(s, ctx)) }

  const groupList = (): MenuEntry[] => [
    back,
    sep('s-back'),
    { id: 'group-none', label: t('extra.menu.noGroup'), checked: !s.group, run: () => ctx.setGroup(s, '') },
    ...ctx.groups.map((g) => ({ id: `group-${g.id}`, label: g.name, checked: s.group === g.id, run: () => ctx.setGroup(s, g.id) })),
    ...(ctx.groups.length === 0 ? [{ id: 'group-hint', label: t('extra.menu.noGroups'), disabled: true }] : []),
  ]

  const tagList = (): MenuEntry[] => [
    back,
    sep('s-back'),
    ...ctx.allTags.map((tag) => ({ id: `tag-${tag}`, label: tag, checked: hasTag(s, tag), run: () => ctx.toggleTag(s, tag) })),
    ...(ctx.allTags.length > 0 ? [sep('s-tags')] : []),
    { id: 'tag-new', label: t('extra.menu.newTag'), run: () => ctx.newTag(s) },
  ]

  // The list marks the colour that shows now. "From the group or a tag" removes the server's own colour;
  // whatever the group or a tag gives then shows again.
  const colorList = (): MenuEntry[] => [
    back,
    sep('s-back'),
    { id: 'color-none', label: t('identity.colorInherit'), swatch: '', run: () => ctx.setColor(s, '') },
    ...HOST_COLORS.map((c) => ({ id: `color-${c}`, label: t(`identity.colors.${c}`), swatch: c, checked: s.color === c, run: () => ctx.setColor(s, c) })),
  ]

  return [
    { id: 'connect', label: t('extra.menu.connect'), run: () => ctx.connect(s) },
    { id: 'pane', label: t('extra.menu.pane'), hint: 'Shift+click', run: () => ctx.openInPane(s) },
    sep('s1'),
    { id: 'favorite', label: s.favorite ? t('sidebar.unfavorite') : t('sidebar.favorite'), run: () => ctx.toggleFavorite(s) },
    { id: 'group', label: t('extra.menu.group'), hint: '›', keepOpen: true, run: () => ctx.drill(groupList()) },
    { id: 'tags', label: t('extra.menu.tags'), hint: '›', keepOpen: true, run: () => ctx.drill(tagList()) },
    { id: 'color', label: t('identity.color'), hint: '›', swatch: s.color ?? '', keepOpen: true, run: () => ctx.drill(colorList()) },
    { id: 'monitor', label: t('monitor.menu'), checked: !s.noMonitor, run: () => ctx.setMonitor(s, !!s.noMonitor) },
    sep('s2'),
    { id: 'copy', label: t('extra.menu.copyAddress'), run: () => ctx.copyAddress(s) },
    { id: 'edit', label: t('extra.menu.edit'), run: () => ctx.edit(s) },
    sep('s3'),
    { id: 'delete', label: t('extra.menu.delete'), danger: true, run: () => ctx.remove(s) },
  ]
}

/** The menu of a tag in the tag filter: its colour. */
export function buildTagMenu(current: string, t: ServerMenuCtx['t'], setColor: (color: string) => void): MenuEntry[] {
  return [
    { id: 'color-none', label: t('identity.colorNone'), swatch: '', checked: !current, run: () => setColor('') },
    ...HOST_COLORS.map((c) => ({ id: `color-${c}`, label: t(`identity.colors.${c}`), swatch: c, checked: current === c, run: () => setColor(c) })),
  ]
}

/** The "+" button: what can be added. */
export function buildAddMenu(t: ServerMenuCtx['t'], run: { server(): void; route(): void }): MenuEntry[] {
  return [
    { id: 'add-server', label: t('extra.menu.addServer'), run: run.server },
    { id: 'add-route', label: t('extra.menu.addRoute'), run: run.route },
  ]
}
