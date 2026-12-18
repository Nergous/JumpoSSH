import { describe, expect, it } from 'vitest'
import { firstSelectable, lastSelectable, nextSelectable, placeMenu, type MenuEntry } from './menuModel'

const e = (id: string, extra: Partial<MenuEntry> = {}): MenuEntry => ({ id, label: id, ...extra })
const list: MenuEntry[] = [e('a'), e('b', { disabled: true }), { id: 's', label: '', separator: true }, e('c'), e('d')]

describe('nextSelectable', () => {
  it('skips separators and disabled entries', () => {
    expect(nextSelectable(list, 0, 1)).toBe(3)
    expect(nextSelectable(list, 3, -1)).toBe(0)
  })
  it('wraps around at both ends', () => {
    expect(nextSelectable(list, 4, 1)).toBe(0)
    expect(nextSelectable(list, 0, -1)).toBe(4)
  })
  it('enters the list from nothing', () => {
    expect(nextSelectable(list, -1, 1)).toBe(0)
    expect(nextSelectable(list, -1, -1)).toBe(4)
  })
  it('returns -1 when nothing can be chosen', () => {
    expect(nextSelectable([], -1, 1)).toBe(-1)
    expect(nextSelectable([e('x', { disabled: true })], -1, 1)).toBe(-1)
  })
  it('first and last', () => {
    expect(firstSelectable(list)).toBe(0)
    expect(lastSelectable(list)).toBe(4)
    expect(firstSelectable([e('x', { disabled: true }), e('y')])).toBe(1)
  })
})

describe('placeMenu', () => {
  it('opens at the pointer when it fits', () => {
    expect(placeMenu(100, 80, 200, 150, 1000, 800)).toEqual({ left: 100, top: 80 })
  })
  it('opens towards the left near the right edge and upwards near the bottom', () => {
    expect(placeMenu(950, 80, 200, 150, 1000, 800)).toEqual({ left: 750, top: 80 })
    expect(placeMenu(100, 750, 200, 150, 1000, 800)).toEqual({ left: 100, top: 600 })
  })
  it('never leaves the window, even for a tiny one', () => {
    const p = placeMenu(10, 10, 300, 400, 200, 300)
    expect(p.left).toBe(6)
    expect(p.top).toBe(6)
  })
})
