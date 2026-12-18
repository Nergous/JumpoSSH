import { createI18n } from 'vue-i18n'
import { en } from './en'
import { ru } from './ru'

export type Lang = 'ru' | 'en'

/** Languages offered in Settings; each is named in its own language (the Russian name is written as escapes to keep the source ASCII). */
export const LANGUAGES: ReadonlyArray<{ id: Lang; name: string }> = [
  { id: 'ru', name: '\u0420\u0443\u0441\u0441\u043a\u0438\u0439' },
  { id: 'en', name: 'English' },
]

export const DEFAULT_LANG: Lang = 'en'
export const LANG_KEY = 'jumpossh.lang'

export function isLang(value: unknown): value is Lang {
  return LANGUAGES.some((l) => l.id === value)
}

/** Saved choice, else the system language (Russian or English), else English. */
export function detectLanguage(): Lang {
  try {
    const saved = localStorage.getItem(LANG_KEY)
    if (isLang(saved)) return saved
  } catch {
    /* storage unavailable */
  }
  return navigator.language?.toLowerCase().startsWith('ru') ? 'ru' : DEFAULT_LANG
}

export const i18n = createI18n({
  legacy: false,
  locale: detectLanguage(),
  fallbackLocale: DEFAULT_LANG,
  messages: { en, ru },
})

/** For code outside components (composables, api). Components use useI18n(). */
export const t = i18n.global.t
