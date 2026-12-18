import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createSerialSaver } from './saver'

describe('createSerialSaver', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('collapses requests within the delay into one save', async () => {
    const save = vi.fn(async () => {})
    const s = createSerialSaver(save, 300)
    s.schedule()
    await vi.advanceTimersByTimeAsync(200)
    s.schedule()
    await vi.advanceTimersByTimeAsync(299)
    expect(save).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1)
    expect(save).toHaveBeenCalledTimes(1)
  })

  it('flush saves a pending request at once and does nothing when idle', async () => {
    const save = vi.fn(async () => {})
    const s = createSerialSaver(save, 300)
    await s.flush()
    expect(save).not.toHaveBeenCalled()
    s.schedule()
    await s.flush()
    expect(save).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(1000)
    expect(save).toHaveBeenCalledTimes(1) // the timer was cancelled by the flush
  })

  it('never runs two saves at once; a request during a save triggers one more afterwards', async () => {
    let release: () => void = () => {}
    let active = 0
    let maxActive = 0
    const save = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          active++
          maxActive = Math.max(maxActive, active)
          release = () => {
            active--
            resolve()
          }
        }),
    )
    const s = createSerialSaver(save, 100)
    s.schedule()
    await vi.advanceTimersByTimeAsync(100)
    expect(save).toHaveBeenCalledTimes(1)
    s.schedule()
    await vi.advanceTimersByTimeAsync(100)
    expect(save).toHaveBeenCalledTimes(1) // still waiting for the first one
    const done = s.flush()
    release()
    await vi.advanceTimersByTimeAsync(0)
    expect(save).toHaveBeenCalledTimes(2)
    release()
    await done
    expect(maxActive).toBe(1)
  })

  it('keeps going after a failing save and can be cancelled', async () => {
    const save = vi.fn(async () => {
      throw new Error('x')
    })
    const s = createSerialSaver(save, 50)
    s.schedule()
    await s.flush()
    expect(save).toHaveBeenCalledTimes(1)
    s.schedule()
    s.cancel()
    await vi.advanceTimersByTimeAsync(500)
    expect(save).toHaveBeenCalledTimes(1)
  })
})
