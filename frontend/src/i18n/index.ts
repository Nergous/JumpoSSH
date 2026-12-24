import { createI18n } from 'vue-i18n'
import { messages } from './locales'
import { DEFAULT_LANG, LANGS, type Lang } from './schema'

export { DEFAULT_LANG, type Lang }

/** Languages offered in Settings; each is named in its own language (letters outside ASCII are written as escapes). */
export const LANGUAGES: ReadonlyArray<{ id: Lang; name: string }> = [
  { id: 'ru', name: '\u0420\u0443\u0441\u0441\u043a\u0438\u0439' },
  { id: 'en', name: 'English' },
  { id: 'de', name: 'Deutsch' },
  { id: 'es', name: 'Espa\u00f1ol' },
]

export const LANG_KEY = 'jumpossh.lang'

export function isLang(value: unknown): value is Lang {
  return LANGUAGES.some((l) => l.id === value)
}

/** Saved choice, else the first language of the system the program speaks, else English. */
export function detectLanguage(): Lang {
  try {
    const saved = localStorage.getItem(LANG_KEY)
    if (isLang(saved)) return saved
  } catch {
    /* storage unavailable */
  }
  for (const wanted of navigator.languages?.length ? navigator.languages : [navigator.language ?? '']) {
    const known = LANGS.find((l) => l === wanted.toLowerCase().split('-')[0])
    if (known) return known
  }
  return DEFAULT_LANG
}

export const i18n = createI18n({
  legacy: false,
  locale: detectLanguage(),
  fallbackLocale: DEFAULT_LANG,
  messages,
})

/** For code outside components (composables, api). Components use useI18n(). */
export const t = i18n.global.t
