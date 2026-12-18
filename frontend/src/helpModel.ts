// Structure of the in-app help (the texts live in i18n/en.help.ts and i18n/ru.help.ts) and the tiny
// inline markup its strings use. The help is rendered from this data as text nodes and elements, never as HTML.

/** One block of a help section. A string may use the inline markup of parseInline. */
export type HelpBlock =
  | { type: 'p'; text: string }
  | { type: 'h'; text: string }
  | { type: 'ul'; items: string[] }
  | { type: 'ol'; items: string[] }
  | { type: 'note'; text: string }
  | { type: 'table'; head: string[]; rows: string[][] }
  /** The table of all hotkeys with their current combinations; generated, not written. */
  | { type: 'hotkeys' }

export interface HelpSection {
  id: string
  title: string
  blocks: HelpBlock[]
}

/** The sections, in the order the help shows them. Both languages must have exactly these. */
export const HELP_SECTION_IDS = [
  'start',
  'servers',
  'routes',
  'connecting',
  'tabs',
  'terminal',
  'sftp',
  'hotkeys',
  'security',
  'updates',
  'links',
  'settings',
] as const

export type Inline =
  | { kind: 'text'; text: string }
  | { kind: 'bold'; text: string }
  | { kind: 'code'; text: string }
  /** The current hotkey of an action (`%terminal.search%`). */
  | { kind: 'key'; action: string }

const INLINE = /\*\*(.+?)\*\*|`([^`]+)`|%([a-z]+(?:\.[a-z0-9]+)+)%/g

/**
 * Splits a help string into text, **bold**, `code` and %action.id% (a hotkey that always shows the
 * current combination). Nothing else is special, and nothing is ever interpreted as HTML.
 */
export function parseInline(text: string): Inline[] {
  const out: Inline[] = []
  let last = 0
  for (const m of text.matchAll(INLINE)) {
    if (m.index > last) out.push({ kind: 'text', text: text.slice(last, m.index) })
    if (m[1] !== undefined) out.push({ kind: 'bold', text: m[1] })
    else if (m[2] !== undefined) out.push({ kind: 'code', text: m[2] })
    else out.push({ kind: 'key', action: m[3]! })
    last = m.index + m[0].length
  }
  if (last < text.length) out.push({ kind: 'text', text: text.slice(last) })
  return out
}

/** Every string of a block (for checks and for plain-text uses). */
export function blockTexts(block: HelpBlock): string[] {
  switch (block.type) {
    case 'p':
    case 'h':
    case 'note':
      return [block.text]
    case 'ul':
    case 'ol':
      return block.items
    case 'table':
      return [...block.head, ...block.rows.flat()]
    case 'hotkeys':
      return []
  }
}
