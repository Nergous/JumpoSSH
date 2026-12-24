import type { GroupView, ServerView } from '../types'

export interface Section {
  /** Stable key: "favorites", "group:<id>" or "ungrouped". */
  key: string
  /** Group name; empty for the special sections (their title is translated by the component). */
  title: string
  kind: 'favorites' | 'group' | 'ungrouped'
  servers: ServerView[]
}

/** Whether every word of the query is somewhere in the text; case does not matter, an empty query matches. */
export function hasWords(text: string, query: string): boolean {
  const hay = text.toLowerCase()
  return query.toLowerCase().split(/\s+/).every((word) => hay.includes(word))
}

/** Case-insensitive match of the query against name, address, login, tags and the group name. */
export function matches(s: ServerView, query: string, groupName = ''): boolean {
  return hasWords(`${s.name} ${s.host} ${s.user} ${s.tags.join(' ')} ${groupName}`, query)
}

/** Every distinct tag (first spelling wins), sorted case-insensitively. */
export function allTags(servers: ServerView[]): string[] {
  const seen = new Map<string, string>()
  for (const s of servers) for (const t of s.tags) if (!seen.has(t.toLowerCase())) seen.set(t.toLowerCase(), t)
  return [...seen.values()].sort((a, b) => a.localeCompare(b))
}

/**
 * Sidebar layout: favourites first (a server shows there and in its group), then the groups in
 * their configured order, then servers without a group. Empty sections are dropped.
 */
export function buildSections(servers: ServerView[], groups: GroupView[], query: string, tag: string): Section[] {
  const groupName = new Map(groups.map((g) => [g.id, g.name]))
  const visible = servers.filter((s) => {
    if (tag && !s.tags.some((t) => t.toLowerCase() === tag.toLowerCase())) return false
    return matches(s, query, groupName.get(s.group) ?? '')
  })

  const out: Section[] = []
  const favorites = visible.filter((s) => s.favorite)
  if (favorites.length) out.push({ key: 'favorites', title: '', kind: 'favorites', servers: favorites })
  for (const g of groups) {
    const list = visible.filter((s) => s.group === g.id)
    if (list.length) out.push({ key: `group:${g.id}`, title: g.name, kind: 'group', servers: list })
  }
  const known = new Set(groups.map((g) => g.id))
  const rest = visible.filter((s) => !s.group || !known.has(s.group))
  if (rest.length) out.push({ key: 'ungrouped', title: '', kind: 'ungrouped', servers: rest })
  return out
}