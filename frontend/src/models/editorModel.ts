// Pure logic of the config editor: row wrappers around the DTOs of the Go side, conversion both
// ways, tag parsing, reference cleanup on delete, client-side hints and usage counts.
// Rows carry UI-only state (`key`, `show`, text port/tags) that must never reach Go: toConfig strips it.

import type { AuthMode, EditableConfig, EndpointDTO, GroupDTO, PasswordAction, RouteDTO, ServerDTO } from '../types'
import { newSessionId } from '../lib/utils'
import { toTunnelDTO, tunnelIssues, tunnelRow, type TunnelRow } from './tunnelModel'

/** Route reference values besides a route ID. */
export const ROUTE_INHERIT = ''
export const ROUTE_DIRECT = 'direct'

export const DEFAULT_PORT = 22

let rowKey = 0
/** Stable identity of a row for v-for and selection (the DTO IDs are empty for new rows). */
function nextKey(): number {
  return ++rowKey
}

export interface EndpointRow {
  key: number
  /** "" for a row that was never saved. */
  id: string
  host: string
  user: string
  /** Text as typed, so that an invalid value can be shown and fixed. */
  port: string
  auth: AuthMode
  keyPath: string
  hasPassword: boolean
  password: string
  passwordAction: PasswordAction
  /** UI only: show the password as plain text. */
  show: boolean
}

export interface ServerRow extends EndpointRow {
  name: string
  group: string
  /** Comma separated text; parsed by parseTags. */
  tags: string
  favorite: boolean
  route: string
  /** The server's own colour; '' = that of its group or of a tag. */
  color: string
  production: boolean
  noMonitor: boolean
  tunnels: TunnelRow[]
}

export interface RouteRow {
  key: number
  id: string
  name: string
  hops: EndpointRow[]
}

export interface GroupRow {
  key: number
  id: string
  name: string
  route: string
  color: string
  production: boolean
}

export interface EditorState {
  servers: ServerRow[]
  groups: GroupRow[]
  routes: RouteRow[]
  defaultRoute: string
  /** Colours of tags: lower-case tag -> colour name. */
  tagColors: Record<string, string>
  /** Version of the stored list this state was read from; sent back unchanged on save. */
  revision: string
}

// --- tags ----------------------------------------------------------------------------------

/** "a, B,, b" -> ["a", "B"]: trimmed, no empties, case-insensitive duplicates dropped (first one wins). */
export function parseTags(text: string): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const part of text.split(',')) {
    const tag = part.trim()
    const low = tag.toLowerCase()
    if (!tag || seen.has(low)) continue
    seen.add(low)
    out.push(tag)
  }
  return out
}

export function formatTags(tags: string[] | null | undefined): string {
  return (tags ?? []).join(', ')
}

/** Every tag the servers of the editor have, sorted, in the spelling met first (comparison ignores case). */
export function tagsInUse(s: Pick<EditorState, 'servers'>): string[] {
  const seen = new Map<string, string>()
  for (const row of s.servers) for (const tag of parseTags(row.tags)) if (!seen.has(tag.toLowerCase())) seen.set(tag.toLowerCase(), tag)
  return [...seen.values()].sort((a, b) => a.localeCompare(b, undefined, { sensitivity: 'base' }))
}

/** Gives a tag a colour, or removes it with ''. */
export function setTagColor(s: Pick<EditorState, 'tagColors'>, tag: string, color: string): void {
  const key = tag.trim().toLowerCase()
  if (color) s.tagColors[key] = color
  else delete s.tagColors[key]
}

/**
 * The colour a server row will be marked with once saved: its own, else its group's, else that of its
 * first tag that has one (the rule of catalog.Config.Identity on the Go side).
 */
export function effectiveColor(s: Pick<EditorState, 'groups' | 'tagColors'>, row: ServerRow): string {
  if (row.color) return row.color
  const group = s.groups.find((g) => g.id === row.group)
  if (group?.color) return group.color
  for (const tag of parseTags(row.tags)) {
    const c = s.tagColors[tag.toLowerCase()]
    if (c) return c
  }
  return ''
}

// --- DTO -> rows -----------------------------------------------------------------------------

function endpointRow(d: Partial<EndpointDTO>): EndpointRow {
  return {
    key: nextKey(),
    id: d.id ?? '',
    host: d.host ?? '',
    user: d.user ?? '',
    port: String(d.port ?? DEFAULT_PORT),
    auth: d.auth ?? '',
    keyPath: d.keyPath ?? '',
    hasPassword: d.hasPassword ?? false,
    password: '', // Go never sends saved passwords
    passwordAction: 'keep',
    show: false,
  }
}

export function newHop(): EndpointRow {
  return endpointRow({})
}

export function newServer(): ServerRow {
  return { ...endpointRow({}), name: '', group: '', tags: '', favorite: false, route: ROUTE_INHERIT, color: '', production: false, noMonitor: false, tunnels: [] }
}

export function newGroup(): GroupRow {
  return { key: nextKey(), id: newSessionId(), name: '', route: ROUTE_INHERIT, color: '', production: false }
}

export function newRoute(): RouteRow {
  return { key: nextKey(), id: newSessionId(), name: '', hops: [] }
}

export function fromDTO(cfg: EditableConfig): EditorState {
  return {
    servers: (cfg.servers ?? []).map((s) => ({
      ...endpointRow(s),
      name: s.name ?? '',
      group: s.group ?? '',
      tags: formatTags(s.tags),
      favorite: !!s.favorite,
      route: s.route ?? '',
      color: s.color ?? '',
      production: !!s.production,
      noMonitor: !!s.noMonitor,
      tunnels: (s.tunnels ?? []).map(tunnelRow),
    })),
    groups: (cfg.groups ?? []).map((g) => ({
      key: nextKey(), id: g.id, name: g.name ?? '', route: g.route ?? '', color: g.color ?? '', production: !!g.production,
    })),
    routes: (cfg.routes ?? []).map((r) => ({
      key: nextKey(),
      id: r.id,
      name: r.name ?? '',
      hops: (r.hops ?? []).map(endpointRow),
    })),
    defaultRoute: cfg.defaultRoute ?? '',
    tagColors: { ...(cfg.tagColors ?? {}) },
    revision: cfg.revision ?? '',
  }
}

// --- rows -> DTO ---------------------------------------------------------------------------------

/** 0 (rejected by Go) for anything that is not a plain number. */
export function parsePort(text: string): number {
  const t = text.trim()
  return /^\d+$/.test(t) ? Number(t) : 0
}

function endpointDTO(r: EndpointRow): EndpointDTO {
  let action = r.passwordAction
  let password = r.password
  if (action === 'set') {
    // Nothing typed on a row without a saved password is simply "no password".
    if (password === '') action = 'keep'
  } else {
    password = ''
  }
  return {
    id: r.id,
    host: r.host.trim(),
    user: r.user.trim(),
    port: parsePort(r.port),
    auth: r.auth,
    keyPath: r.auth === 'key' ? r.keyPath.trim() : '',
    hasPassword: r.hasPassword,
    password,
    passwordAction: action,
  }
}

export function toServerDTO(r: ServerRow): ServerDTO {
  return {
    ...endpointDTO(r),
    name: r.name.trim(),
    group: r.group,
    tags: parseTags(r.tags),
    favorite: r.favorite,
    route: r.route,
    color: r.color,
    production: r.production,
    noMonitor: r.noMonitor,
    tunnels: r.tunnels.map(toTunnelDTO),
  }
}

export function toRouteDTO(r: RouteRow): RouteDTO {
  return { id: r.id, name: r.name.trim(), hops: r.hops.map(endpointDTO) }
}

export function toGroupDTO(g: GroupRow): GroupDTO {
  return { id: g.id, name: g.name.trim(), route: g.route, color: g.color, production: g.production }
}

/** What goes to api.saveConfig: no UI-only fields. */
export function toConfig(s: EditorState): EditableConfig {
  return {
    servers: s.servers.map(toServerDTO),
    groups: s.groups.map(toGroupDTO),
    routes: s.routes.map(toRouteDTO),
    defaultRoute: s.defaultRoute,
    tagColors: sortedRecord(s.tagColors),
    revision: s.revision,
  }
}

/** The same content gives the same text whatever the order the keys were added in (dirty tracking). */
function sortedRecord(r: Record<string, string>): Record<string, string> {
  return Object.fromEntries(Object.entries(r).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)))
}

/** Comparable text of the state, for dirty tracking. */
export function snapshot(s: EditorState): string {
  return JSON.stringify(toConfig(s))
}

// --- passwords ---------------------------------------------------------------------------------

export type PasswordView = 'none' | 'saved' | 'removing'

/** `saved`: a password is kept on disk and the field is untouched; `removing`: it will be deleted on save. */
export function passwordView(r: EndpointRow): PasswordView {
  if (r.passwordAction === 'clear') return 'removing'
  if (r.hasPassword && r.passwordAction === 'keep') return 'saved'
  return 'none'
}

/** The user typed in the password field. Emptying it goes back to "keep" (use clearPassword to remove). */
export function editPassword(r: EndpointRow, text: string): void {
  r.password = text
  r.passwordAction = text === '' ? 'keep' : 'set'
}

/** Whether the eye button should fetch the saved password (instead of just toggling visibility). */
export function canReveal(r: EndpointRow): boolean {
  return r.hasPassword && r.id !== '' && r.passwordAction === 'keep' && r.password === ''
}

/** Fills the field with the saved password; the action stays "keep" until the user edits it. */
export function applyRevealed(r: EndpointRow, password: string): void {
  r.password = password
  r.show = true
}

export function clearPassword(r: EndpointRow): void {
  r.password = ''
  r.show = false
  r.passwordAction = 'clear'
}

export function undoClearPassword(r: EndpointRow): void {
  r.passwordAction = 'keep'
}

// --- list editing -------------------------------------------------------------------------------

/** Moves item `i` by `delta`; returns the new index (or `i` when it cannot move). */
export function moveItem<T>(list: T[], i: number, delta: number): number {
  const j = i + delta
  if (i < 0 || i >= list.length || j < 0 || j >= list.length) return i
  const item = list[i]!
  list[i] = list[j]!
  list[j] = item
  return j
}

/** Removes item `i`; returns the index to select afterwards (-1 for an empty list). */
export function removeItem<T>(list: T[], i: number): number {
  if (i < 0 || i >= list.length) return list.length - 1
  list.splice(i, 1)
  return Math.min(i, list.length - 1)
}

/** Deletes a route and resets every reference to it (servers, groups, default) to "inherit". */
export function removeRoute(s: EditorState, routeId: string): void {
  s.routes = s.routes.filter((r) => r.id !== routeId)
  for (const sv of s.servers) if (sv.route === routeId) sv.route = ROUTE_INHERIT
  for (const g of s.groups) if (g.route === routeId) g.route = ROUTE_INHERIT
  if (s.defaultRoute === routeId) s.defaultRoute = ''
}

/** Deletes a group; its servers become ungrouped. */
export function removeGroup(s: EditorState, groupId: string): void {
  s.groups = s.groups.filter((g) => g.id !== groupId)
  for (const sv of s.servers) if (sv.group === groupId) sv.group = ''
}

export interface RouteUsage {
  servers: number
  groups: number
  isDefault: boolean
  /** servers + groups + (isDefault ? 1 : 0) */
  total: number
}

export function routeUsage(s: EditorState, routeId: string): RouteUsage {
  const servers = s.servers.filter((sv) => sv.route === routeId).length
  const groups = s.groups.filter((g) => g.route === routeId).length
  const isDefault = s.defaultRoute === routeId
  return { servers, groups, isDefault, total: servers + groups + (isDefault ? 1 : 0) }
}

// --- client-side hints (Go stays the authority) -----------------------------------------------------

export type EndpointField = 'host' | 'user' | 'port'

export function portValid(text: string): boolean {
  const p = parsePort(text)
  return p >= 1 && p <= 65535
}

export function endpointIssues(r: EndpointRow): EndpointField[] {
  const out: EndpointField[] = []
  if (!r.host.trim()) out.push('host')
  if (!r.user.trim()) out.push('user')
  if (!portValid(r.port)) out.push('port')
  return out
}

export function serverIssues(r: ServerRow): Array<'name' | 'tunnels' | EndpointField> {
  const out: Array<'name' | 'tunnels' | EndpointField> = []
  if (!r.name.trim()) out.push('name')
  out.push(...endpointIssues(r))
  if (r.tunnels.some((x) => tunnelIssues(x).length > 0)) out.push('tunnels')
  return out
}

/** A route is flagged for an empty name or any hop with an issue. */
export function routeHasIssues(r: RouteRow): boolean {
  return !r.name.trim() || r.hops.some((h) => endpointIssues(h).length > 0)
}

export function groupHasIssues(g: GroupRow): boolean {
  return !g.name.trim()
}

export interface IssueCounts {
  servers: number
  routes: number
  groups: number
}

export function issueCounts(s: EditorState): IssueCounts {
  return {
    servers: s.servers.filter((r) => serverIssues(r).length > 0).length,
    routes: s.routes.filter(routeHasIssues).length,
    groups: s.groups.filter(groupHasIssues).length,
  }
}
