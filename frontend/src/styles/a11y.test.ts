// An audit of every template: what a screen reader and a keyboard need and what is easy to forget. It reads
// the templates (nothing is mounted), so a new component is checked without a test of its own.
import { NodeTypes, parse, type ElementNode, type TemplateChildNode } from '@vue/compiler-dom'
import { describe, expect, it } from 'vitest'
import { THEMES } from '../models/themes'
import themes from './themes.css?raw'

const files = import.meta.glob('../**/*.vue', { query: '?raw', import: 'default', eager: true }) as Record<string, string>

const INTERACTIVE = ['button', 'a', 'input', 'select', 'textarea', 'label', 'summary']
/** Roles that say nothing without a name. */
const NAMED_ROLES = ['dialog', 'alertdialog', 'listbox', 'menu', 'tablist', 'radiogroup', 'combobox', 'slider', 'switch', 'progressbar', 'group', 'img', 'search', 'region']

/** Clicks that the keyboard does in another way. */
function clickIsExtra(el: ElementNode, p: Map<string, string>): boolean {
  return p.get('role') === 'option' // the list or its search box has the focus and moves aria-activedescendant
    || p.get('@click') === 'onCrumbsClick' // the empty part of the path bar; the pencil button does the same
    || el.tag === 'component' // a button whenever it can be clicked (ConnectionMap)
}

/** Name -> value of the attributes and bindings; the handlers as '@click'. The value of a binding is its code. */
function props(el: ElementNode): Map<string, string> {
  const out = new Map<string, string>()
  for (const p of el.props) {
    if (p.type === NodeTypes.ATTRIBUTE) out.set(p.name, p.value?.content ?? '')
    else {
      const arg = p.arg && 'content' in p.arg ? p.arg.content : ''
      const code = p.exp && 'content' in p.exp ? p.exp.content : ''
      if (p.name === 'bind') out.set(arg || 'v-bind', code)
      else if (p.name === 'on') out.set(`@${arg}`, code)
      else out.set(`v-${p.name}`, code)
    }
  }
  return out
}

const hasName = (p: Map<string, string>) => p.has('aria-label') || p.has('aria-labelledby')

/** Whether something inside is read out: text, an interpolation, a slot, a component other than an icon. */
function speaks(nodes: readonly TemplateChildNode[]): boolean {
  return nodes.some((n) => {
    if (n.type === NodeTypes.TEXT) return /[\p{L}\p{N}]/u.test(n.content)
    if (n.type === NodeTypes.INTERPOLATION) return true
    if (n.type !== NodeTypes.ELEMENT) return false
    const p = props(n)
    if (p.get('aria-hidden') === 'true' || n.tag === 'ToolIcon') return false
    return n.tag === 'slot' || hasName(p) || speaks(n.children)
  })
}

function audit(source: string): string[] {
  const template = /<template>[\s\S]*<\/template>/.exec(source)?.[0] ?? ''
  const root = parse(template, { comments: false })
  const labels = new Set<string>()
  const all: Array<{ el: ElementNode; p: Map<string, string>; inLabel: boolean; hidden: boolean }> = []
  const walk = (nodes: readonly TemplateChildNode[], inLabel: boolean, hidden: boolean) => {
    for (const el of nodes) {
      if (el.type !== NodeTypes.ELEMENT) continue
      const p = props(el)
      if (el.tag === 'label' && p.has('for')) labels.add(p.get('for')!)
      const nowHidden = hidden || p.get('aria-hidden') === 'true'
      all.push({ el, p, inLabel, hidden: nowHidden })
      walk(el.children, inLabel || (el.tag === 'label' && speaks(el.children)), nowHidden)
    }
  }
  walk(root.children, false, false)

  const out: string[] = []
  for (const { el, p, inLabel, hidden } of all) {
    if (hidden) continue
    const say = (what: string) => out.push(`<${el.tag}> line ${el.loc.start.line}: ${what}`)
    const role = p.get('role')
    if (el.tag === 'button' && !hasName(p) && !speaks(el.children)) say('a button without a name (a title is not enough)')
    if (['input', 'select', 'textarea'].includes(el.tag) && !hasName(p) && !inLabel && !(p.has('id') && labels.has(p.get('id')!))) say('a field without a label')
    if (el.tag === 'img' && !p.has('alt')) say('a picture without alt')
    if (el.tag === 'svg' && !hasName(p)) say('an svg that is neither named nor hidden')
    if (role && NAMED_ROLES.includes(role) && !hasName(p) && !inLabel && !(p.has('id') && labels.has(p.get('id')!))) say(`role ${role} without a name`)
    if (p.has('@click') && /^[a-z]/.test(el.tag) && !INTERACTIVE.includes(el.tag) && !clickIsExtra(el, p) && !(p.has('role') && p.has('tabindex') && p.has('@keydown'))) say('a click that the keyboard cannot do')
    if (Number(p.get('tabindex')) > 0) say('a positive tabindex breaks the order of the focus')
  }
  return out
}

it('finds what it should find', () => {
  expect(audit('<template><button><ToolIcon /></button><input><label>Name <input></label><label for="x">A</label><input id="x"></template>')).toHaveLength(2)
  expect(audit('<template><div @click="a" /><div role="dialog" /><button>×</button><svg /></template>')).toHaveLength(4)
})

it('sees every component', () => expect(Object.keys(files).length).toBeGreaterThan(60))

it.each(Object.keys(files))('%s', (file) => expect(audit(files[file]!)).toEqual([]))

describe('text is readable in every theme (WCAG AA)', () => {
  const luminance = (hex: string) => {
    const [r, g, b] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255).map((v) => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4)) as [number, number, number]
    return 0.2126 * r + 0.7152 * g + 0.0722 * b
  }
  const contrast = (a: string, b: string) => {
    const [x, y] = [luminance(a), luminance(b)].sort((p, q) => q - p) as [number, number]
    return (x + 0.05) / (y + 0.05)
  }

  it.each(THEMES)('%s', (theme) => {
    const block = new RegExp(`\\[data-theme="${theme}"\\]\\s*\\{([^}]*)\\}`).exec(themes)![1]!
    const color = Object.fromEntries([...block.matchAll(/(--[\w-]+):\s*(#[0-9a-f]{6});/gi)].map((m) => [m[1]!, m[2]!]))
    const low: string[] = []
    const check = (fg: string, bg: string) => {
      const c = contrast(color[fg]!, color[bg]!)
      if (!(c >= 4.5)) low.push(`${fg} on ${bg}: ${c.toFixed(2)}`)
    }
    for (const bg of ['--bg', '--panel', '--panel-2', '--input-bg', '--tab-active-bg']) {
      for (const fg of ['--text', '--muted', '--accent', '--ok', '--warn', '--err']) check(fg, bg)
    }
    check('--accent-fg', '--accent')
    check('--danger-fg', '--err')
    check('--err-fg', '--err-bg')
    expect(low).toEqual([])
  })
})