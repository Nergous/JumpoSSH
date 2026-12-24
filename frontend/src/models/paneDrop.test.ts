import { describe, expect, it } from 'vitest'
import { allowedEdges, dropPlan, edgeAt, type Edge } from './paneDrop'

const box = { left: 100, top: 50, right: 500, bottom: 250 } // 400 x 200
const all: Edge[] = ['left', 'right', 'top', 'bottom']

describe('allowedEdges', () => {
  it('a single pane can be split on any side', () => {
    expect(allowedEdges('row', 1, 4)).toEqual(all)
    expect(allowedEdges('column', 1, 4)).toEqual(all)
  })

  it('a split tab takes a pane only along its direction', () => {
    expect(allowedEdges('row', 2, 4)).toEqual(['left', 'right'])
    expect(allowedEdges('column', 3, 4)).toEqual(['top', 'bottom'])
  })

  it('a full tab takes nothing', () => {
    expect(allowedEdges('row', 4, 4)).toEqual([])
    expect(allowedEdges('column', 5, 4)).toEqual([])
  })
})

describe('edgeAt', () => {
  it('picks the nearest edge in parts of the size, not in pixels', () => {
    expect(edgeAt(box, 120, 150, all)).toBe('left')
    expect(edgeAt(box, 480, 150, all)).toBe('right')
    expect(edgeAt(box, 300, 60, all)).toBe('top')
    expect(edgeAt(box, 300, 240, all)).toBe('bottom')
    // 60 px from the left (15% of the width) against 40 px from the top (20% of the height).
    expect(edgeAt(box, 160, 90, all)).toBe('left')
  })

  it('offers only the allowed edges, anywhere in the pane', () => {
    expect(edgeAt(box, 290, 55, ['left', 'right'])).toBe('left') // near the top, left half
    expect(edgeAt(box, 310, 55, ['left', 'right'])).toBe('right')
    expect(edgeAt(box, 110, 100, ['top', 'bottom'])).toBe('top')
    expect(edgeAt(box, 110, 200, ['top', 'bottom'])).toBe('bottom')
  })

  it('is nothing outside the pane, for an empty pane or when nothing is allowed', () => {
    expect(edgeAt(box, 99, 150, all)).toBeNull()
    expect(edgeAt(box, 300, 251, all)).toBeNull()
    expect(edgeAt({ left: 0, top: 0, right: 0, bottom: 10 }, 0, 5, all)).toBeNull()
    expect(edgeAt(box, 300, 150, [])).toBeNull()
  })
})

describe('dropPlan', () => {
  it('puts the new pane before or after the target, in the direction of the edge', () => {
    expect(dropPlan('left', 1)).toEqual({ direction: 'row', index: 1 })
    expect(dropPlan('right', 1)).toEqual({ direction: 'row', index: 2 })
    expect(dropPlan('top', 0)).toEqual({ direction: 'column', index: 0 })
    expect(dropPlan('bottom', 0)).toEqual({ direction: 'column', index: 1 })
  })
})