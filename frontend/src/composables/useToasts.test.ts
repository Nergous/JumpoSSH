import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { clearToasts, pushToast, safe, TOAST_ERROR_MS, TOAST_MS, useToasts } from './useToasts'

describe('toasts', () => {
  const { toasts } = useToasts()

  beforeEach(() => vi.useFakeTimers())
  afterEach(() => {
    clearToasts()
    vi.useRealTimers()
  })

  it('disappear by themselves, errors later than info', () => {
    pushToast('saved', 'info')
    pushToast('boom')
    vi.advanceTimersByTime(TOAST_MS)
    expect(toasts.value.map((x) => x.text)).toEqual(['boom'])
    vi.advanceTimersByTime(TOAST_ERROR_MS)
    expect(toasts.value).toEqual([])
  })

  it('does not repeat an identical message and keeps only the newest few', () => {
    pushToast('same')
    pushToast('same')
    expect(toasts.value).toHaveLength(1)
    for (let i = 0; i < 9; i++) pushToast(`m${i}`)
    expect(toasts.value).toHaveLength(5)
    expect(toasts.value.at(-1)!.text).toBe('m8')
  })
})

describe('safe', () => {
  const { toasts } = useToasts()
  afterEach(() => clearToasts())

  it('returns the value of a successful call', async () => {
    expect(await safe(Promise.resolve(7), 'x')).toBe(7)
    expect(toasts.value).toEqual([])
  })

  it('turns a rejection into a toast with the label', async () => {
    expect(await safe(Promise.reject(new Error('Error: nope')), 'Open folder')).toBeUndefined()
    expect(toasts.value.map((x) => x.text)).toEqual(['Open folder: nope'])
  })

  it('catches a synchronous throw of the thunk', async () => {
    await safe(() => {
      throw new Error('no bridge')
    }, 'Quit')
    expect(toasts.value[0]!.text).toBe('Quit: no bridge')
  })

  it('stays silent when quiet', async () => {
    await safe(() => Promise.reject(new Error('x')), '', { quiet: true })
    expect(toasts.value).toEqual([])
  })
})
