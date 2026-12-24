// A cursor of our own over the terminal, for the effects xterm does not have: it glides, glows and leaves a
// trail. It is a few elements above the text that move with CSS, so it costs nothing while the cursor stands
// still and works the same with and without WebGL. The colour of xterm's own cursor hides it meanwhile
// (models/appearance.ts). Its styles are in components/terminal/TerminalView.vue.
import type { IDisposable, Terminal } from '@xterm/xterm'
import type { Appearance } from '../models/appearance'

type Shape = 'block' | 'underline' | 'bar'

interface CursorState {
  /** A program has hidden the cursor (DECTCEM). */
  hidden: boolean
  shape: Shape
}

const states = new WeakMap<Terminal, CursorState>()

/** The shape of DECSCUSR: 0-2 block, 3-4 underline, 5-6 bar. */
const shapeOf = (n: number): Shape => (n >= 5 ? 'bar' : n >= 3 ? 'underline' : 'block')

/** Watches what programs do to the cursor. From the start of a terminal: xterm does not tell it later. */
export function trackCursor(term: Terminal) {
  const s: CursorState = { hidden: false, shape: 'block' }
  states.set(term, s)
  // Every handler returns false: xterm still handles the sequence.
  const mode = (final: string, hidden: boolean) =>
    term.parser.registerCsiHandler({ prefix: '?', final }, (params) => {
      if (params.includes(25)) s.hidden = hidden
      return false
    })
  mode('h', false)
  mode('l', true)
  term.parser.registerCsiHandler({ intermediates: ' ', final: 'q' }, (params) => {
    s.shape = shapeOf(Number(params[0] ?? 0))
    return false
  })
  term.parser.registerCsiHandler({ intermediates: '!', final: 'p' }, () => ((s.hidden = false), false))
  term.parser.registerEscHandler({ final: 'c' }, () => (Object.assign(s, { hidden: false, shape: 'block' }), false))
}

export interface CursorOverlay {
  /** Applies changed effects; none of them removes the overlay. */
  update(): void
  dispose(): void
}

/** Draws the cursor of an opened terminal as long as an effect is on. */
export function attachCursor(term: Terminal, effects: () => Appearance): CursorOverlay {
  let layer: HTMLElement | null = null
  let events: IDisposable | null = null
  let last = ''

  function place() {
    const screen = layer?.parentElement
    if (!layer || !screen) return
    const state = states.get(term) ?? { hidden: false, shape: 'block' as Shape }
    const buffer = term.buffer.active
    const row = buffer.baseY + buffer.cursorY - buffer.viewportY
    const col = Math.min(buffer.cursorX, term.cols - 1) // after the last column until the line wraps
    const w = screen.clientWidth / term.cols
    const h = screen.clientHeight / term.rows
    const seen = !state.hidden && row >= 0 && row < term.rows && w > 0
    layer.style.display = seen ? '' : 'none'
    if (!seen) return
    const wide = buffer.getLine(buffer.baseY + buffer.cursorY)?.getCell(col)?.getWidth() === 2
    const at = `translate(${col * w}px, ${row * h}px)`
    const now = [at, w, h, wide, state.shape].join()
    if (now === last) return
    last = now
    layer.dataset.shape = state.shape
    // Two equal animations take turns: a cursor that moves starts to blink anew, so it is never lost on its way.
    layer.dataset.beat = layer.dataset.beat === 'a' ? 'b' : 'a'
    for (const part of layer.children as Iterable<HTMLElement> & HTMLCollection) {
      part.style.transform = at
      part.style.width = `${wide ? 2 * w : w}px`
      part.style.height = `${h}px`
    }
  }

  const onFocus = () => layer?.classList.add('focused')
  const onBlur = () => layer?.classList.remove('focused')

  function remove() {
    events?.dispose()
    events = null
    term.textarea?.removeEventListener('focus', onFocus)
    term.textarea?.removeEventListener('blur', onBlur)
    layer?.remove()
    layer = null
    last = ''
  }

  function update() {
    const e = effects()
    if (!e.smooth && !e.glow && !e.trail) return remove()
    const screen = term.element?.querySelector('.xterm-screen')
    if (!screen) return
    if (!layer) {
      layer = document.createElement('div')
      layer.setAttribute('aria-hidden', 'true')
      for (const name of ['trail far', 'trail near', 'self']) layer.appendChild(document.createElement('i')).className = name
      screen.appendChild(layer)
      events = term.onRender(place)
      term.textarea?.addEventListener('focus', onFocus)
      term.textarea?.addEventListener('blur', onBlur)
    }
    layer.className = ['cursor-fx', e.smooth && 'smooth', e.glow && 'glow', e.trail && 'trails', document.activeElement === term.textarea && 'focused'].filter(Boolean).join(' ')
    place()
  }

  return { update, dispose: remove }
}
