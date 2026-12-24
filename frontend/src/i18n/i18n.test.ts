import { afterEach, describe, expect, it, vi } from 'vitest'
import { detectLanguage, i18n, LANG_KEY, LANGUAGES } from './index'
import { LANGS } from './schema'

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
  afterEach(() => {
    localStorage.clear()
    vi.restoreAllMocks()
  })
  const system = (...languages: string[]) => vi.spyOn(navigator, 'languages', 'get').mockReturnValue(languages)

  it('prefers the saved language', () => {
    localStorage.setItem(LANG_KEY, 'ru')
    expect(detectLanguage()).toBe('ru')
  })

  it('ignores an unknown saved value', () => {
    localStorage.setItem(LANG_KEY, 'xx')
    expect(LANGS).toContain(detectLanguage())
  })

  it('takes the first language of the system that has texts', () => {
    system('fr-FR', 'es-MX', 'ru')
    expect(detectLanguage()).toBe('es')
    system('DE')
    expect(detectLanguage()).toBe('de')
    system('fr', 'ja-JP')
    expect(detectLanguage()).toBe('en')
  })
})

describe('languages', () => {
  it('offers every language that has texts in Settings, each once', () => {
    expect(LANGUAGES.map((l) => l.id).sort()).toEqual([...LANGS].sort())
    for (const l of LANGUAGES) expect(l.name.trim()).not.toBe('')
  })
})
