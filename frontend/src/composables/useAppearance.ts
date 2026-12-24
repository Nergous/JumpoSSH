import { computed, ref, watch } from 'vue'
import { api } from '../api'
import { deleteBlob, getBlob, putBlob } from '../lib/blobStore'
import { preparePicture } from '../lib/picture'
import { readJson, writeJson } from '../lib/storage'
import { ownWindow } from '../lib/windowRole'
import { cleanAppearance, cleanAppearances, hasCursorEffect, xtermTheme, type Appearance } from '../models/appearance'
import { isDarkTheme, TERM_THEMES, type ThemeId } from '../models/themes'
import type { WindowEffect, WindowEffectView } from '../types'
import { useTheme } from './useTheme'
import { safe } from './useToasts'

/** localStorage: theme id -> Appearance. */
export const APPEARANCE_KEY = 'jumpossh.appearance'
const blobKey = (theme: ThemeId) => `background-${theme}`

const { themeId } = useTheme()
const all = ref(cleanAppearances(readJson(APPEARANCE_KEY)))
const current = computed(() => all.value[themeId.value])
/** Object URL of the picture of the current theme, or ''. */
const picture = ref('')
const effect = ref<WindowEffectView>({ supported: false, active: '', chosen: '' })

/** Something is to be seen behind the terminal, so it must not paint its own background. */
const seeThrough = computed(() => picture.value !== '' || effect.value.active !== '')
const termTheme = computed(() => xtermTheme(TERM_THEMES[themeId.value], seeThrough.value, hasCursorEffect(current.value)))

let loading = 0
async function loadPicture() {
  const mine = ++loading
  const id = themeId.value
  let blob: Blob | null = null
  if (current.value.image) {
    try {
      blob = await getBlob(blobKey(id))
    } catch {
      /* the terminal stays plain */
    }
  }
  if (mine !== loading) return // another theme or picture was chosen meanwhile
  if (picture.value) URL.revokeObjectURL(picture.value)
  picture.value = blob ? URL.createObjectURL(blob) : ''
}
watch(() => [themeId.value, current.value.image], loadPicture, { immediate: true })

watch(seeThrough, (on) => document.documentElement.toggleAttribute('data-see-through', on), { immediate: true })
watch(() => effect.value.active, (e) => document.documentElement.toggleAttribute('data-window-effect', e !== ''), { immediate: true })

function set(change: Partial<Appearance>, id: ThemeId = themeId.value) {
  all.value = { ...all.value, [id]: cleanAppearance({ ...all.value[id], ...change }) }
  writeJson(APPEARANCE_KEY, all.value)
}

/** Puts a picture behind the terminal of the current theme. Rejects when the file is not a picture. */
async function setPicture(file: Blob) {
  const id = themeId.value
  await putBlob(blobKey(id), await preparePicture(file))
  set({ image: Date.now() }, id)
}

async function removePicture() {
  const id = themeId.value
  set({ image: 0 }, id)
  try {
    await deleteBlob(blobKey(id))
  } catch {
    /* unused from now on */
  }
}

async function loadEffect() {
  const view = await safe(() => api.windowEffect(), '', { quiet: true })
  if (view) effect.value = view
}

async function setEffect(chosen: WindowEffect, failed: string) {
  await safe(() => api.setWindowEffect(chosen), failed)
  await loadEffect()
}

/** Follows changes made in another window and learns how the windows were created. */
function listen(): () => void {
  const onStorage = (e: StorageEvent) => {
    if (e.key === APPEARANCE_KEY) all.value = cleanAppearances(readJson(APPEARANCE_KEY))
  }
  window.addEventListener('storage', onStorage)
  void loadEffect()
  // A light theme over a dark effect would be a muddy grey.
  const stop = watch(() => [effect.value.active !== '', isDarkTheme(themeId.value)] as const, ([on, dark]) => {
    if (on) void safe(() => api.setWindowDark(ownWindow, dark), '', { quiet: true })
  }, { immediate: true })
  return () => {
    window.removeEventListener('storage', onStorage)
    stop()
  }
}

/** The look of the terminal in the current theme. Shared state. */
export function useAppearance() {
  return { current, picture, effect, seeThrough, termTheme, set, setPicture, removePicture, setEffect, listen }
}
