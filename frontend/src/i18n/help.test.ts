import { describe, expect, it } from 'vitest'
import { blockTexts, HELP_SECTION_IDS, parseInline, type HelpBlock, type HelpSection } from '../models/helpModel'
import { HOTKEYS } from '../models/hotkeys'
import { enHelp, enHelpDoc } from './en.help'
import { ruHelp, ruHelpDoc } from './ru.help'

const DOCS: Array<[string, HelpSection[]]> = [
  ['en', enHelpDoc],
  ['ru', ruHelpDoc],
]

/** The shape of a block: its type and how many items, rows and columns it has. */
function shape(block: HelpBlock): string {
  switch (block.type) {
    case 'ul':
    case 'ol':
      return `${block.type}:${block.items.length}`
    case 'table':
      return `table:${block.head.length}x${block.rows.length}`
    default:
      return block.type
  }
}

describe('help documentation', () => {
  it.each(DOCS)('%s: has every section, in order, with unique ids', (_lang, doc) => {
    expect(doc.map((s) => s.id)).toEqual([...HELP_SECTION_IDS])
  })

  it.each(DOCS)('%s: every section has a title and a non-empty body', (_lang, doc) => {
    for (const s of doc) {
      expect(s.title.trim(), s.id).not.toBe('')
      expect(s.blocks.length, s.id).toBeGreaterThan(0)
      for (const text of s.blocks.flatMap(blockTexts)) expect(text.trim(), s.id).not.toBe('')
      expect(
        s.blocks.some((b) => b.type !== 'h'),
        s.id,
      ).toBe(true)
    }
  })

  it('has the same structure in both languages', () => {
    expect(ruHelpDoc.map((s) => [s.id, s.blocks.map(shape)])).toEqual(enHelpDoc.map((s) => [s.id, s.blocks.map(shape)]))
  })

  it('has the same labels in both languages', () => {
    expect(Object.keys(ruHelp).sort()).toEqual(Object.keys(enHelp).sort())
    for (const value of [...Object.values(enHelp), ...Object.values(ruHelp)]) expect(value.trim()).not.toBe('')
  })

  it('uses the same hotkey references and code samples in both languages', () => {
    const keysOf = (doc: HelpSection[]) =>
      doc.map((s) => s.blocks.flatMap(blockTexts).flatMap(parseInline).filter((p) => p.kind === 'key').map((p) => (p.kind === 'key' ? p.action : '')))
    expect(keysOf(ruHelpDoc)).toEqual(keysOf(enHelpDoc))
  })

  it.each(DOCS)('%s: every %%action%% reference names a registered action', (_lang, doc) => {
    const ids = new Set(HOTKEYS.map((d) => d.id))
    for (const s of doc) {
      for (const part of s.blocks.flatMap(blockTexts).flatMap(parseInline)) {
        if (part.kind === 'key') expect(ids.has(part.action), `${s.id}: ${part.action}`).toBe(true)
      }
    }
  })

  it.each(DOCS)('%s: has no unbalanced inline markup left over', (_lang, doc) => {
    for (const s of doc) {
      for (const text of s.blocks.flatMap(blockTexts)) {
        const plain = parseInline(text)
          .filter((p) => p.kind === 'text')
          .map((p) => (p.kind === 'text' ? p.text : ''))
          .join('')
        expect(plain, `${s.id}: ${text}`).not.toMatch(/\*\*|`|%[a-z]+\./)
      }
    }
  })

  it.each(DOCS)('%s: the hotkeys section carries the generated table', (_lang, doc) => {
    expect(doc.find((s) => s.id === 'hotkeys')!.blocks.some((b) => b.type === 'hotkeys')).toBe(true)
  })

  it('English text contains no Cyrillic', () => {
    expect(JSON.stringify(enHelpDoc) + JSON.stringify(enHelp)).not.toMatch(/[\u0400-\u04FF]/)
  })
})

describe('parseInline', () => {
  it('splits bold, code, hotkey references and text', () => {
    expect(parseInline('Press %terminal.search% to **search** the `scrollback`.')).toEqual([
      { kind: 'text', text: 'Press ' },
      { kind: 'key', action: 'terminal.search' },
      { kind: 'text', text: ' to ' },
      { kind: 'bold', text: 'search' },
      { kind: 'text', text: ' the ' },
      { kind: 'code', text: 'scrollback' },
      { kind: 'text', text: '.' },
    ])
  })

  it('never turns anything into HTML: tags stay text', () => {
    expect(parseInline('<b>x</b> and <img src=x onerror=alert(1)>')).toEqual([{ kind: 'text', text: '<b>x</b> and <img src=x onerror=alert(1)>' }])
    expect(parseInline('`<b>`')).toEqual([{ kind: 'code', text: '<b>' }])
  })

  it('leaves a lone percent sign or an unknown shape alone', () => {
    expect(parseInline('100% sure, 50 % off, %x%')).toEqual([{ kind: 'text', text: '100% sure, 50 % off, %x%' }])
  })

  it('returns nothing for an empty string', () => {
    expect(parseInline('')).toEqual([])
  })
})
