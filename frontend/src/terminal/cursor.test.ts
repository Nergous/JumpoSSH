import { beforeEach, expect, it } from 'vitest'
import { Terminal } from '@xterm/xterm'
import { PLAIN, type Appearance } from '../models/appearance'
import { attachCursor, trackCursor, type CursorOverlay } from './cursor'

/** A real terminal for the parser and the buffer; the screen has sizes jsdom does not compute. */
let term: Terminal
let screen: HTMLElement
let render: () => void
let effects: Appearance
let overlay: CursorOverlay

const write = (text: string) => new Promise<void>((done) => term.write(text, () => (render(), done())))
const self = () => screen.querySelector<HTMLElement>('.cursor-fx .self')!
const layer = () => screen.querySelector<HTMLElement>('.cursor-fx')

beforeEach(() => {
  term = new Terminal({ cols: 10, rows: 4, allowProposedApi: true })
  trackCursor(term)
  const element = document.createElement('div')
  screen = element.appendChild(document.createElement('div'))
  screen.className = 'xterm-screen'
  Object.defineProperty(screen, 'clientWidth', { value: 100 })
  Object.defineProperty(screen, 'clientHeight', { value: 80 })
  Object.defineProperty(term, 'element', { value: element })
  render = () => {}
  Object.defineProperty(term, 'onRender', { value: (fn: () => void) => ((render = fn), { dispose: () => (render = () => {}) }) })
  effects = { ...PLAIN, smooth: true }
  overlay = attachCursor(term, () => effects)
  overlay.update()
})

it('follows the cursor and stays in the last column until the line wraps', async () => {
  await write('abc\r\nde')
  expect(self().style.transform).toBe('translate(20px, 20px)')
  expect([self().style.width, self().style.height]).toEqual(['10px', '20px'])
  await write('\r0123456789')
  expect(self().style.transform).toBe('translate(90px, 20px)')
})

it('covers a wide character', async () => {
  await write('漢\r')
  expect(self().style.width).toBe('20px')
})

it('obeys the programs: hidden, another shape, reset', async () => {
  await write('\x1b[?25l')
  expect(layer()!.style.display).toBe('none')
  await write('\x1b[5 q\x1b[?25h')
  expect(layer()!.style.display).toBe('')
  expect(layer()!.dataset.shape).toBe('bar')
  await write('x\x1b[?25l\x1bc')
  expect(layer()!.style.display).toBe('')
  expect(layer()!.dataset.shape).toBe('block')
})

it('is not drawn while the user looks at earlier output', async () => {
  await write('1\r\n2\r\n3\r\n4\r\n5\r\n6\r\n7')
  expect(self().style.transform).toBe('translate(10px, 60px)')
  term.scrollToTop()
  render()
  expect(layer()!.style.display).toBe('none')
})

it('is there only while an effect is on', () => {
  expect(layer()!.className).toBe('cursor-fx smooth')
  effects = { ...PLAIN, glow: true, trail: true }
  overlay.update()
  expect(layer()!.className).toBe('cursor-fx glow trails')
  effects = PLAIN
  overlay.update()
  expect(layer()).toBeNull()
})
