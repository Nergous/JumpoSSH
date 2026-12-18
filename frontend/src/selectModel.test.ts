import { describe, expect, it } from 'vitest'
import { moveIndex, placePopup, typeaheadIndex, type SelectOption } from './selectModel'

const opts = (...labels: string[]): SelectOption[] => labels.map((label, i) => ({ value: String(i), label }))

describe('moveIndex', () => {
  it('moves and stops at the ends', () => {
    expect(moveIndex(0, 1, 3)).toBe(1)
    expect(moveIndex(2, 1, 3)).toBe(2)
    expect(moveIndex(0, -1, 3)).toBe(0)
  })
  it('enters the list from nothing', () => {
    expect(moveIndex(-1, 1, 3)).toBe(0)
    expect(moveIndex(-1, -1, 3)).toBe(2)
  })
  it('handles an empty list', () => {
    expect(moveIndex(0, 1, 0)).toBe(-1)
  })
  it('jumps far, clamped', () => {
    expect(moveIndex(1, 100, 4)).toBe(3)
    expect(moveIndex(1, -100, 4)).toBe(0)
  })
})

describe('typeaheadIndex', () => {
  const list = opts('Inherit', 'Direct', 'Office bastion', 'Edge, two hops')
  it('finds the first option with the prefix, ignoring case', () => {
    expect(typeaheadIndex(list, 'o', -1)).toBe(2)
    expect(typeaheadIndex(list, 'DI', -1)).toBe(1)
  })
  it('keeps the current option while it still matches a longer string', () => {
    expect(typeaheadIndex(list, 'of', 2)).toBe(2)
  })
  it('walks through options with the same letter when it is repeated', () => {
    const l = opts('Alpha', 'Beta', 'Alps', 'Alto')
    expect(typeaheadIndex(l, 'a', 0)).toBe(2)
    expect(typeaheadIndex(l, 'aa', 2)).toBe(3)
    expect(typeaheadIndex(l, 'a', 3)).toBe(0)
  })
  it('returns -1 when nothing matches or there is nothing to match', () => {
    expect(typeaheadIndex(list, 'z', 0)).toBe(-1)
    expect(typeaheadIndex(list, '', 0)).toBe(-1)
    expect(typeaheadIndex([], 'a', 0)).toBe(-1)
  })
})

describe('placePopup', () => {
  it('opens below when it fits', () => {
    expect(placePopup({ top: 100, bottom: 130 }, 800, 200)).toEqual({ above: false, maxHeight: 200 })
  })
  it('opens above when below is too tight and above has more room', () => {
    const p = placePopup({ top: 700, bottom: 730 }, 800, 240)
    expect(p.above).toBe(true)
    expect(p.maxHeight).toBe(240)
  })
  it('stays below and shrinks when both sides are tight but below is larger', () => {
    const p = placePopup({ top: 100, bottom: 130 }, 300, 400)
    expect(p.above).toBe(false)
    expect(p.maxHeight).toBeLessThan(400)
    expect(p.maxHeight).toBeGreaterThanOrEqual(80)
  })
})
