// The list of the "split with another server" picker: the server of the focused pane first (the default,
// what the split buttons do), then the saved servers that match the search.

import type { GroupView, ServerView } from '../types'
import { matches } from './sidebarModel'

export interface PickerRow {
  /** `same`: the server of the focused pane, offered first. */
  kind: 'same' | 'server'
  server: ServerView
}

/** No list of this length is read by a person: the search narrows it. */
export const PICKER_LIMIT = 100

export interface PickerList {
  rows: PickerRow[]
  /** Servers that match but are not shown because of PICKER_LIMIT. */
  hidden: number
}

export function pickerRows(servers: readonly ServerView[], groups: readonly GroupView[], query: string, same: ServerView | null): PickerList {
  const groupName = new Map(groups.map((g) => [g.id, g.name]))
  const fits = (s: ServerView) => matches(s, query, groupName.get(s.group) ?? '')
  const rows: PickerRow[] = []
  if (same && fits(same)) rows.push({ kind: 'same', server: same })
  const others = servers.filter((s) => s.id !== same?.id && fits(s))
  for (const server of others.slice(0, PICKER_LIMIT)) rows.push({ kind: 'server', server })
  return { rows, hidden: Math.max(0, others.length - PICKER_LIMIT) }
}

/** The row an arrow key moves to: it stops at the ends; -1 for an empty list. */
export function moveRow(current: number, count: number, key: 'ArrowDown' | 'ArrowUp' | 'Home' | 'End'): number {
  if (count <= 0) return -1
  if (key === 'Home') return 0
  if (key === 'End') return count - 1
  return Math.min(count - 1, Math.max(0, current + (key === 'ArrowDown' ? 1 : -1)))
}