import { afterEach, describe, expect, it } from 'vitest'
import {
  emptyLayout,
  LAYOUT_KEY,
  loadLayout,
  parseLayout,
  resolveLayout,
  saveLayout,
  serializeLayout,
  type LayoutSource,
  type SavedLayout,
} from './sessionLayout'

const tab = (key: string, ids: string[], extra: Partial<LayoutSource> = {}): LayoutSource => ({
  key,
  direction: 'row',
  activePane: `${key}-0`,
  files: false,
  panes: ids.map((id, i) => ({ key: `${key}-${i}`, server: { id } })),
  ...extra,
})

describe('serializeLayout', () => {
  it('keeps server ids, split direction, active pane and tab and the file dock', () => {
    const layout = serializeLayout(
      [tab('t1', ['a']), tab('t2', ['b', 'c'], { direction: 'column', activePane: 't2-1', files: true })],
      't2',
    )
    expect(layout).toEqual({
      version: 1,
      activeTab: 1,
      tabs: [
        { panes: ['a'], direction: 'row', activePane: 0, files: false },
        { panes: ['b', 'c'], direction: 'column', activePane: 1, files: true },
      ],
    })
  })

  it('an empty workspace serializes to an empty layout', () => {
    expect(serializeLayout([], null)).toEqual(emptyLayout())
  })
})

describe('parseLayout', () => {
  it('rejects data of another shape or version', () => {
    for (const bad of [null, 'x', 5, [], { version: 2, tabs: [] }, { version: 1 }, { version: 1, tabs: 'no' }]) {
      expect(parseLayout(bad)).toBeNull()
    }
  })

  it('drops broken tabs and panes and clamps indexes', () => {
    const parsed = parseLayout({
      version: 1,
      activeTab: 9,
      tabs: [
        { panes: ['a', 3, '', 'b'], direction: 'diagonal', activePane: 7, files: 'yes' },
        { panes: [] },
        'junk',
        { panes: ['c'], direction: 'column', activePane: 0, files: true },
      ],
    })
    expect(parsed).toEqual({
      version: 1,
      activeTab: 0,
      tabs: [
        { panes: ['a', 'b'], direction: 'row', activePane: 0, files: false },
        { panes: ['c'], direction: 'column', activePane: 0, files: true },
      ],
    })
  })

  it('never yields more than four panes in a tab', () => {
    const parsed = parseLayout({ version: 1, activeTab: 0, tabs: [{ panes: ['1', '2', '3', '4', '5', '6'], direction: 'row', activePane: 0, files: false }] })
    expect(parsed!.tabs[0]!.panes).toHaveLength(4)
  })
})

describe('resolveLayout', () => {
  const saved: SavedLayout = {
    version: 1,
    activeTab: 1,
    tabs: [
      { panes: ['gone'], direction: 'row', activePane: 0, files: false },
      { panes: ['a', 'gone', 'b'], direction: 'column', activePane: 1, files: true },
    ],
  }

  it('skips servers that no longer exist and reports how many', () => {
    const { layout, skipped } = resolveLayout(saved, new Set(['a', 'b']))
    expect(skipped).toBe(2)
    expect(layout.tabs).toEqual([{ panes: ['a', 'b'], direction: 'column', activePane: 0, files: true }])
    expect(layout.activeTab).toBe(0) // the active tab moved to index 0 when the first one vanished
  })

  it('keeps everything when all servers exist', () => {
    const { layout, skipped } = resolveLayout(saved, new Set(['gone', 'a', 'b']))
    expect(skipped).toBe(0)
    expect(layout).toEqual(saved)
  })

  it('ends up empty when nothing survives', () => {
    const { layout } = resolveLayout(saved, new Set())
    expect(layout).toEqual(emptyLayout())
  })
})

describe('storage', () => {
  afterEach(() => localStorage.clear())

  it('round-trips through localStorage and ignores garbage', () => {
    expect(loadLayout()).toBeNull()
    const layout = serializeLayout([tab('t', ['a'])], 't')
    saveLayout(layout)
    expect(loadLayout()).toEqual(layout)
    localStorage.setItem(LAYOUT_KEY, '{not json')
    expect(loadLayout()).toBeNull()
  })
})
