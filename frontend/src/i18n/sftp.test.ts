import { describe, expect, it } from 'vitest'
import { enSftp } from './en.sftp'
import { ruSftp } from './ru.sftp'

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

describe('SFTP messages', () => {
  const en = flatten(enSftp)
  const ru = flatten(ruSftp)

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
})
