import { describe, expect, it } from 'vitest'
import { isQuickId, looksLikeSpec, MAX_RECENT, parseRecent, pushRecent, showQuickRow } from './quickModel'

describe('looksLikeSpec', () => {
  it.each(['host', 'example.com', '10.0.0.5', '10.0.0.5:2222', 'host-1.lan:22', 'root@host', 'user@host:2200', 'user@10.0.0.1', 'a.b_c'])('accepts %s', (text) => {
    expect(looksLikeSpec(text)).toBe(true)
  })

  it.each(['', '   ', 'two words', 'user@', '@host', 'a@b@c', 'host:', 'host:port', 'user @host', 'web server'])('rejects "%s"', (text) => {
    expect(looksLikeSpec(text)).toBe(false)
  })

  it('ignores surrounding spaces', () => {
    expect(looksLikeSpec('  root@host  ')).toBe(true)
  })
})

describe('showQuickRow', () => {
  it('always offers a spec with a login, a port or a dot', () => {
    expect(showQuickRow('root@host', 3)).toBe(true)
    expect(showQuickRow('host:22', 3)).toBe(true)
    expect(showQuickRow('10.0.0.5', 1)).toBe(true)
    expect(showQuickRow('example.com', 0)).toBe(true)
  })

  it('offers a bare word only when nothing in the list matches it', () => {
    expect(showQuickRow('web', 2)).toBe(false)
    expect(showQuickRow('web', 0)).toBe(true)
  })

  it('never offers text that is not a spec', () => {
    expect(showQuickRow('', 0)).toBe(false)
    expect(showQuickRow('two words', 0)).toBe(false)
  })
})

describe('pushRecent', () => {
  it('puts the newest first and removes an older copy, ignoring case', () => {
    expect(pushRecent(['a@x', 'b@y'], 'b@y')).toEqual(['b@y', 'a@x'])
    expect(pushRecent(['a@x', 'b@y'], 'A@X')).toEqual(['A@X', 'b@y'])
  })

  it('trims the text and ignores an empty one', () => {
    expect(pushRecent(['a@x'], '  c@z  ')).toEqual(['c@z', 'a@x'])
    expect(pushRecent(['a@x'], '   ')).toEqual(['a@x'])
  })

  it('keeps at most MAX_RECENT entries', () => {
    let list: string[] = []
    for (let i = 0; i < MAX_RECENT + 5; i++) list = pushRecent(list, `h${i}`)
    expect(list).toHaveLength(MAX_RECENT)
    expect(list[0]).toBe(`h${MAX_RECENT + 4}`)
    expect(list).not.toContain('h0')
  })

  it('does not change the list it was given', () => {
    const list = ['a']
    pushRecent(list, 'b')
    expect(list).toEqual(['a'])
  })
})

describe('parseRecent', () => {
  it('keeps the saved order and drops junk and duplicates', () => {
    expect(parseRecent(['a@x', 5, '', 'b@y', null, 'A@X'])).toEqual(['a@x', 'b@y'])
  })

  it('survives anything that is not a list', () => {
    expect(parseRecent(null)).toEqual([])
    expect(parseRecent({ a: 1 })).toEqual([])
    expect(parseRecent('a@x')).toEqual([])
  })

  it('trims an over-long saved list', () => {
    expect(parseRecent(Array.from({ length: 20 }, (_, i) => `h${i}`))).toHaveLength(MAX_RECENT)
  })
})

describe('isQuickId', () => {
  it('recognises the temporary servers of QuickConnect', () => {
    expect(isQuickId('quick:u@h:22')).toBe(true)
    expect(isQuickId('abc')).toBe(false)
  })
})
