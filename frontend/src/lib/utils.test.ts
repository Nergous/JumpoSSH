import { describe, expect, it } from 'vitest'
import { THEMES, TERM_THEMES, isThemeId } from '../models/themes'
import { base64ToBytes, hue, initials } from './utils'

// Cyrillic names ("Веб-сервер" = "web server") are test data: server names are not limited to Latin letters.
describe('initials', () => {
  it('takes the first letters of two words', () => {
    expect(initials('Веб-сервер')).toBe('ВС')
    expect(initials('CI runner')).toBe('CR')
  })
  it('takes two characters of a single word', () => {
    expect(initials('Staging')).toBe('ST')
  })
  it('falls back for empty names', () => {
    expect(initials('---')).toBe('?')
  })
})

describe('hue', () => {
  it('is stable and within 0-359', () => {
    expect(hue('Staging')).toBe(hue('Staging'))
    for (const n of ['a', 'Веб-сервер', '😀 emoji']) {
      expect(hue(n)).toBeGreaterThanOrEqual(0)
      expect(hue(n)).toBeLessThan(360)
    }
  })
})

describe('base64ToBytes', () => {
  it('decodes raw bytes including non-ASCII', () => {
    expect(Array.from(base64ToBytes('AP8Q'))).toEqual([0, 255, 16])
  })
})

describe('themes', () => {
  it('has a terminal palette for every theme', () => {
    for (const id of THEMES) expect(TERM_THEMES[id]?.background).toBeTruthy()
  })
  it('validates ids', () => {
    expect(isThemeId('nord')).toBe(true)
    expect(isThemeId('graphite')).toBe(false)
  })
})
