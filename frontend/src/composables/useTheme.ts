import { computed, ref } from 'vue'
import { DEFAULT_THEME, isThemeId, TERM_THEMES, THEME_KEY, type ThemeId } from '../models/themes'

function readSaved(): ThemeId {
  try {
    const saved = localStorage.getItem(THEME_KEY)
    if (isThemeId(saved)) return saved
  } catch {
    /* storage unavailable */
  }
  return DEFAULT_THEME
}

const themeId = ref<ThemeId>(readSaved())

function paint(id: ThemeId) {
  document.documentElement.dataset.theme = id
}
paint(themeId.value)

/** Selected colour theme, shared by the whole app and persisted in localStorage. */
export function useTheme() {
  function setTheme(id: ThemeId) {
    if (!isThemeId(id)) id = DEFAULT_THEME
    themeId.value = id
    paint(id)
    try {
      localStorage.setItem(THEME_KEY, id)
    } catch {
      /* the theme then lasts for this run only */
    }
  }

  return { themeId, setTheme, termTheme: computed(() => TERM_THEMES[themeId.value]) }
}
