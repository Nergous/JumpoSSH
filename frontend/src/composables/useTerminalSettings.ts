import { ref } from 'vue'
import { readFlag, readText, writeFlag, writeText } from '../lib/storage'

export const FONT_MIN = 10
export const FONT_MAX = 24
export const FONT_DEFAULT = 14

/** localStorage keys of the terminal preferences. */
export const FONT_SIZE_KEY = 'jumpossh.termFontSize'
export const HARDWARE_KEY = 'jumpossh.termHardware'

/** A whole number inside [FONT_MIN, FONT_MAX]; anything that is not a number gives the default. */
export function clampFontSize(value: unknown): number {
  const n = typeof value === 'number' ? value : typeof value === 'string' && value.trim() !== '' ? Number(value) : NaN
  if (!Number.isFinite(n)) return FONT_DEFAULT
  return Math.min(FONT_MAX, Math.max(FONT_MIN, Math.round(n)))
}

/** The saved font size, or the default when nothing valid is saved. */
export function readFontSize(): number {
  return clampFontSize(readText(FONT_SIZE_KEY))
}

/** Hardware (WebGL) rendering is on by default on Windows only. */
export function defaultHardware(userAgent: string): boolean {
  return /Windows/i.test(userAgent)
}

const fontSize = ref(readFontSize())
const hardware = ref(readFlag(HARDWARE_KEY, defaultHardware(navigator.userAgent)))

/** Terminal preferences shared by every terminal; saved as they change. */
export function useTerminalSettings() {
  function setFontSize(value: unknown) {
    const size = clampFontSize(value)
    fontSize.value = size
    writeText(FONT_SIZE_KEY, String(size))
  }

  const stepFontSize = (delta: number) => setFontSize(fontSize.value + delta)

  function setHardware(value: boolean) {
    hardware.value = value
    writeFlag(HARDWARE_KEY, value)
  }

  return { fontSize, hardware, setFontSize, stepFontSize, setHardware }
}
