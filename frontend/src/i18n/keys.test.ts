import { describe, expect, it } from 'vitest'
import { HOTKEYS } from '../models/hotkeys'
import { enKeys } from './en.keys'
import { ruKeys } from './ru.keys'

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

describe('hotkey messages', () => {
  const en = flatten(enKeys)
  const ru = flatten(ruKeys)

  it('have the same keys in both languages', () => {
    expect(Object.keys(ru).sort()).toEqual(Object.keys(en).sort())
  })

  it('use the same {parameters} in both languages', () => {
    for (const key of Object.keys(en)) expect(params(ru[key]!), key).toBe(params(en[key]!))
  })

  it('contain no vue-i18n syntax characters outside {parameters}', () => {
    for (const [key, text] of [...Object.entries(en), ...Object.entries(ru).map(([k, v]) => [`ru.${k}`, v] as const)]) {
      expect(text.replace(/\{\w+\}/g, ''), key).not.toMatch(/[{}@|$]/)
    }
  })

  it('are never empty', () => {
    for (const [key, text] of [...Object.entries(en), ...Object.entries(ru)]) expect(text.trim(), key).not.toBe('')
  })

  it('describe every registered action', () => {
    for (const def of HOTKEYS) {
      expect(def.label.startsWith('keys.'), def.id).toBe(true)
      const path = def.label.slice('keys.'.length)
      expect(en[path], def.id).toBeTruthy()
      expect(ru[path], def.id).toBeTruthy()
    }
  })
})
