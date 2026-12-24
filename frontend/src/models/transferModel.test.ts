import { describe, expect, it } from 'vitest'
import {
  applyEvent,
  capHistory,
  combinedFraction,
  HISTORY_LIMIT,
  overallFraction,
  retryRequest,
  secondsLeft,
  type TransferContext,
  type TransferEntry,
} from './transferModel'
import type { TransferEvent } from '../types'

const ctx = (now = 1000): TransferContext => ({ now, tabKey: 'tab1', title: 'prod' })

function ev(extra: Partial<TransferEvent> = {}): TransferEvent {
  return { id: 't1', session: 's1', state: 'running', kind: 'download', remote: '/r/a.txt', local: 'C:\\dl\\a.txt', name: 'a.txt', done: 0, total: 1000, index: 1, count: 1, message: '', ...extra }
}

const first = (list: TransferEntry[]) => list[0]!

describe('applyEvent', () => {
  it('creates an entry from the first event with the session, tab and server title', () => {
    const list = applyEvent([], ev(), ctx())
    expect(list).toHaveLength(1)
    expect(first(list)).toMatchObject({
      id: 't1', session: 's1', tabKey: 'tab1', title: 'prod', kind: 'download', name: 'a.txt',
      remote: '/r/a.txt', local: 'C:\\dl\\a.txt', state: 'running', startedAt: 1000, finishedAt: null, error: '',
    })
  })

  it('updates by id and estimates the speed from the progress', () => {
    let list = applyEvent([], ev(), ctx(0))
    list = applyEvent(list, ev({ done: 500 }), ctx(1000))
    expect(first(list).done).toBe(500)
    expect(first(list).speed).toBe(500)
    list = applyEvent(list, ev({ done: 600 }), ctx(2000))
    // smoothed between the old estimate (500) and the new sample (100)
    expect(first(list).speed).toBeCloseTo(500 * 0.6 + 100 * 0.4)
  })

  it('does not divide by a tiny interval and survives progress that restarts for the next item', () => {
    let list = applyEvent([], ev({ count: 2 }), ctx(0))
    list = applyEvent(list, ev({ count: 2, done: 900 }), ctx(1000))
    const speed = first(list).speed
    list = applyEvent(list, ev({ count: 2, done: 950 }), ctx(1050))
    expect(first(list).speed).toBe(speed)
    list = applyEvent(list, ev({ count: 2, index: 2, done: 10 }), ctx(2000))
    expect(first(list).speed).toBe(speed) // done went backwards: new baseline, no negative speed
  })

  it('finishes with a message and ignores a late running update', () => {
    let list = applyEvent([], ev(), ctx(0))
    list = applyEvent(list, ev({ state: 'error', message: 'boom' }), ctx(500))
    expect(first(list)).toMatchObject({ state: 'error', error: 'boom', finishedAt: 500, speed: 0 })
    const same = applyEvent(list, ev({ done: 700 }), ctx(900))
    expect(same).toBe(list)
  })

  it('takes upload facts from the registered meta when the event has none', () => {
    const list = applyEvent([], ev({ kind: undefined, remote: undefined, local: undefined }), ctx(), { kind: 'upload', remote: '/up', paths: ['/a', '/b'] })
    expect(first(list)).toMatchObject({ kind: 'upload', remote: '/up', paths: ['/a', '/b'] })
  })
})

describe('history cap', () => {
  it('keeps running transfers and only the newest finished ones', () => {
    let list: TransferEntry[] = []
    for (let i = 0; i < HISTORY_LIMIT + 20; i++) {
      list = applyEvent(list, ev({ id: `d${i}` }), ctx(i))
      list = applyEvent(list, ev({ id: `d${i}`, state: 'done' }), ctx(i + 1))
    }
    list = applyEvent(list, ev({ id: 'run' }), ctx(99999))
    expect(list.filter((e) => e.state === 'done')).toHaveLength(HISTORY_LIMIT)
    expect(list.some((e) => e.id === 'run')).toBe(true)
    expect(list.some((e) => e.id === 'd0')).toBe(false)
    expect(list.some((e) => e.id === `d${HISTORY_LIMIT + 19}`)).toBe(true)
  })

  it('capHistory leaves a short list alone', () => {
    const list = applyEvent([], ev({ state: 'done' }), ctx())
    expect(capHistory(list, 5)).toBe(list)
  })
})

describe('progress helpers', () => {
  const entry = (extra: Partial<TransferEntry> = {}): TransferEntry => ({ ...first(applyEvent([], ev(), ctx(0))), ...extra })

  it('counts finished items of a multi-file upload in the overall fraction', () => {
    expect(overallFraction(entry({ count: 4, index: 3, done: 50, total: 100 }))).toBeCloseTo(0.625)
    expect(overallFraction(entry({ total: 0 }))).toBeNull()
    expect(overallFraction(entry({ state: 'done' }))).toBe(1)
  })

  it('combines running transfers and ignores unknown sizes and finished ones', () => {
    const list = [entry({ id: 'a', done: 500 }), entry({ id: 'b', done: 0 }), entry({ id: 'c', total: 0 }), entry({ id: 'd', state: 'done' })]
    expect(combinedFraction(list)).toBeCloseTo(0.25)
    expect(combinedFraction([])).toBeNull()
  })

  it('estimates the time left only for a single running item', () => {
    expect(secondsLeft(entry({ speed: 100, done: 200, total: 1000 }))).toBe(8)
    expect(secondsLeft(entry({ speed: 0 }))).toBeNull()
    expect(secondsLeft(entry({ speed: 100, count: 2 }))).toBeNull()
  })
})

describe('retryRequest', () => {
  const failed = (extra: Partial<TransferEntry> = {}): TransferEntry => ({
    ...first(applyEvent([], ev({ state: 'error', message: 'x' }), ctx())),
    ...extra,
  })

  it('repeats a download with the same remote and local path', () => {
    expect(retryRequest(failed())).toEqual({ kind: 'download', session: 's1', remote: '/r/a.txt', local: 'C:\\dl\\a.txt' })
  })

  it('is not offered for running or finished transfers', () => {
    expect(retryRequest(failed({ state: 'running' }))).toBeNull()
    expect(retryRequest(failed({ state: 'done' }))).toBeNull()
  })

  it('resumes an upload from the item that failed, not from the start', () => {
    const e = failed({ kind: 'upload', remote: '/up', local: '/b', paths: ['/a', '/b', '/c'], index: 2, count: 3 })
    expect(retryRequest(e)).toEqual({ kind: 'upload', session: 's1', remoteDir: '/up', paths: ['/b', '/c'] })
  })

  it('falls back to the single local path when the full list is unknown', () => {
    const e = failed({ kind: 'upload', remote: '/up', local: '/b', paths: [] })
    expect(retryRequest(e)).toEqual({ kind: 'upload', session: 's1', remoteDir: '/up', paths: ['/b'] })
  })

  it('needs the data it would send', () => {
    expect(retryRequest(failed({ local: '' }))).toBeNull()
    expect(retryRequest(failed({ kind: 'upload', remote: '', paths: ['/a'] }))).toBeNull()
  })

  it('works for a cancelled transfer too', () => {
    expect(retryRequest(failed({ state: 'cancelled' }))).not.toBeNull()
  })
})
