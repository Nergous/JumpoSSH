import { describe, expect, it } from 'vitest'
import { MIN_HEIGHT, MIN_WIDTH, resizeBy, sanitizeSize } from './modalSize'

const start = { w: 600, h: 400 }
const room = { w: 1000, h: 700 }

describe('resizeBy', () => {
  it('moves both sides, so the dragged edge follows the pointer', () => {
    expect(resizeBy(start, 'e', 50, 0, room)).toEqual({ w: 700, h: 400 })
    expect(resizeBy(start, 'w', -50, 0, room)).toEqual({ w: 700, h: 400 })
    expect(resizeBy(start, 's', 0, 30, room)).toEqual({ w: 600, h: 460 })
    expect(resizeBy(start, 'n', 0, -30, room)).toEqual({ w: 600, h: 460 })
  })

  it('a corner changes both', () => {
    expect(resizeBy(start, 'se', 10, 20, room)).toEqual({ w: 620, h: 440 })
    expect(resizeBy(start, 'nw', -10, -20, room)).toEqual({ w: 620, h: 440 })
  })

  it('stays between the minimum and the room there is', () => {
    expect(resizeBy(start, 'e', -5000, 0, room).w).toBe(MIN_WIDTH)
    expect(resizeBy(start, 's', 0, -5000, room).h).toBe(MIN_HEIGHT)
    expect(resizeBy(start, 'e', 5000, 0, room).w).toBe(1000)
    expect(resizeBy(start, 's', 0, 5000, room).h).toBe(700)
  })

  it('does not insist on a minimum bigger than the window', () => {
    expect(resizeBy(start, 'e', -5000, 0, { w: 250, h: 700 }).w).toBe(250)
  })
})

describe('sanitizeSize', () => {
  it('accepts a plausible size', () => {
    expect(sanitizeSize({ w: 640.4, h: 480 })).toEqual({ w: 640, h: 480 })
  })

  it('rejects everything else', () => {
    for (const bad of [null, undefined, 5, 'x', [], {}, { w: 'a', h: 400 }, { w: 100, h: 400 }, { w: 600, h: 10 }, { w: 1e9, h: 400 }, { w: NaN, h: 400 }]) {
      expect(sanitizeSize(bad)).toBeNull()
    }
  })
})
