import { describe, expect, it } from 'vitest'
import { clampDock, DEFAULT_DOCK, dockWidthForKey, KEY_STEP, KEY_STEP_BIG, MIN_DOCK } from './useDockWidth'

describe('clampDock', () => {
  it('stays between the minimum and what the window leaves for the terminals', () => {
    expect(clampDock(100, 1600)).toBe(MIN_DOCK)
    expect(clampDock(5000, 1600)).toBe(1600 - 420)
    expect(clampDock(500, 1600)).toBe(500)
  })

  it('never goes below the minimum in a tiny window', () => {
    expect(clampDock(900, 600)).toBe(MIN_DOCK)
  })
})

describe('dockWidthForKey', () => {
  it('left widens and right narrows the dock, shift takes bigger steps', () => {
    expect(dockWidthForKey('ArrowLeft', false, 500, 1600)).toBe(500 + KEY_STEP)
    expect(dockWidthForKey('ArrowRight', false, 500, 1600)).toBe(500 - KEY_STEP)
    expect(dockWidthForKey('ArrowLeft', true, 500, 1600)).toBe(500 + KEY_STEP_BIG)
  })

  it('stops at the limits, Home resets and End takes all the room', () => {
    expect(dockWidthForKey('ArrowRight', false, MIN_DOCK, 1600)).toBe(MIN_DOCK)
    expect(dockWidthForKey('Home', false, 700, 1600)).toBe(DEFAULT_DOCK)
    expect(dockWidthForKey('End', false, 500, 1600)).toBe(1180)
  })

  it('ignores other keys', () => {
    expect(dockWidthForKey('a', false, 500, 1600)).toBeNull()
  })
})
