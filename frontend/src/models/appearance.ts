// How the terminal looks beyond its colours: a picture behind it and the effects of the cursor. Every
// colour theme has its own set. Pure; the state is in composables/useAppearance.ts.
import type { ITheme } from '@xterm/xterm'
import { THEMES, type ThemeId } from './themes'

export interface Appearance {
  /** Not 0: there is a picture (kept in lib/blobStore.ts); a new number for every new picture. */
  image: number
  /** How much of the theme's background covers what is behind the text, in percent. */
  cover: number
  /** Pixels. */
  blur: number
  /** How much of the effect behind the window (Mica, Acrylic) shows through, in percent. */
  glass: number
  /** The cursor glides to its new place. */
  smooth: boolean
  glow: boolean
  trail: boolean
}

/** Below the minimum text would not be readable on a busy picture. */
export const COVER = { min: 50, max: 98, step: 2 } as const
export const BLUR = { min: 0, max: 30, step: 1 } as const
/** The effects are smooth by themselves, so much more of them can show than of a picture. */
export const GLASS = { min: 0, max: 90, step: 5 } as const

export const PLAIN: Readonly<Appearance> = { image: 0, cover: 84, blur: 4, glass: 40, smooth: false, glow: false, trail: false }

function within(value: unknown, range: { min: number; max: number }, fallback: number): number {
  return typeof value === 'number' && Number.isFinite(value) ? Math.min(range.max, Math.max(range.min, Math.round(value))) : fallback
}

export function cleanAppearance(raw: unknown): Appearance {
  const r = (typeof raw === 'object' && raw !== null ? raw : {}) as Record<string, unknown>
  return {
    image: within(r.image, { min: 0, max: Number.MAX_SAFE_INTEGER }, 0),
    cover: within(r.cover, COVER, PLAIN.cover),
    blur: within(r.blur, BLUR, PLAIN.blur),
    glass: within(r.glass, GLASS, PLAIN.glass),
    smooth: r.smooth === true,
    glow: r.glow === true,
    trail: r.trail === true,
  }
}

/** What is saved for all themes; anything unreadable is plain. */
export function cleanAppearances(raw: unknown): Record<ThemeId, Appearance> {
  const r = (typeof raw === 'object' && raw !== null ? raw : {}) as Record<string, unknown>
  return Object.fromEntries(THEMES.map((id) => [id, cleanAppearance(r[id])])) as Record<ThemeId, Appearance>
}

export const hasCursorEffect = (a: Appearance) => a.smooth || a.glow || a.trail

/**
 * The xterm theme. Seen through: the background is transparent, whatever is drawn behind it shows. An own
 * cursor (terminal/cursor.ts) replaces that of xterm, which then takes the colour of the background: xterm
 * makes every cursor colour opaque, so it cannot be hidden in another way.
 */
export function xtermTheme(base: ITheme, seeThrough: boolean, ownCursor: boolean): ITheme {
  const theme = { ...base }
  if (ownCursor) Object.assign(theme, { cursor: base.background, cursorAccent: base.foreground })
  if (seeThrough) theme.background = `${base.background}00`
  return theme
}

/** The size a picture is stored with: not larger than a big screen needs. */
export function fitSize(width: number, height: number, max = 2560): { width: number; height: number } {
  const k = Math.min(1, max / Math.max(width, height, 1))
  return { width: Math.max(1, Math.round(width * k)), height: Math.max(1, Math.round(height * k)) }
}
