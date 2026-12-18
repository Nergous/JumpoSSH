import { describe, expect, it } from 'vitest'
import { createInputQueue } from './inputQueue'

describe('input queue', () => {
  it('sends in order and never overlaps two calls', async () => {
    const sent: string[] = []
    let inFlight = 0
    let maxInFlight = 0
    const q = createInputQueue(async (d) => {
      inFlight++
      maxInFlight = Math.max(maxInFlight, inFlight)
      await new Promise((r) => setTimeout(r, 5))
      sent.push(d)
      inFlight--
    })
    for (const ch of 'hello world') q.push(ch)
    await new Promise((r) => setTimeout(r, 60))
    expect(sent.join('')).toBe('hello world')
    expect(maxInFlight).toBe(1)
    expect(sent.length).toBeLessThan('hello world'.length) // typed-ahead input was joined
  })

  it('survives a failing send', async () => {
    const sent: string[] = []
    let fail = true
    const q = createInputQueue(async (d) => {
      if (fail) {
        fail = false
        throw new Error('gone')
      }
      sent.push(d)
    })
    q.push('a')
    await new Promise((r) => setTimeout(r, 10))
    q.push('b')
    await new Promise((r) => setTimeout(r, 10))
    expect(sent).toEqual(['b'])
  })

  it('clear drops pending input', async () => {
    const sent: string[] = []
    const q = createInputQueue(async (d) => {
      await new Promise((r) => setTimeout(r, 10))
      sent.push(d)
    })
    q.push('a')
    q.push('b')
    q.clear()
    await new Promise((r) => setTimeout(r, 40))
    expect(sent).toEqual(['a'])
  })
})