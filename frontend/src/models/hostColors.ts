// The colours a server, a group or a tag can be marked with, and how the marks of the panes of a tab are
// put together. A colour is a name: the shade comes from the theme in use (the --host-<name> tokens of
// styles/themes.css). Go has the same list (catalog.Colors; a test there compares the two).

import type { ServerView } from '../types'

export const HOST_COLORS = ['red', 'orange', 'yellow', 'green', 'teal', 'blue', 'purple', 'pink', 'gray'] as const
export type HostColor = (typeof HOST_COLORS)[number]

export function isHostColor(x: unknown): x is HostColor {
  return typeof x === 'string' && (HOST_COLORS as readonly string[]).includes(x)
}

/** The CSS value of a colour name; undefined for no colour or a name this version does not know. */
export function hostColorVar(color: string | null | undefined): string | undefined {
  return isHostColor(color) ? `var(--host-${color})` : undefined
}

/** How a server is marked: its colour ('' for none) and whether it is a production server. */
export interface Identity {
  color: HostColor | ''
  production: boolean
}

type Marked = Pick<ServerView, 'id'> & Partial<Pick<ServerView, 'color' | 'production'>>

/**
 * The mark of a server as the list has it now. A pane keeps the server it was opened with; looking the
 * server up again makes a colour changed later show in the open tabs too. A server that is not in the list
 * (quick connect, deleted meanwhile) keeps what it was opened with.
 */
export function identityOf(server: Marked, list: readonly ServerView[]): Identity {
  const now = list.find((s) => s.id === server.id) ?? server
  return { color: isHostColor(now.color) ? now.color : '', production: now.production === true }
}

/** The distinct colours of the panes of a tab, in the order of the panes. */
export function distinctColors(marks: readonly Identity[]): HostColor[] {
  const out: HostColor[] = []
  for (const m of marks) if (m.color && !out.includes(m.color)) out.push(m.color)
  return out
}

/**
 * The stripe of a tab: one colour, or equal parts with hard edges when its panes are of servers with
 * different colours. undefined when no pane has a colour.
 */
export function stripeBackground(colors: readonly HostColor[]): string | undefined {
  if (colors.length === 0) return undefined
  if (colors.length === 1) return hostColorVar(colors[0])
  const part = 100 / colors.length
  const stops = colors.map((c, i) => `${hostColorVar(c)} ${round(i * part)}% ${round((i + 1) * part)}%`)
  return `linear-gradient(90deg, ${stops.join(', ')})`
}

const round = (x: number) => Math.round(x * 100) / 100