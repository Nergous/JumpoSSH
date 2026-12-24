import { beforeEach, describe, expect, it, vi } from 'vitest'

describe('ownership', () => {
  beforeEach(() => vi.resetModules())

  it('accepts every session while there is only the main window', async () => {
    const o = await import('./ownership')
    o.setSessionOwner(() => false)
    expect(o.isMine('x')).toBe(true)
  })

  it('keeps to its own sessions once another window exists', async () => {
    const o = await import('./ownership')
    o.setSessionOwner((sid) => sid === 'mine')
    o.markSeveralWindows()
    expect(o.isMine('mine')).toBe(true)
    expect(o.isMine('theirs')).toBe(false)
  })
})
