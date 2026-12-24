import { describe, expect, it } from 'vitest'
import { edgeAt } from './paneDrop'

const box = { left: 100, top: 50, right: 500, bottom: 250 } // 400 x 200

describe('edgeAt', () => {
  it('picks the nearest edge in parts of the size, not in pixels', () => {
    expect(edgeAt(box, 120, 150)).toBe('left')
    expect(edgeAt(box, 480, 150)).toBe('right')
    expect(edgeAt(box, 300, 60)).toBe('top')
    expect(edgeAt(box, 300, 240)).toBe('bottom')
    // 60 px from the left (15% of the width) against 40 px from the top (20% of the height).
    expect(edgeAt(box, 160, 90)).toBe('left')
  })

  it('is nothing outside the pane or for an empty pane', () => {
    expect(edgeAt(box, 99, 150)).toBeNull()
    expect(edgeAt(box, 300, 251)).toBeNull()
    expect(edgeAt({ left: 0, top: 0, right: 0, bottom: 10 }, 0, 5)).toBeNull()
  })
})
