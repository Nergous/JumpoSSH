import { describe, expect, it } from 'vitest'
import { parseTabPayload, sessionsOf, type TabPayload } from './tabTransfer'

const server = { id: 's1', name: 'web-01', user: 'root', host: 'h', port: 22 }
const pane = (extra: Record<string, unknown> = {}) => ({ server, sid: 'sid-1', status: 'connected', ended: false, attempts: 0, auto: false, retryIn: null, endedSid: null, failure: null, rows: 24, cols: 80, screen: 'hi', ...extra })
const tab = (extra: Record<string, unknown> = {}) => ({ v: 1, layout: { pane: '0' }, activePane: 0, files: true, panes: [pane()], ...extra })
const parse = (x: unknown) => parseTabPayload(JSON.stringify(x))

describe('parseTabPayload', () => {
  it('reads a whole tab', () => {
    const p = parse(tab()) as TabPayload
    expect(p.layout).toEqual({ pane: '0' })
    const layout = { direction: 'column', children: [{ pane: '1' }, { pane: '0' }], sizes: [0.3, 0.7] }
    expect((parse(tab({ layout, panes: [pane(), pane()] })) as TabPayload).layout).toEqual(layout)
    expect(p.files).toBe(true)
    expect(p.panes[0]).toMatchObject({ sid: 'sid-1', status: 'connected', rows: 24, cols: 80, screen: 'hi', retryIn: null })
  })

  it('rejects what is not a tab', () => {
    expect(parseTabPayload('')).toBeNull()
    expect(parseTabPayload('{')).toBeNull()
    expect(parse(null)).toBeNull()
    expect(parse([])).toBeNull()
    expect(parse(tab({ v: 2 }))).toBeNull()
    expect(parse(tab({ panes: [] }))).toBeNull()
    expect(parse(tab({ panes: Array.from({ length: 5 }, () => pane()) }))).toBeNull()
    expect(parse(tab({ panes: [pane({ status: 'nope' })] }))).toBeNull()
    expect(parse(tab({ panes: [pane({ rows: 0 })] }))).toBeNull()
    expect(parse(tab({ panes: [pane({ cols: 'wide' })] }))).toBeNull()
    expect(parse(tab({ panes: [{ ...pane(), server: { name: 'no id' } }] }))).toBeNull()
  })

  it('fills in or limits what is missing or out of range', () => {
    const p = parse(tab({ layout: { pane: '4' }, activePane: 9, files: 'yes', panes: [pane({ sid: '', attempts: -3, retryIn: -1, screen: 5 })] })) as TabPayload
    expect(p.layout).toEqual({ pane: '0' })
    expect(p.activePane).toBe(0)
    expect(p.files).toBe(false)
    expect(p.panes[0]).toMatchObject({ sid: null, attempts: 0, retryIn: null, screen: '' })
  })
})

describe('sessionsOf', () => {
  it('lists the sessions of the panes that have one', () => {
    expect(sessionsOf({ panes: [{ sid: 'a' }, { sid: null }, { sid: 'b' }] })).toEqual(['a', 'b'])
  })
})

describe('the folder of the shell', () => {
  it('moves with the tab; an older or a damaged description has none', () => {
    const read = (extra: Record<string, unknown>) => {
      const p = parseTabPayload(JSON.stringify({ v: 1, activePane: 0, files: true, panes: [pane(extra)] }))!.panes[0]!
      return [p.cwd, p.cwdHost]
    }
    expect(read({ cwd: '/srv', cwdHost: 'web' })).toEqual(['/srv', 'web'])
    expect(read({})).toEqual([null, null])
    expect(read({ cwd: 'srv', cwdHost: 5 })).toEqual([null, null])
  })
})
