import { describe, expect, it } from 'vitest'
import { createExpecter, createPlainText, promptText, recordedText } from './macroModel'

const E = '\x1b'
const bytes = (s: string) => new TextEncoder().encode(s)

describe('createPlainText', () => {
  const sample = `${E}]0;title\x07${E}[1;32muser@web${E}[0m:${E}[34m~/ж${E}[0m$ ${E}(B${E}P1$r0m${E}\\ok${E}]7;file://w/x${E}\\\r\n${E}[?2004h\x08done`
  const text = 'user@web:~/ж$ ok\ndone'

  it('leaves only what is read on the screen', () => {
    expect(createPlainText()(bytes(sample))).toBe(text)
  })

  it('does not care where the chunks are cut', () => {
    const all = bytes(sample)
    for (let size = 1; size <= 7; size++) {
      const plain = createPlainText()
      let out = ''
      for (let i = 0; i < all.length; i += size) out += plain(all.subarray(i, i + size))
      expect(out, `chunks of ${size}`).toBe(text)
    }
  })
})

describe('createExpecter', () => {
  it('finds a text in any case, over chunks and colours, and uses it up', () => {
    const e = createExpecter()
    e.feed(bytes(`[sudo] Pass${E}[1m`))
    expect(e.take('password')).toBe(false)
    e.feed(bytes('word: '))
    expect(e.take('password')).toBe(true)
    expect(e.take('password')).toBe(false)
    e.feed(bytes('Password again'))
    expect(e.take('PASSWORD')).toBe(true)
    expect(e.take('again')).toBe(true)
  })

  it('keeps a bounded amount of output', () => {
    const e = createExpecter()
    e.feed(bytes('first'))
    for (let i = 0; i < 20; i++) e.feed(bytes('x'.repeat(10_000)))
    expect(e.take('first')).toBe(false)
    e.feed(bytes('last'))
    expect(e.take('last')).toBe(true)
  })
})

describe('recordedText', () => {
  it.each([
    ['a line that was echoed', { typed: 'ls -la', edited: false, screen: 'ls -la' }, 'ls -la'],
    ['Enter alone', { typed: '', edited: false, screen: '' }, ''],
    ['a completed or recalled line: the screen knows it', { typed: 'cd /v', edited: true, screen: 'cd /var/log ' }, 'cd /var/log'],
    ['a password', { typed: 'hunter2', edited: false, screen: '' }, null],
    ['a password with a Tab in it', { typed: 'hunter2', edited: true, screen: '' }, null],
    ['a password shown as dots', { typed: 'hunter2', edited: false, screen: '*******' }, null],
    ['a password shown as dots, edited', { typed: 'hunter2', edited: true, screen: '•••' }, null],
  ])('%s', (_name, line, text) => {
    expect(recordedText(line)).toBe(text)
  })
})

it('promptText keeps what is the same on another server', () => {
  expect(promptText('[sudo] password for bob: ')).toBe('password')
  expect(promptText("Enter passphrase for key '/home/bob/.ssh/id': ")).toBe('passphrase')
  expect(promptText('Пароль: ')).toBe('пароль')
  expect(promptText('Continue? ')).toBe('Continue?')
  expect(promptText('')).toBe('')
})
