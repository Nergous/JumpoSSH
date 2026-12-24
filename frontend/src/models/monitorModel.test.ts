import { describe, expect, it } from 'vitest'
import type { LoadSample } from '../types'
import { DEFAULT_INTERVAL, diskPercent, fullestDisk, HISTORY, level, memPercent, parseInterval, sparkline, uptimeParts, withSample, type ServerLoad } from './monitorModel'

const sample = (extra: Partial<LoadSample> = {}): LoadSample => ({
  cpu: 10, cores: 2, load: [0, 0, 0], memUsed: 25, memTotal: 100, swapUsed: 0, swapTotal: 0, uptime: 0,
  disks: [{ mount: '/', used: 50, avail: 50 }, { mount: '/data', used: 80, avail: 20 }], ...extra,
})

it('percentages', () => {
  expect(memPercent(sample())).toBe(25)
  expect(memPercent(sample({ memTotal: 0 }))).toBe(0)
  expect(diskPercent({ mount: '/', used: 0, avail: 0 })).toBe(0)
  expect(fullestDisk(sample())?.mount).toBe('/data')
  expect(fullestDisk(sample({ disks: [] }))).toBeNull()
  expect([74, 75, 89, 90].map(level)).toEqual(['ok', 'high', 'high', 'full'])
})

it('the history keeps the newest measurements', () => {
  let load: ServerLoad | undefined
  for (let i = 0; i < HISTORY + 5; i++) load = withSample(load, sample({ cpu: i }))
  expect(load!.history).toHaveLength(HISTORY)
  expect(load!.history.at(-1)).toEqual({ cpu: HISTORY + 4, mem: 25 })
})

describe('sparkline', () => {
  it('grows from the right edge', () => {
    expect(sparkline([50], 10, 10, 11)).toBe('10,5')
    expect(sparkline([0, 100], 10, 10, 11)).toBe('9,10 10,0')
  })
  it('leaves out what is unknown and what is too old', () => {
    expect(sparkline([null, 100], 10, 10, 11)).toBe('10,0')
    expect(sparkline([1, 2, 100, 0], 10, 10, 2)).toBe('0,0 10,10')
    expect(sparkline([], 10, 10)).toBe('')
  })
})

it('uptimeParts', () => {
  expect(uptimeParts(93784)).toEqual({ d: 1, h: 2, m: 3 })
  expect(uptimeParts(59)).toEqual({ d: 0, h: 0, m: 0 })
})

it('parseInterval accepts only the offered values', () => {
  expect(['0', '30', null, '', '7', 'x'].map(parseInterval)).toEqual([0, 30, DEFAULT_INTERVAL, DEFAULT_INTERVAL, DEFAULT_INTERVAL, DEFAULT_INTERVAL])
})
