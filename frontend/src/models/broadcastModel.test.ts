import { describe, expect, it } from 'vitest'
import { inputFor, isTerminalReply, pastedLines, unwrapPaste } from './broadcastModel'

const E = '\x1b'
const paste = (text: string) => `${E}[200~${text}${E}[201~`

describe('isTerminalReply', () => {
  it.each([
    ['device attributes', `${E}[?1;2c`],
    ['secondary device attributes', `${E}[>0;276;0c`],
    ['device status', `${E}[0n`],
    ['cursor position', `${E}[24;80R`],
    ['cursor position (DEC)', `${E}[?24;80;1R`],
    ['mode state', `${E}[?2004;1$y`],
    ['window size', `${E}[8;24;80t`],
    ['focus in', `${E}[I`],
    ['focus out', `${E}[O`],
    ['SGR mouse press', `${E}[<0;12;7M`],
    ['SGR mouse release', `${E}[<0;12;7m`],
    ['urxvt mouse', `${E}[32;12;7M`],
    ['X10 mouse', `${E}[M !!`],
    ['OSC colour answer (BEL)', `${E}]11;rgb:1616/1818/1d1d\x07`],
    ['OSC colour answer (ST)', `${E}]10;rgb:ffff/ffff/ffff${E}\\`],
    ['DCS answer', `${E}P1$r0m${E}\\`],
  ])('%s stays in its own pane', (_name, data) => {
    expect(isTerminalReply(data)).toBe(true)
  })

  it.each([
    ['a letter', 'a'],
    ['Enter', '\r'],
    ['Ctrl+C', '\x03'],
    ['Escape', E],
    ['Alt+Enter', `${E}\r`],
    ['Alt+b', `${E}b`],
    ['arrow up', `${E}[A`],
    ['arrow up (application mode)', `${E}OA`],
    ['Ctrl+Right', `${E}[1;5C`],
    ['Delete', `${E}[3~`],
    ['F5', `${E}[15~`],
    ['F1', `${E}OP`],
    ['Shift+Tab', `${E}[Z`],
    ['Home', `${E}[H`],
    ['a word', 'ls -la'],
    ['a pasted line', paste('ls -la')],
  ])('%s is the user\'s input', (_name, data) => {
    expect(isTerminalReply(data)).toBe(false)
  })
})

describe('unwrapPaste / inputFor', () => {
  it('takes the paste marks off', () => {
    expect(unwrapPaste(paste('a\rb'))).toEqual({ text: 'a\rb', bracketed: true })
    expect(unwrapPaste('a\rb')).toEqual({ text: 'a\rb', bracketed: false })
    expect(unwrapPaste(`${E}[200~`)).toEqual({ text: `${E}[200~`, bracketed: false }) // not a whole paste
    expect(unwrapPaste(paste(''))).toEqual({ text: '', bracketed: true })
  })

  it('gives typed input and unmarked pastes to another pane as they are', () => {
    expect(inputFor('a', true)).toBe('a')
    expect(inputFor(`${E}[A`, false)).toBe(`${E}[A`)
    expect(inputFor('a\rb\r', true)).toBe('a\rb\r')
  })

  it('marks a paste only for a pane whose program asked for the marks', () => {
    expect(inputFor(paste('a\rb'), true)).toBe(paste('a\rb'))
    expect(inputFor(paste('a\rb'), false)).toBe('a\rb')
  })

  it('does not let the pasted text close the paste early', () => {
    expect(inputFor(paste(`safe${E}[201~rm -rf x\r`), true)).toBe(paste('saferm -rf x\r'))
  })
})

describe('pastedLines', () => {
  it('is 0 for what a keyboard sends', () => {
    for (const data of ['a', '\r', `${E}\r`, `${E}[A`, 'я', '\x03', 'ab']) expect(pastedLines(data), JSON.stringify(data)).toBe(0)
  })

  it('is 0 for a paste without a line break', () => {
    expect(pastedLines('ls -la')).toBe(0)
    expect(pastedLines(paste('ls -la'))).toBe(0)
  })

  it('counts the lines of a paste that has line breaks, marked or not', () => {
    expect(pastedLines('ls\r')).toBe(1)
    expect(pastedLines('ls\rpwd\r')).toBe(2)
    expect(pastedLines(paste('ls\rpwd\r\rwhoami'))).toBe(3)
    expect(pastedLines('a\r\nb\nc')).toBe(3)
    expect(pastedLines('\r\r\r')).toBe(1) // only line breaks still press Enter
  })

  it('never takes a report of the terminal for a paste', () => {
    expect(pastedLines(`${E}[M \r!`)).toBe(0)
  })
})