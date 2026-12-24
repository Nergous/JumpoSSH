import { describe, expect, it } from 'vitest'
import { messages } from './messages'
import { LANGS } from './schema'

// One check for every group of texts in messages/: nothing here names a group, so a new one is covered
// without a test of its own. The compiler already refuses different keys (see schema.ts); this also
// catches what types cannot see: the {parameters}, vue-i18n syntax characters and empty texts.

function flatten(obj: object, prefix = ''): Record<string, string> {
  const out: Record<string, string> = {}
  for (const [k, v] of Object.entries(obj)) {
    const key = prefix ? `${prefix}.${k}` : k
    if (typeof v === 'string') out[key] = v
    else Object.assign(out, flatten(v as object, key))
  }
  return out
}

const params = (s: string) => (s.match(/\{\w+\}/g) ?? []).sort().join(',')

const english = flatten(messages.en)

describe.each(LANGS)('messages: %s', (lang) => {
  const texts = flatten(messages[lang])

  it('has the same keys as English', () => {
    expect(Object.keys(texts).sort()).toEqual(Object.keys(english).sort())
  })

  it('uses the same {parameters} as English', () => {
    for (const key of Object.keys(english)) expect(params(texts[key] ?? ''), key).toBe(params(english[key]!))
  })

  it('contains no vue-i18n syntax characters outside {parameters}', () => {
    for (const [key, text] of Object.entries(texts)) expect(text.replace(/\{\w+\}/g, ''), key).not.toMatch(/[{}@|$]/)
  })

  it('is never empty', () => {
    for (const [key, text] of Object.entries(texts)) expect(text.trim(), key).not.toBe('')
  })
})

describe('messages', () => {
  it('cover every part of the interface', () => {
    // A group that is not mounted in messages/index.ts would leave its keys on screen as raw text.
    expect(Object.keys(english).length).toBeGreaterThan(500)
    for (const key of ['sidebar.title', 'editor.title', 'sftp.title', 'termx.search.label', 'extra.quick.recent', 'keys.title', 'help.title']) {
      expect(english[key], key).toBeTruthy()
    }
  })

  it('English texts contain no Cyrillic', () => {
    for (const [key, text] of Object.entries(english)) expect(text, key).not.toMatch(/[\u0400-\u04FF]/)
  })
})