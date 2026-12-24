import type { ITheme } from '@xterm/xterm'

export type ThemeId = 'light' | 'dark' | 'nord' | 'sand' | 'terminal'

/** Display names live in the i18n messages (themes.<id>). */
export const THEMES: readonly ThemeId[] = ['light', 'dark', 'nord', 'sand', 'terminal']
/** Light text on a dark background. */
export const isDarkTheme = (id: ThemeId) => id !== 'light' && id !== 'sand'

export const DEFAULT_THEME: ThemeId = 'light'
/** Also read by the inline script in index.html, which paints the saved theme before the bundle loads. */
export const THEME_KEY = 'jumpossh.theme'

export function isThemeId(value: unknown): value is ThemeId {
  return THEMES.includes(value as ThemeId)
}

function ansi(c: string[]): ITheme {
  const [black, red, green, yellow, blue, magenta, cyan, white, bBlack, bRed, bGreen, bYellow, bBlue, bMagenta, bCyan, bWhite] = c
  return {
    black, red, green, yellow, blue, magenta, cyan, white,
    brightBlack: bBlack, brightRed: bRed, brightGreen: bGreen, brightYellow: bYellow,
    brightBlue: bBlue, brightMagenta: bMagenta, brightCyan: bCyan, brightWhite: bWhite,
  }
}

/** xterm palettes matching the CSS colour tokens of each theme (styles/themes.css). */
export const TERM_THEMES: Record<ThemeId, ITheme> = {
  light: {
    background: '#ffffff', foreground: '#1f2328', cursor: '#1f2328', cursorAccent: '#ffffff', selectionBackground: '#bcd4fb',
    ...ansi(['#1f2328', '#cf222e', '#1a7f37', '#9a6700', '#0550ae', '#8250df', '#1b7c83', '#6e7781',
      '#57606a', '#a40e26', '#116329', '#7d4e00', '#0969da', '#6639ba', '#3192aa', '#8c959f']),
  },
  dark: {
    background: '#16181d', foreground: '#d8dce4', cursor: '#d8dce4', cursorAccent: '#16181d', selectionBackground: '#3b5a8a',
  },
  nord: {
    background: '#2e3440', foreground: '#d8dee9', cursor: '#d8dee9', cursorAccent: '#2e3440', selectionBackground: '#434c5e',
    ...ansi(['#3b4252', '#bf616a', '#a3be8c', '#ebcb8b', '#81a1c1', '#b48ead', '#88c0d0', '#e5e9f0',
      '#4c566a', '#d57780', '#b1d196', '#f0d399', '#8cafd2', '#c895bf', '#8fbcbb', '#eceff4']),
  },
  sand: {
    background: '#fbf5e6', foreground: '#4a4638', cursor: '#4a4638', cursorAccent: '#fbf5e6', selectionBackground: '#e6d6a8',
    ...ansi(['#073642', '#c0392b', '#5f7a00', '#8f6a00', '#1f6fb2', '#b02a6b', '#1d7f78', '#8a806a',
      '#586e75', '#a3261b', '#4a6100', '#76560a', '#175a93', '#8d2056', '#156761', '#a89e86']),
  },
  terminal: {
    background: '#0a0d0a', foreground: '#b8e8b8', cursor: '#3ddc84', cursorAccent: '#0a0d0a', selectionBackground: '#1f4d2e',
    ...ansi(['#0a0d0a', '#ff5f5f', '#3ddc84', '#e6d84a', '#5fa8ff', '#d78aff', '#4fe3d0', '#c8e6c8',
      '#4d6a4d', '#ff8a8a', '#7dfcae', '#f3ea7a', '#8cc2ff', '#e6b3ff', '#8ff3e6', '#eaffea']),
  },
}
