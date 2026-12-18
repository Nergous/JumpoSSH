import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { onEvent, onFileDrop } from './api'

type Handler = (payload: unknown) => void

describe('onFileDrop registry', () => {
  let installed: Handler | null
  const on = vi.fn((_name: string, h: Handler) => {
    installed = h
    return () => {
      installed = null
      off()
    }
  })
  const off = vi.fn()
  const drop = (...paths: string[]) => installed?.({ paths, target: 'x' })

  beforeEach(() => {
    installed = null
    on.mockClear()
    off.mockClear()
    window.__jumpoShell = { on }
  })
  afterEach(() => {
    delete window.__jumpoShell
  })

  it('subscribes to the drop event once and unsubscribes only when the last listener is gone', () => {
    const a = onFileDrop(() => {})
    const b = onFileDrop(() => {})
    expect(on).toHaveBeenCalledTimes(1)
    expect(on).toHaveBeenCalledWith('files:dropped', expect.any(Function))
    a()
    expect(off).not.toHaveBeenCalled() // b still listens
    b()
    expect(off).toHaveBeenCalledTimes(1)
  })

  it('gives the drop to the newest listener, which may pass it on by returning false', () => {
    const older = vi.fn()
    const newer = vi.fn((): boolean | void => false)
    const offOlder = onFileDrop(older)
    const offNewer = onFileDrop(newer)
    drop('/x')
    expect(newer).toHaveBeenCalledWith(['/x'])
    expect(older).toHaveBeenCalledWith(['/x'])

    newer.mockReturnValue(undefined)
    older.mockClear()
    drop('/y')
    expect(older).not.toHaveBeenCalled() // the newest one took it
    offNewer()
    offOlder()
  })

  it('an unmounted listener stays quiet and a later one works with a fresh subscription', () => {
    const first = vi.fn()
    onFileDrop(first)()
    expect(off).toHaveBeenCalledTimes(1)
    const second = vi.fn()
    const offSecond = onFileDrop(second)
    expect(on).toHaveBeenCalledTimes(2)
    drop('/z')
    expect(first).not.toHaveBeenCalled()
    expect(second).toHaveBeenCalledWith(['/z'])
    offSecond()
  })

  it('a malformed event is a drop of nothing, not a crash', () => {
    const l = vi.fn()
    const stop = onFileDrop(l)
    installed?.({})
    expect(l).toHaveBeenCalledWith([])
    stop()
  })
})

describe('onEvent', () => {
  afterEach(() => {
    delete window.__jumpoShell
  })
  it('passes the payload of the shell event to the handler and returns its unsubscribe', () => {
    const unsubscribe = vi.fn()
    const on = vi.fn((_n: string, h: Handler) => {
      h({ id: 's1' })
      return unsubscribe
    })
    window.__jumpoShell = { on }
    const handler = vi.fn()
    const stop = onEvent('app:connect', handler)
    expect(on).toHaveBeenCalledWith('app:connect', expect.any(Function))
    expect(handler).toHaveBeenCalledWith({ id: 's1' })
    stop()
    expect(unsubscribe).toHaveBeenCalled()
  })
})
