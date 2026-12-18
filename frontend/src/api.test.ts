import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { onFileDrop } from './api'

type DropCallback = (x: number, y: number, paths: string[]) => void

describe('onFileDrop registry', () => {
  let installed: DropCallback | null
  const on = vi.fn((cb: DropCallback) => {
    installed = cb
  })
  const off = vi.fn(() => {
    installed = null
  })
  const drop = (...paths: string[]) => installed?.(0, 0, paths)

  beforeEach(() => {
    installed = null
    on.mockClear()
    off.mockClear()
    Object.assign(window, { runtime: { OnFileDrop: on, OnFileDropOff: off } })
  })
  afterEach(() => {
    delete (window as { runtime?: unknown }).runtime
  })

  it('installs the Wails callback once and removes it only when the last listener is gone', () => {
    const a = onFileDrop(() => {})
    const b = onFileDrop(() => {})
    expect(on).toHaveBeenCalledTimes(1)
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

  it('an unmounted listener stays quiet and a later one works with a fresh install', () => {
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

  it('does nothing without the Wails runtime', () => {
    delete (window as { runtime?: unknown }).runtime
    const stop = onFileDrop(() => {})
    expect(on).not.toHaveBeenCalled()
    expect(() => stop()).not.toThrow()
  })
})
