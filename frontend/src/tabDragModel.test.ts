import { describe, expect, it } from 'vitest'
import { DRAG_START, dragStarted, isTornOff, TEAR_DISTANCE } from './tabDragModel'

const bar = { left: 0, top: 40, right: 800, bottom: 80 }

describe('dragStarted', () => {
  it('needs a real movement', () => {
    expect(dragStarted(10, 10, 10 + DRAG_START - 1, 10)).toBe(false)
    expect(dragStarted(10, 10, 10, 10 + DRAG_START)).toBe(true)
    expect(dragStarted(10, 10, 17, 17)).toBe(true)
  })
})

describe('isTornOff', () => {
  it('keeps the tab while the pointer stays near the bar', () => {
    expect(isTornOff(bar, 400, 60, 800, 600)).toBe(false)
    expect(isTornOff(bar, 400, bar.top - TEAR_DISTANCE, 800, 600)).toBe(false)
    expect(isTornOff(bar, 400, bar.bottom + TEAR_DISTANCE, 800, 600)).toBe(false)
  })

  it('tears it out above and below the bar', () => {
    expect(isTornOff(bar, 400, bar.top - TEAR_DISTANCE - 1, 800, 600)).toBe(true)
    expect(isTornOff(bar, 400, bar.bottom + TEAR_DISTANCE + 1, 800, 600)).toBe(true)
  })

  it('tears it out as soon as the pointer leaves the window', () => {
    expect(isTornOff(bar, -1, 60, 800, 600)).toBe(true)
    expect(isTornOff(bar, 801, 60, 800, 600)).toBe(true)
    expect(isTornOff(bar, 400, 601, 800, 600)).toBe(true)
  })
})
