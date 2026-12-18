import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TransferEvent } from '../types'

const mocks = vi.hoisted(() => {
  const handlers: Array<(ev: TransferEvent) => void> = []
  return {
    handlers,
    unsubscribe: vi.fn(),
    api: { sftpDownload: vi.fn(), sftpUpload: vi.fn(), sftpCancel: vi.fn() },
    onEvent: vi.fn((_name: string, h: (ev: TransferEvent) => void) => {
      handlers.push(h)
      return () => mocks.unsubscribe()
    }),
  }
})

vi.mock('../api', () => ({ api: mocks.api, onEvent: mocks.onEvent, errorText: (e: unknown) => String(e) }))

import { setSessionResolver, useTransfers } from './useTransfers'
import { clearToasts, useToasts } from './useToasts'

const ev = (extra: Partial<TransferEvent> = {}): TransferEvent => ({
  id: 't1', session: 's1', state: 'running', kind: 'download', remote: '/r/a', local: '/l/a', name: 'a', done: 1, total: 10, index: 1, count: 1, message: '', ...extra,
})

describe('transfer store', () => {
  const store = useTransfers()
  let off: () => void
  let alive = true

  beforeEach(() => {
    mocks.handlers.length = 0
    mocks.unsubscribe.mockReset()
    mocks.onEvent.mockClear()
    for (const fn of Object.values(mocks.api)) fn.mockReset()
    store.reset()
    clearToasts()
    alive = true
    setSessionResolver((sid) => (sid === 's1' ? { tabKey: 'tab1', title: 'prod', alive } : null))
    off = store.listen()
  })
  afterEach(() => off())

  it('subscribes once for any number of listeners and unsubscribes with the last one', () => {
    const second = store.listen()
    expect(mocks.onEvent).toHaveBeenCalledTimes(1)
    off()
    expect(mocks.unsubscribe).not.toHaveBeenCalled()
    second()
    second() // releasing twice is harmless
    expect(mocks.unsubscribe).toHaveBeenCalledTimes(1)
    off = store.listen() // re-subscribes for the afterEach
  })

  it('turns events into entries with the session title, independent of any file panel', () => {
    mocks.handlers[0]!(ev())
    mocks.handlers[0]!(ev({ done: 5 }))
    expect(store.entries.value).toHaveLength(1)
    expect(store.entries.value[0]).toMatchObject({ id: 't1', title: 'prod', tabKey: 'tab1', done: 5 })
  })

  it('tells watchers about every applied event and counts running transfers per session', () => {
    const seen: string[] = []
    const stop = store.onUpdate((e) => seen.push(`${e.id}:${e.state}`))
    mocks.handlers[0]!(ev())
    mocks.handlers[0]!(ev({ id: 't2', session: 's2' }))
    mocks.handlers[0]!(ev({ state: 'done' }))
    mocks.handlers[0]!(ev({ done: 9 })) // late update of a finished transfer: no notification
    stop()
    expect(seen).toEqual(['t1:running', 't2:running', 't1:done'])
    expect(store.runningFor(['s1'])).toHaveLength(0)
    expect(store.runningFor(['s2']).map((e) => e.id)).toEqual(['t2'])
  })

  it('removes entries one by one and clears the finished ones only', () => {
    mocks.handlers[0]!(ev())
    mocks.handlers[0]!(ev({ id: 't2', state: 'error', message: 'x' }))
    mocks.handlers[0]!(ev({ id: 't3', state: 'done' }))
    store.clearFinished()
    expect(store.entries.value.map((e) => e.id)).toEqual(['t1'])
    store.remove('t1')
    expect(store.entries.value).toEqual([])
  })

  it('retries a failed download with the stored paths and replaces the entry', async () => {
    mocks.api.sftpDownload.mockResolvedValue('t9')
    mocks.handlers[0]!(ev({ state: 'error', message: 'x' }))
    const entry = store.entries.value[0]!
    expect(store.canRetry(entry)).toBe(true)
    await store.retry(entry)
    expect(mocks.api.sftpDownload).toHaveBeenCalledWith('s1', '/r/a', '/l/a')
    expect(store.entries.value).toEqual([])
  })

  it('resumes a failed upload from the item that failed, using the registered path list', async () => {
    mocks.api.sftpUpload.mockResolvedValue('t9')
    // The id arrives from Go after the first event: the registration may come before or after it.
    mocks.handlers[0]!(ev({ kind: 'upload', remote: '/up', local: '/b', index: 2, count: 3 }))
    store.register('t1', { kind: 'upload', remote: '/up', paths: ['/a', '/b', '/c'] })
    mocks.handlers[0]!(ev({ kind: 'upload', remote: '/up', local: '/b', index: 2, count: 3, state: 'error', message: 'x' }))
    await store.retry(store.entries.value[0]!)
    expect(mocks.api.sftpUpload).toHaveBeenCalledWith('s1', '/up', ['/b', '/c'])
  })

  it('applies a registration that arrives before the first event', () => {
    store.register('t1', { kind: 'upload', remote: '/up', paths: ['/a', '/b'] })
    mocks.handlers[0]!(ev({ kind: undefined, remote: undefined, local: undefined }))
    expect(store.entries.value[0]).toMatchObject({ kind: 'upload', remote: '/up', paths: ['/a', '/b'] })
  })

  it('does not offer a retry once the session is gone, and does not call the API', async () => {
    mocks.handlers[0]!(ev({ state: 'error', message: 'x' }))
    alive = false
    const entry = store.entries.value[0]!
    expect(store.canRetry(entry)).toBe(false)
    await store.retry(entry)
    expect(mocks.api.sftpDownload).not.toHaveBeenCalled()
    expect(store.entries.value).toHaveLength(1)
  })

  it('keeps the failed entry and shows an error when the retry call fails', async () => {
    mocks.api.sftpDownload.mockRejectedValue(new Error('no route'))
    mocks.handlers[0]!(ev({ state: 'cancelled' }))
    await store.retry(store.entries.value[0]!)
    expect(store.entries.value).toHaveLength(1)
    expect(useToasts().toasts.value[0]!.text).toContain('no route')
  })

  it('cancels through the API without complaining when it already finished', async () => {
    mocks.api.sftpCancel.mockRejectedValue(new Error('unknown transfer'))
    await store.cancel('t1')
    expect(mocks.api.sftpCancel).toHaveBeenCalledWith('t1')
    expect(useToasts().toasts.value).toEqual([])
  })
})
