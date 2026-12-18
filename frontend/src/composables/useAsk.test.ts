import { describe, expect, it } from 'vitest'
import { useAsk } from './useAsk'

describe('useAsk', () => {
  const a = useAsk()

  it('confirm resolves true on "yes" and false on cancel', async () => {
    const yes = a.confirm({ title: 'Delete?', confirm: 'Delete' })
    expect(a.current.value?.title).toBe('Delete?')
    a.answer('')
    expect(await yes).toBe(true)
    expect(a.current.value).toBeNull()

    const no = a.confirm({ title: 'Delete?', confirm: 'Delete' })
    a.answer(null)
    expect(await no).toBe(false)
  })

  it('input resolves to the trimmed text, or null when cancelled or empty', async () => {
    const opts = { title: 'Tag', confirm: 'Add', input: { label: 'Name' } }
    const typed = a.input(opts)
    a.answer('  prod  ')
    expect(await typed).toBe('prod')

    const empty = a.input(opts)
    a.answer('   ')
    expect(await empty).toBeNull()

    const cancelled = a.input(opts)
    a.answer(null)
    expect(await cancelled).toBeNull()
  })

  it('a new question cancels the one still open', async () => {
    const first = a.confirm({ title: 'one', confirm: 'ok' })
    const second = a.confirm({ title: 'two', confirm: 'ok' })
    expect(await first).toBe(false)
    expect(a.current.value?.title).toBe('two')
    a.answer('')
    expect(await second).toBe(true)
  })
})