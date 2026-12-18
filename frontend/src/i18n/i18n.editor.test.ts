import { describe, expect, it } from 'vitest'
import { enEditor } from './en.editor'
import { ruEditor } from './ru.editor'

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

describe('editor messages', () => {
  const en = flatten(enEditor)
  const ru = flatten(ruEditor)

  it('have the same keys in both languages', () => {
    expect(Object.keys(ru).sort()).toEqual(Object.keys(en).sort())
  })

  it('use the same {parameters}', () => {
    for (const key of Object.keys(en)) expect(params(ru[key]!), key).toBe(params(en[key]!))
  })

  it('contain no vue-i18n syntax characters outside {parameters}', () => {
    for (const [key, text] of [...Object.entries(en), ...Object.entries(ru)]) {
      expect(text.replace(/\{\w+\}/g, ''), key).not.toMatch(/[{}@|$]/)
    }
  })

  it('are never empty', () => {
    for (const [key, text] of [...Object.entries(en), ...Object.entries(ru)]) expect(text.trim(), key).not.toBe('')
  })

  it('keep the keys other code relies on', () => {
    for (const key of ['title', 'plaintextNote', 'secureNote', 'cancel', 'save']) expect(en[key], key).toBeTruthy()
  })
})
