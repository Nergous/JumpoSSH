import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { PromptEvent } from '../types'

const handlers = new Map<string, (p: never) => void>()
const answerPrompt = vi.fn(async (..._a: unknown[]) => {})

vi.mock('../api', () => ({
  api: { answerPrompt: (...a: unknown[]) => answerPrompt(...a) },
  errorText: (e: unknown) => String(e instanceof Error ? e.message : e),
  onEvent: (name: string, h: (p: never) => void) => {
    handlers.set(name, h)
    return () => handlers.delete(name)
  },
}))

import { usePrompts } from './usePrompts'

const prompt = (id: string): PromptEvent => ({ id, sessionId: 's', kind: 'password', title: 't', text: 'x' })

describe('usePrompts', () => {
  beforeEach(async () => {
    // the queue is module state shared by the tests: drain what an earlier test left
    answerPrompt.mockReset()
    answerPrompt.mockResolvedValue(undefined)
    const p = usePrompts()
    while (p.current.value) await p.answer(false)
    handlers.clear()
    answerPrompt.mockClear()
  })

  it('shows prompts one at a time in arrival order and answers them', async () => {
    const p = usePrompts()
    const off = p.listen()
    handlers.get('prompt')!(prompt('a') as never)
    handlers.get('prompt')!(prompt('b') as never)
    expect(p.current.value?.id).toBe('a')
    await p.answer(true, ['secret'])
    expect(answerPrompt).toHaveBeenCalledWith('a', ['secret'], true)
    expect(p.current.value?.id).toBe('b')
    await p.answer(false)
    expect(answerPrompt).toHaveBeenLastCalledWith('b', [], false)
    expect(p.current.value).toBeNull()
    off()
    expect(handlers.size).toBe(0)
  })

  it('drops a prompt that Go closed (session cancelled)', () => {
    const p = usePrompts()
    p.listen()
    handlers.get('prompt')!(prompt('x') as never)
    handlers.get('prompt')!(prompt('y') as never)
    handlers.get('prompt:close')!('x' as never)
    expect(p.current.value?.id).toBe('y')
  })

  it('ignores an answer when nothing is pending', async () => {
    await usePrompts().answer(true, ['z'])
    expect(answerPrompt).not.toHaveBeenCalled()
  })

  it('keeps the dialog and shows the error when the answer is not delivered, then accepts a retry', async () => {
    const p = usePrompts()
    p.listen()
    handlers.get('prompt')!(prompt('k') as never)
    answerPrompt.mockRejectedValueOnce(new Error('connection closed'))
    await expect(p.answer(true, ['pw'])).resolves.toBeUndefined() // never rejects
    expect(p.current.value?.id).toBe('k')
    expect(p.error.value).toBe('connection closed')
    await p.answer(true, ['pw'])
    expect(p.current.value).toBeNull()
    expect(p.error.value).toBe('')
  })

  it('lets the user close a dead prompt with a second cancel', async () => {
    const p = usePrompts()
    p.listen()
    handlers.get('prompt')!(prompt('d') as never)
    answerPrompt.mockRejectedValue(new Error('unknown prompt'))
    await p.answer(false)
    expect(p.current.value?.id).toBe('d')
    await p.answer(false)
    expect(p.current.value).toBeNull()
  })
})
