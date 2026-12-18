import { afterEach, describe, expect, it } from 'vitest'
import { en } from './en'
import { detectLanguage, i18n, LANG_KEY } from './index'
import { ru } from './ru'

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

describe('messages', () => {
  const flatEn = flatten(en)
  const flatRu = flatten(ru)

  it('have the same keys in both languages', () => {
    expect(Object.keys(flatRu).sort()).toEqual(Object.keys(flatEn).sort())
  })

  it('use the same {parameters} in both languages', () => {
    for (const key of Object.keys(flatEn)) expect(params(flatRu[key]!), key).toBe(params(flatEn[key]!))
  })

  it('contain no vue-i18n syntax characters outside {parameters}', () => {
    for (const [key, text] of Object.entries({ ...flatEn, ...Object.fromEntries(Object.entries(flatRu).map(([k, v]) => [`ru.${k}`, v])) })) {
      expect(text.replace(/\{\w+\}/g, ''), key).not.toMatch(/[{}@|$]/)
    }
  })

  it('are never empty', () => {
    for (const [key, text] of [...Object.entries(flatEn), ...Object.entries(flatRu)]) expect(text.trim(), key).not.toBe('')
  })
})

describe('translation', () => {
  afterEach(() => {
    i18n.global.locale.value = 'en'
    localStorage.clear()
  })

  it('switches language and interpolates', () => {
    i18n.global.locale.value = 'ru'
    // The expected text is the Russian translation of "via {route}" (Cyrillic on purpose).
    expect(i18n.global.t('sidebar.via', { route: 'Bastion' })).toBe('через Bastion')
    i18n.global.locale.value = 'en'
    expect(i18n.global.t('sidebar.via', { route: 'Bastion' })).toBe('via Bastion')
  })
})

describe('detectLanguage', () => {
  afterEach(() => localStorage.clear())

  it('prefers the saved language', () => {
    localStorage.setItem(LANG_KEY, 'ru')
    expect(detectLanguage()).toBe('ru')
  })

  it('ignores an unknown saved value', () => {
    localStorage.setItem(LANG_KEY, 'de')
    expect(['ru', 'en']).toContain(detectLanguage())
  })
})
