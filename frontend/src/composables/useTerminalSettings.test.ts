import { beforeEach, describe, expect, it } from 'vitest'
import {
  clampFontSize,
  defaultHardware,
  FONT_DEFAULT,
  FONT_MAX,
  FONT_MIN,
  FONT_SIZE_KEY,
  HARDWARE_KEY,
  readFontSize,
  useTerminalSettings,
} from './useTerminalSettings'

describe('clampFontSize', () => {
  it('keeps a whole number inside the range', () => {
    expect(clampFontSize(16)).toBe(16)
    expect(clampFontSize(FONT_MIN)).toBe(FONT_MIN)
    expect(clampFontSize(FONT_MAX)).toBe(FONT_MAX)
  })

  it('clamps and rounds', () => {
    expect(clampFontSize(3)).toBe(FONT_MIN)
    expect(clampFontSize(99)).toBe(FONT_MAX)
    expect(clampFontSize(13.6)).toBe(14)
    expect(clampFontSize(-5)).toBe(FONT_MIN)
  })

  it('reads text from an input or from storage', () => {
    expect(clampFontSize('18')).toBe(18)
    expect(clampFontSize('30')).toBe(FONT_MAX)
  })

  it('falls back to the default for anything that is not a number', () => {
    for (const v of [null, undefined, '', '  ', 'abc', NaN, Infinity, {}, []]) expect(clampFontSize(v), String(v)).toBe(FONT_DEFAULT)
  })
})

describe('defaultHardware', () => {
  it('is on for Windows only', () => {
    expect(defaultHardware('Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36')).toBe(true)
    expect(defaultHardware('Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/605.1.15')).toBe(false)
    expect(defaultHardware('Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0)')).toBe(false)
  })
})

describe('useTerminalSettings', () => {
  const s = useTerminalSettings()

  beforeEach(() => localStorage.clear())

  it('saves a clamped font size and shares it', () => {
    s.setFontSize(18)
    expect(s.fontSize.value).toBe(18)
    expect(localStorage.getItem(FONT_SIZE_KEY)).toBe('18')
    expect(readFontSize()).toBe(18)
    expect(useTerminalSettings().fontSize.value).toBe(18)

    s.setFontSize('100')
    expect(s.fontSize.value).toBe(FONT_MAX)
    expect(localStorage.getItem(FONT_SIZE_KEY)).toBe(String(FONT_MAX))
  })

  it('steps by one and stops at the ends', () => {
    s.setFontSize(FONT_MAX - 1)
    s.stepFontSize(1)
    s.stepFontSize(1)
    expect(s.fontSize.value).toBe(FONT_MAX)
    s.setFontSize(FONT_MIN + 1)
    s.stepFontSize(-1)
    s.stepFontSize(-1)
    expect(s.fontSize.value).toBe(FONT_MIN)
  })

  it('reads the default when nothing or garbage is stored', () => {
    expect(readFontSize()).toBe(FONT_DEFAULT)
    localStorage.setItem(FONT_SIZE_KEY, 'huge')
    expect(readFontSize()).toBe(FONT_DEFAULT)
    localStorage.setItem(FONT_SIZE_KEY, '99')
    expect(readFontSize()).toBe(FONT_MAX)
  })

  it('saves the hardware rendering flag', () => {
    s.setHardware(false)
    expect(s.hardware.value).toBe(false)
    expect(localStorage.getItem(HARDWARE_KEY)).toBe('0')
    s.setHardware(true)
    expect(localStorage.getItem(HARDWARE_KEY)).toBe('1')
  })
})
