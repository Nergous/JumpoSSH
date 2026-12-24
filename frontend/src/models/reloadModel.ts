// What a reload of the server list changed, for the message that follows the reload button.

import type { GroupView, RouteView, ServerView } from '../types'

export interface ListSnapshot {
  servers: readonly ServerView[]
  groups: readonly GroupView[]
  routes: readonly RouteView[]
}

export interface ListDiff {
  /** Names of the servers that are new, gone or changed in any visible way. */
  added: string[]
  removed: string[]
  changed: string[]
  groups: boolean
  routes: boolean
}

const serverKey = (s: ServerView) =>
  JSON.stringify([s.name, s.host, s.user, s.port, s.group, [...(s.tags ?? [])], s.favorite, s.routeName, s.hasPassword, s.color ?? '', s.production === true])

export function diffLists(before: ListSnapshot, after: ListSnapshot): ListDiff {
  const old = new Map(before.servers.map((s) => [s.id, s]))
  const now = new Map(after.servers.map((s) => [s.id, s]))
  const added: string[] = []
  const changed: string[] = []
  for (const s of after.servers) {
    const was = old.get(s.id)
    if (!was) added.push(s.name)
    else if (serverKey(was) !== serverKey(s)) changed.push(s.name)
  }
  const removed = before.servers.filter((s) => !now.has(s.id)).map((s) => s.name)
  return {
    added,
    removed,
    changed,
    groups: JSON.stringify(before.groups) !== JSON.stringify(after.groups),
    routes: JSON.stringify(before.routes) !== JSON.stringify(after.routes),
  }
}

export function isUnchanged(d: ListDiff): boolean {
  return d.added.length === 0 && d.removed.length === 0 && d.changed.length === 0 && !d.groups && !d.routes
}

/** The first `max` names joined, and how many more there are. */
export function firstNames(names: readonly string[], max = 3): { shown: string; more: number } {
  return { shown: names.slice(0, max).join(', '), more: Math.max(0, names.length - max) }
}

type Translate = (key: string, params?: Record<string, unknown>) => string

/** "a, b, c +2" */
const listed = (names: readonly string[]): string => {
  const { shown, more } = firstNames(names)
  return more > 0 ? `${shown} +${more}` : shown
}

/** The message that follows the reload button: "nothing changed" or a list of what changed. */
export function describeReload(d: ListDiff, total: number, t: Translate): string {
  if (isUnchanged(d)) return t('extra.reload.fresh', { n: total })
  const parts: string[] = []
  if (d.added.length) parts.push(t('extra.reload.added', { names: listed(d.added) }))
  if (d.removed.length) parts.push(t('extra.reload.removed', { names: listed(d.removed) }))
  if (d.changed.length) parts.push(t('extra.reload.changed', { names: listed(d.changed) }))
  if (d.groups) parts.push(t('extra.reload.groups'))
  if (d.routes) parts.push(t('extra.reload.routes'))
  return t('extra.reload.updated', { parts: parts.join('; ') })
}
