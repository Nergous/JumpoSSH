import { readJson, writeJson } from '../lib/storage'
import { isPlain, outerDirection, readLayout, removePane, renamePanes, type Direction, type LayoutNode } from './paneLayout'

// The workspace layout (tabs, their panes, split direction, active tab, file dock) kept in
// localStorage so the next start can offer to bring it back. Only server ids are stored: no
// passwords, no scrollback, nothing that would need protecting.

export const LAYOUT_KEY = 'jumpossh.layout'
export const LAYOUT_VERSION = 1
/** Same limit as the split view; a corrupted file must not open dozens of panes. */
const MAX_PANES_PER_TAB = 4
const MAX_TABS = 50

export interface SavedTab {
  /** Server ids, in pane order. */
  panes: string[]
  /** A row or a column; all that versions before 1.3 know. */
  direction: Direction
  /** The panes, named by their index, when they are more than an even row or column. */
  layout?: LayoutNode
  /** Index into `panes`. */
  activePane: number
  files: boolean
}

export interface SavedLayout {
  version: typeof LAYOUT_VERSION
  /** Index into `tabs`; -1 when there are none. */
  activeTab: number
  tabs: SavedTab[]
}

/** The part of a live tab that the layout needs (structurally compatible with useSessions' Tab). */
export interface LayoutSource {
  key: string
  layout: LayoutNode
  activePane: string
  files: boolean
  panes: ReadonlyArray<{ key: string; server: { id: string } }>
}

export function emptyLayout(): SavedLayout {
  return { version: LAYOUT_VERSION, activeTab: -1, tabs: [] }
}

export function serializeLayout(tabs: readonly LayoutSource[], activeKey: string | null): SavedLayout {
  const saved: SavedTab[] = tabs.map((tab) => ({
    panes: tab.panes.map((p) => p.server.id),
    direction: outerDirection(tab.layout),
    ...(isPlain(tab.layout) ? {} : { layout: renamePanes(tab.layout, (key) => String(tab.panes.findIndex((p) => p.key === key))) }),
    activePane: Math.max(0, tab.panes.findIndex((p) => p.key === tab.activePane)),
    files: tab.files,
  }))
  return { version: LAYOUT_VERSION, activeTab: tabs.findIndex((x) => x.key === activeKey), tabs: saved }
}

function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v)
}

/** Validates data read from storage; anything unexpected yields null (the layout is simply not restored). */
export function parseLayout(raw: unknown): SavedLayout | null {
  if (!isRecord(raw) || raw.version !== LAYOUT_VERSION || !Array.isArray(raw.tabs)) return null
  const tabs: SavedTab[] = []
  for (const item of raw.tabs.slice(0, MAX_TABS)) {
    if (!isRecord(item) || !Array.isArray(item.panes)) continue
    const panes = item.panes.filter((id): id is string => typeof id === 'string' && id !== '').slice(0, MAX_PANES_PER_TAB)
    if (panes.length === 0) continue
    // Panes that were dropped here leave the tree without its meaning.
    const layout = panes.length === item.panes.length ? readLayout(item.layout, panes.length) : null
    const active = typeof item.activePane === 'number' && Number.isInteger(item.activePane) ? item.activePane : 0
    tabs.push({
      panes,
      direction: item.direction === 'column' ? 'column' : 'row',
      ...(layout ? { layout } : {}),
      activePane: active >= 0 && active < panes.length ? active : 0,
      files: item.files === true,
    })
  }
  const activeTab = typeof raw.activeTab === 'number' && Number.isInteger(raw.activeTab) ? raw.activeTab : -1
  return { version: LAYOUT_VERSION, activeTab: activeTab >= 0 && activeTab < tabs.length ? activeTab : tabs.length ? 0 : -1, tabs }
}

export interface ResolvedLayout {
  layout: SavedLayout
  /** Panes dropped because their server no longer exists. */
  skipped: number
}

/**
 * Keeps only the panes whose server still exists. A tab that loses all panes disappears; the active
 * tab and active pane move to the nearest survivor.
 */
export function resolveLayout(saved: SavedLayout, knownIds: ReadonlySet<string>): ResolvedLayout {
  let skipped = 0
  const tabs: SavedTab[] = []
  let activeTab = -1
  saved.tabs.forEach((tab, ti) => {
    const kept: string[] = []
    const places = new Map<string, string>() // old index -> new one
    let layout: LayoutNode | null = tab.layout ?? null
    let activePane = 0
    tab.panes.forEach((id, pi) => {
      if (!knownIds.has(id)) {
        skipped++
        if (layout) layout = removePane(layout, String(pi))
        return
      }
      if (pi <= tab.activePane) activePane = kept.length
      places.set(String(pi), String(kept.length))
      kept.push(id)
    })
    if (kept.length === 0) return
    if (ti === saved.activeTab) activeTab = tabs.length
    if (layout) layout = renamePanes(layout, (i) => places.get(i)!)
    tabs.push({ panes: kept, direction: tab.direction, ...(layout ? { layout } : {}), activePane: Math.min(activePane, kept.length - 1), files: tab.files })
  })
  return { layout: { version: LAYOUT_VERSION, activeTab: activeTab >= 0 ? activeTab : tabs.length ? 0 : -1, tabs }, skipped }
}

export function loadLayout(): SavedLayout | null {
  return parseLayout(readJson(LAYOUT_KEY))
}

export function saveLayout(layout: SavedLayout): void {
  writeJson(LAYOUT_KEY, layout)
}
