import { describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import { isValidRegex, SEARCH_DECORATIONS, useTerminalSearch, type SearchTarget } from './useTerminalSearch'

function fakeTarget(found = true) {
  let listener: (e: { resultIndex: number; resultCount: number }) => void = () => {}
  const dispose = vi.fn()
  const target = {
    findNext: vi.fn((_t: string, _o?: unknown) => found),
    findPrevious: vi.fn((_t: string, _o?: unknown) => found),
    clearDecorations: vi.fn(),
    clearActiveDecoration: vi.fn(),
    onDidChangeResults: vi.fn((cb: typeof listener) => {
      listener = cb
      return { dispose }
    }),
  }
  return { target: target as SearchTarget & typeof target, emit: (e: { resultIndex: number; resultCount: number }) => listener(e), dispose }
}

describe('isValidRegex', () => {
  it('tells a good expression from a broken one', () => {
    expect(isValidRegex('a+b')).toBe(true)
    expect(isValidRegex('(')).toBe(false)
    expect(isValidRegex('[')).toBe(false)
  })
})

describe('useTerminalSearch', () => {
  it('searches as the query changes, with the options and highlights', async () => {
    const { target } = fakeTarget()
    const s = useTerminalSearch(() => target)
    s.show()
    s.query.value = 'error'
    await nextTick()
    expect(target.findNext).toHaveBeenCalledWith('error', { regex: false, caseSensitive: false, incremental: true, decorations: SEARCH_DECORATIONS })
    s.caseSensitive.value = true
    s.regex.value = true
    await nextTick()
    expect(target.findNext).toHaveBeenLastCalledWith('error', expect.objectContaining({ regex: true, caseSensitive: true }))
  })

  it('moves to the next and previous match', () => {
    const { target } = fakeTarget()
    const s = useTerminalSearch(() => target)
    s.query.value = 'x'
    s.next()
    s.prev()
    expect(target.findNext).toHaveBeenCalledTimes(1)
    expect(target.findPrevious).toHaveBeenCalledWith('x', expect.objectContaining({ incremental: false }))
  })

  it('shows the match counter reported by the add-on', () => {
    const { target, emit } = fakeTarget()
    const s = useTerminalSearch(() => target)
    s.query.value = 'x'
    s.next()
    emit({ resultIndex: 1, resultCount: 5 })
    expect(s.status.value).toBe('count')
    expect([s.resultIndex.value, s.resultCount.value]).toEqual([1, 5])
    emit({ resultIndex: -1, resultCount: 1000 })
    expect(s.status.value).toBe('many')
  })

  it('reports no matches and clears the highlights', () => {
    const { target } = fakeTarget(false)
    const s = useTerminalSearch(() => target)
    s.query.value = 'zzz'
    s.next()
    expect(s.status.value).toBe('none')
    expect(target.clearDecorations).toHaveBeenCalled()
  })

  it('does not search an invalid regular expression', () => {
    const { target } = fakeTarget()
    const s = useTerminalSearch(() => target)
    s.regex.value = true
    s.query.value = '('
    s.next()
    expect(target.findNext).not.toHaveBeenCalled()
    expect(s.invalid.value).toBe(true)
    expect(s.status.value).toBe('invalid')
  })

  it('treats a throwing add-on as an invalid query', () => {
    const { target } = fakeTarget()
    target.findNext.mockImplementation(() => {
      throw new Error('bad')
    })
    const s = useTerminalSearch(() => target)
    s.query.value = 'x'
    s.next()
    expect(s.status.value).toBe('invalid')
  })

  it('clears the highlights and the counter on close, keeping the query', () => {
    const { target, emit } = fakeTarget()
    const s = useTerminalSearch(() => target)
    s.show()
    s.query.value = 'x'
    s.next()
    emit({ resultIndex: 0, resultCount: 2 })
    s.close()
    expect(s.open.value).toBe(false)
    expect(s.resultCount.value).toBe(0)
    expect(target.clearDecorations).toHaveBeenCalled()
    expect(s.query.value).toBe('x')
  })

  it('asks for the focus again when shown while already open', () => {
    const { target } = fakeTarget()
    const s = useTerminalSearch(() => target)
    s.show()
    const tick = s.focusTick.value
    s.show()
    expect(s.open.value).toBe(true)
    expect(s.focusTick.value).toBe(tick + 1)
  })

  it('works without an add-on and unsubscribes on dispose', () => {
    const none = useTerminalSearch(() => undefined)
    none.query.value = 'x'
    expect(() => none.next()).not.toThrow()

    const { target, dispose } = fakeTarget()
    const s = useTerminalSearch(() => target)
    s.query.value = 'x'
    s.next()
    s.dispose()
    expect(dispose).toHaveBeenCalled()
  })
})
