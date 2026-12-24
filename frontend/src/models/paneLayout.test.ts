import { describe, expect, it } from 'vitest'
import {
  arrange, dividersOf, evenOut, insertAt, isPlain, MIN_SHARE, moveDivider, neighborOf, outerDirection, panesOf, readLayout, rectsOf, removePane, renamePanes, shareAt,
  type Direction, type LayoutNode, type Split,
} from './paneLayout'

const leaf = (pane: string): LayoutNode => ({ pane })
const split = (direction: Direction, children: (string | LayoutNode)[], sizes = children.map(() => 1 / children.length)): Split => ({
  direction, children: children.map((c) => (typeof c === 'string' ? leaf(c) : c)), sizes,
})
/** The tree without its sizes: "a|b" is a row, "a/b" a column. */
const show = (n: LayoutNode): string => ('pane' in n ? n.pane : `(${n.children.map(show).join(n.direction === 'row' ? '|' : '/')})`)
const sizes = (n: LayoutNode) => (n as Split).sizes.map((s) => Math.round(s * 1000) / 1000)

/** a | (b / c) */
const nested = split('row', ['a', split('column', ['b', 'c'])])

describe('insertAt', () => {
  it('splits a pane on any side', () => {
    expect(show(insertAt(leaf('a'), 'a', 'left', leaf('x')))).toBe('(x|a)')
    expect(show(insertAt(leaf('a'), 'a', 'right', leaf('x')))).toBe('(a|x)')
    expect(show(insertAt(leaf('a'), 'a', 'top', leaf('x')))).toBe('(x/a)')
    expect(show(insertAt(leaf('a'), 'a', 'bottom', leaf('x')))).toBe('(a/x)')
  })

  it('divides only the pane it is put on when the direction is the other one', () => {
    const t = insertAt(split('row', ['a', 'b']), 'b', 'bottom', leaf('c'))
    expect(show(t)).toBe('(a|(b/c))')
    expect(sizes(t)).toEqual([0.5, 0.5])
  })

  it('goes on in the same row and keeps even panes even', () => {
    const t = insertAt(split('row', ['a', 'b']), 'a', 'right', leaf('x'))
    expect(show(t)).toBe('(a|x|b)')
    expect(sizes(t)).toEqual([0.333, 0.333, 0.333])
  })

  it('leaves sizes the user has set alone: the pane shares its own room', () => {
    expect(sizes(insertAt(split('row', ['a', 'b'], [0.8, 0.2]), 'a', 'left', leaf('x')))).toEqual([0.4, 0.4, 0.2])
  })

  it('puts in the panes of a whole tab and joins splits of one direction', () => {
    expect(show(insertAt(leaf('a'), 'a', 'right', split('row', ['x', 'y'])))).toBe('(a|x|y)')
    expect(show(insertAt(leaf('a'), 'a', 'right', split('column', ['x', 'y'])))).toBe('(a|(x/y))')
  })

  it('an unknown pane changes nothing', () => {
    expect(insertAt(nested, 'nope', 'left', leaf('x'))).toEqual(nested)
  })
})

describe('removePane', () => {
  it('gives the room to the others and drops a split of one', () => {
    expect(show(removePane(nested, 'c')!)).toBe('(a|b)')
    expect(show(removePane(nested, 'a')!)).toBe('(b/c)')
    expect(sizes(removePane(split('row', ['a', 'b', 'c'], [0.5, 0.25, 0.25]), 'a')!)).toEqual([0.5, 0.5])
    expect(removePane(leaf('a'), 'a')).toBeNull()
  })

  it('joins what becomes a row inside a row', () => {
    const t = split('row', ['a', split('column', ['b', split('row', ['c', 'd'])])])
    expect(show(removePane(t, 'b')!)).toBe('(a|c|d)')
    expect(sizes(removePane(t, 'b')!)).toEqual([0.5, 0.25, 0.25])
  })
})

describe('places and lines', () => {
  it('covers the whole tab', () => {
    expect(rectsOf(nested).get('c')).toEqual({ x: 0.5, y: 0.5, w: 0.5, h: 0.5 })
    expect([...rectsOf(nested).values()].reduce((sum, r) => sum + r.w * r.h, 0)).toBeCloseTo(1)
  })

  it('has a line between neighbours, which knows its split', () => {
    const [outer, inner] = dividersOf(nested)
    expect(outer).toMatchObject({ x: 0.5, y: 0, w: 0, h: 1, path: [], index: 0, direction: 'row', extent: 1 })
    expect(inner).toMatchObject({ x: 0.5, y: 0.5, w: 0.5, h: 0, path: [1], index: 0, direction: 'column', extent: 1 })
    expect(dividersOf(leaf('a'))).toEqual([])
  })

  it('moves a line, not past the smallest size of a pane', () => {
    const t = moveDivider(nested, [1], 0, 0.2)
    expect(shareAt(t, [1], 0)).toBeCloseTo(0.7)
    expect(shareAt(t, [], 0)).toBeCloseTo(0.5)
    expect(sizes(moveDivider(nested, [], 0, 5))).toEqual([1 - MIN_SHARE, MIN_SHARE])
    expect(sizes(moveDivider(nested, [], 0, -5))).toEqual([MIN_SHARE, 1 - MIN_SHARE])
    expect(sizes(evenOut(moveDivider(nested, [], 0, 0.3)))).toEqual([0.5, 0.5])
  })
})

describe('arrange', () => {
  it('lays the panes out in columns, rows or a grid', () => {
    expect(show(arrange(['a', 'b', 'c'], 'columns'))).toBe('(a|b|c)')
    expect(show(arrange(['a', 'b', 'c'], 'rows'))).toBe('(a/b/c)')
    expect(show(arrange(['a', 'b', 'c', 'd'], 'grid'))).toBe('((a|b)/(c|d))')
    expect(show(arrange(['a', 'b', 'c'], 'grid'))).toBe('((a|b)/c)')
    expect(show(arrange(['a'], 'rows'))).toBe('a')
  })
})

describe('neighborOf', () => {
  it('goes to the pane that is really there', () => {
    expect(neighborOf(nested, 'b', 'down')).toBe('c')
    expect(neighborOf(nested, 'c', 'up')).toBe('b')
    expect(neighborOf(nested, 'c', 'left')).toBe('a')
    expect(neighborOf(nested, 'a', 'up')).toBeNull()
    expect(neighborOf(nested, 'c', 'right')).toBeNull()
  })

  it('of several, to the one with the longest common border', () => {
    expect(neighborOf(moveDivider(nested, [1], 0, 0.2), 'a', 'right')).toBe('b')
    expect(neighborOf(moveDivider(nested, [1], 0, -0.2), 'a', 'right')).toBe('c')
  })
})

describe('saving', () => {
  const numbered = renamePanes(nested, (k) => String(['a', 'b', 'c'].indexOf(k)))

  it('reads back what was written', () => {
    expect(readLayout(JSON.parse(JSON.stringify(numbered)), 3)).toEqual(numbered)
    expect(panesOf(numbered)).toEqual(['0', '1', '2'])
  })

  it('refuses a damaged tree', () => {
    expect(readLayout(null, 1)).toBeNull()
    expect(readLayout(numbered, 4)).toBeNull() // a pane is missing
    expect(readLayout(split('row', ['0', '0']), 2)).toBeNull()
    expect(readLayout(split('row', ['0', '7']), 2)).toBeNull()
    expect(readLayout({ ...split('row', ['0', '1']), direction: 'diagonal' }, 2)).toBeNull()
    expect(readLayout(split('row', ['0', '1'], [1]), 2)).toBeNull()
    expect(readLayout(split('row', ['0', '1'], [-1, 1]), 2)).toBeNull()
    expect(readLayout(split('row', ['0', '1'], [0.5, NaN]), 2)).toBeNull()
  })

  it('knows when the direction says everything', () => {
    expect(isPlain(leaf('a'))).toBe(true)
    expect(isPlain(split('column', ['a', 'b']))).toBe(true)
    expect(isPlain(split('row', ['a', 'b'], [0.7, 0.3]))).toBe(false)
    expect(isPlain(nested)).toBe(false)
    expect(outerDirection(nested)).toBe('row')
  })
})
