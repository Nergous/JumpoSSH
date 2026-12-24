// Contrast of the colours servers are marked with, in every theme. The numbers are the WCAG 2 ones:
// 3:1 for a graphic that carries meaning (a stripe, a dot), 4.5:1 for text.
import { describe, expect, it } from 'vitest'
import view from '../components/tabs/TabView.vue?raw'
import { HOST_COLORS } from '../models/hostColors'
import { TERM_THEMES, THEMES } from '../models/themes'
import base from './base.css?raw'
import css from './themes.css?raw'

/** The tokens of one theme block of themes.css. */
function tokens(theme: string): Record<string, string> {
  const block = new RegExp(`\\[data-theme="${theme}"\\]\\s*\\{([^}]*)\\}`).exec(css)
  if (!block) throw new Error(`no block for theme ${theme}`)
  return Object.fromEntries([...block[1]!.matchAll(/(--[\w-]+):\s*([^;]+);/g)].map((m) => [m[1]!, m[2]!.trim()]))
}

type RGB = [number, number, number]

function rgb(hex: string): RGB {
  const m = /^#([0-9a-f]{6})$/i.exec(hex)
  if (!m) throw new Error(`not a #rrggbb colour: ${hex}`)
  const n = parseInt(m[1]!, 16)
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255]
}

function luminance([r, g, b]: RGB): number {
  const lin = (v: number) => (v / 255 <= 0.03928 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4)
  return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b)
}

function contrast(a: RGB, b: RGB): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x) as [number, number]
  return (hi + 0.05) / (lo + 0.05)
}

/** `top` drawn over `under` with the given opacity. */
function over(top: RGB, under: RGB, opacity: number): RGB {
  return top.map((v, i) => Math.round(v * opacity + under[i]! * (1 - opacity))) as RGB
}

/** The opacities of components/tabs/TabView.vue: the layer of the production banner and the terminal tint. */
const BANNER_LAYER = 0.18
const TINT_LAYER = 0.07

describe('contrast checks themselves', () => {
  it('give the known numbers', () => {
    expect(contrast(rgb('#000000'), rgb('#ffffff'))).toBeCloseTo(21, 1)
    expect(contrast(rgb('#777777'), rgb('#ffffff'))).toBeCloseTo(4.48, 1)
    expect(over(rgb('#ff0000'), rgb('#000000'), 0.5)).toEqual([128, 0, 0])
  })

  it('the opacities are the ones the styles use', () => {
    expect(view).toMatch(/\.prod-banner::before \{[^}]*opacity: \.18;/)
    expect(view).toMatch(/\.tint \{[^}]*opacity: \.07;/)
  })
})

describe.each([...THEMES])('host colours in the %s theme', (theme) => {
  const tk = tokens(theme)
  const color = (name: string) => rgb(tk[name] ?? `missing ${name}`)

  it('defines every colour', () => {
    for (const c of HOST_COLORS) expect(tk[`--host-${c}`], c).toMatch(/^#[0-9a-f]{6}$/i)
  })

  it.each(HOST_COLORS)('%s is visible on every background a mark is drawn on', (c) => {
    // The sidebar and the tab bar, a row or a tab under the pointer, the active tab, the terminal.
    for (const bg of ['--panel', '--panel-2', '--tab-active-bg', '--term-bg', '--bg']) {
      expect(contrast(color(`--host-${c}`), color(bg)), `${c} on ${bg}`).toBeGreaterThanOrEqual(3)
    }
  })

  it.each(HOST_COLORS)('the production banner tinted %s keeps its text readable', (c) => {
    const banner = over(color(`--host-${c}`), color('--panel'), BANNER_LAYER)
    expect(contrast(color('--text'), banner)).toBeGreaterThanOrEqual(4.5)
  })

  it.each(HOST_COLORS)('a terminal tinted %s keeps its text readable', (c) => {
    const tint = color(`--host-${c}`)
    const term = TERM_THEMES[theme]
    const text = over(tint, rgb(term.foreground!), TINT_LAYER) // the layer lies over the text too
    const bg = over(tint, rgb(term.background!), TINT_LAYER)
    expect(contrast(text, bg)).toBeGreaterThanOrEqual(7)
  })

  it('the word of the production mark is readable where it is written', () => {
    // .prod-chip of base.css: the text colour of the theme inside a red frame (the frame is checked above).
    for (const bg of ['--panel', '--panel-2', '--tab-active-bg', '--bg']) {
      expect(contrast(color('--text'), color(bg)), `--text on ${bg}`).toBeGreaterThanOrEqual(4.5)
    }
    expect(contrast(color('--err-fg'), color('--err-bg')), 'the close question').toBeGreaterThanOrEqual(4.5)
  })

  it('the broadcast mark is visible and its text readable', () => {
    // base.css: --broadcast is the orange of the host colours, --broadcast-fg the background of the theme.
    expect(base).toMatch(/--broadcast: var\(--host-orange\); --broadcast-fg: var\(--bg\);/)
    expect(contrast(color('--bg'), color('--host-orange')), 'the text of the badge and of the banner').toBeGreaterThanOrEqual(4.5)
    for (const bg of ['--panel', '--term-bg']) expect(contrast(color('--host-orange'), color(bg)), `the frame on ${bg}`).toBeGreaterThanOrEqual(3)
  })

  it('no two colours are the same shade', () => {
    const shades = HOST_COLORS.map((c) => tk[`--host-${c}`]!.toLowerCase())
    expect(new Set(shades).size).toBe(shades.length)
  })
})