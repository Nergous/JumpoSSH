import { computed } from 'vue'
import { api } from '../api'
import { isMainWindow } from '../lib/windowRole'
import { DEFAULT_LANG, i18n, isLang, LANG_KEY, type Lang } from '../i18n'

async function apply(lang: Lang) {
  i18n.global.locale.value = lang
  document.documentElement.lang = lang
  document.title = i18n.global.t('app.title')
  // Go builds its own texts (errors, SSH prompts, file headers) and sets the window title.
  // Only the main window reports it: that is what starts the delivery of queued requests.
  if (!isMainWindow) return
  try {
    await api.setLanguage(lang)
  } catch {
    /* no Wails bridge (tests, browser) */
  }
}

/** Tells the page and Go which language is selected; call once at startup. */
export function initLanguage(): Promise<void> {
  return apply(i18n.global.locale.value as Lang)
}

/** Interface language, shared by the whole app and persisted in localStorage. */
export function useLanguage() {
  const lang = computed(() => i18n.global.locale.value as Lang)

  function setLanguage(next: Lang) {
    if (!isLang(next)) next = DEFAULT_LANG
    void apply(next)
    try {
      localStorage.setItem(LANG_KEY, next)
    } catch {
      /* the language then lasts for this run only */
    }
  }

  return { lang, setLanguage }
}
