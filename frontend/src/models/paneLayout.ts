// How the panes of a tab share its space: a tree of rows and columns, as in text editors. Any pane can be
// split on any side. Every function is pure and returns a new tree; panes are known by their keys.
import type { Arrow } from './hotkeys'

export type Edge = 'left' | 'right' | 'top' | 'bottom'
export type Direction = 'row' | 'column'

export interface Leaf {
  pane: string
}
export interface Split {
  direction: Direction
  /** Two or more; none of them is a split of the same direction. */
  children: LayoutNode[]
  /** The share of every child; together 1. */
  sizes: number[]
}
export type LayoutNode = Leaf | Split

/** A place in the tab, in parts of its width and height. */
export interface Rect {
  x: number
  y: number
  w: number
  h: number
}

/** The line between two children of a split. */
export interface Divider extends Rect {
  /** The way from the root to the split, and which of its lines this is. */
  path: number[]
  index: number
  direction: Direction
  /** The size of the whole split along its direction, in parts of the tab. */
  extent: number
}

/** A pane cannot be made smaller than this part of its split. */
export const MIN_SHARE = 0.1

const isLeaf = (n: LayoutNode): n is Leaf => 'pane' in n
const directionOf = (edge: Edge): Direction => (edge === 'left' || edge === 'right' ? 'row' : 'column')
const equal = (n: number): number[] => Array.from({ length: n }, () => 1 / n)
const isEven = (sizes: readonly number[]) => sizes.every((s) => Math.abs(s - 1 / sizes.length) < 0.001)

/** Makes a valid split of any children: nested splits of the same direction are taken in, shares add up to 1. */
function join(direction: Direction, children: readonly LayoutNode[], sizes: readonly number[]): LayoutNode {
  const flat: LayoutNode[] = []
  const shares: number[] = []
  children.forEach((c, i) => {
    if (isLeaf(c) || c.direction !== direction) {
      flat.push(c)
      shares.push(sizes[i]!)
    } else {
      flat.push(...c.children)
      shares.push(...c.sizes.map((s) => s * sizes[i]!))
    }
  })
  if (flat.length === 1) return flat[0]!
  const sum = shares.reduce((a, b) => a + b, 0)
  return { direction, children: flat, sizes: shares.map((s) => s / sum) }
}

/** The keys of the panes, from left to right and from top to bottom. */
export function panesOf(node: LayoutNode): string[] {
  return isLeaf(node) ? [node.pane] : node.children.flatMap(panesOf)
}

/** Puts `node` (a pane, or the panes of a whole tab) on one side of the pane `target`. */
export function insertAt(root: LayoutNode, target: string, edge: Edge, node: LayoutNode): LayoutNode {
  const direction = directionOf(edge)
  const before = edge === 'left' || edge === 'top'
  if (isLeaf(root)) return root.pane === target ? join(direction, before ? [node, root] : [root, node], [0.5, 0.5]) : root
  const at = root.children.findIndex((c) => panesOf(c).includes(target))
  if (at < 0) return root
  const children = [...root.children]
  children[at] = insertAt(children[at]!, target, edge, node)
  const next = join(root.direction, children, root.sizes)
  // Shares the user has not changed stay even: a third column makes three thirds, not a half and two quarters.
  const grown = !isLeaf(next) && next.children.length > root.children.length
  return grown && isEven(root.sizes) ? { ...next, sizes: equal(next.children.length) } : next
}

/** Takes a pane out; its neighbours grow. Null when it was the only one. */
export function removePane(root: LayoutNode, key: string): LayoutNode | null {
  if (isLeaf(root)) return root.pane === key ? null : root
  const children: LayoutNode[] = []
  const sizes: number[] = []
  root.children.forEach((c, i) => {
    const rest = removePane(c, key)
    if (!rest) return
    children.push(rest)
    sizes.push(root.sizes[i]!)
  })
  return children.length ? join(root.direction, children, sizes) : null
}

/** Gives the panes other names. */
export function renamePanes(root: LayoutNode, name: (key: string) => string): LayoutNode {
  return isLeaf(root) ? { pane: name(root.pane) } : { ...root, children: root.children.map((c) => renamePanes(c, name)) }
}

const FULL: Rect = { x: 0, y: 0, w: 1, h: 1 }

function boxes({ direction, sizes }: Split, box: Rect): Rect[] {
  let from = 0
  return sizes.map((s) => {
    const r = direction === 'row' ? { x: box.x + from * box.w, y: box.y, w: s * box.w, h: box.h } : { x: box.x, y: box.y + from * box.h, w: box.w, h: s * box.h }
    from += s
    return r
  })
}

/** Where every pane is. */
export function rectsOf(root: LayoutNode, box: Rect = FULL): Map<string, Rect> {
  if (isLeaf(root)) return new Map([[root.pane, box]])
  const parts = boxes(root, box)
  return new Map(root.children.flatMap((c, i) => [...rectsOf(c, parts[i])]))
}

/** The lines between the panes. */
export function dividersOf(root: LayoutNode, box: Rect = FULL, path: number[] = []): Divider[] {
  if (isLeaf(root)) return []
  const { direction } = root
  const parts = boxes(root, box)
  const extent = direction === 'row' ? box.w : box.h
  return root.children.flatMap((c, i) => {
    const part = parts[i]!
    const line: Rect = direction === 'row' ? { ...part, w: 0 } : { ...part, h: 0 }
    return [...(i ? [{ ...line, path, index: i - 1, direction, extent }] : []), ...dividersOf(c, part, [...path, i])]
  })
}

/** The share of the panes before a line, of the two it lies between (0 to 1). */
export function shareAt(root: LayoutNode, path: readonly number[], index: number): number {
  const split = path.reduce<LayoutNode>((n, i) => (isLeaf(n) ? n : n.children[i]!), root)
  if (isLeaf(split)) return 0.5
  return split.sizes[index]! / (split.sizes[index]! + split.sizes[index + 1]!)
}

/** Moves a line by a part of its split. */
export function moveDivider(root: LayoutNode, path: readonly number[], index: number, by: number): LayoutNode {
  if (isLeaf(root)) return root
  const [step, ...rest] = path
  if (step !== undefined) return { ...root, children: root.children.map((c, i) => (i === step ? moveDivider(c, rest, index, by) : c)) }
  const a = root.sizes[index]
  const b = root.sizes[index + 1]
  if (a === undefined || b === undefined) return root
  const min = Math.min(MIN_SHARE, a, b)
  const next = Math.min(a + b - min, Math.max(min, a + by))
  return { ...root, sizes: root.sizes.map((s, i) => (i === index ? next : i === index + 1 ? a + b - next : s)) }
}

/** Gives the panes of every row and column the same size. */
export function evenOut(root: LayoutNode): LayoutNode {
  return isLeaf(root) ? root : { ...root, children: root.children.map(evenOut), sizes: equal(root.children.length) }
}

export type Arrangement = 'columns' | 'rows' | 'grid'

/** Lays panes out anew: side by side, one below the other, or two in every row. */
export function arrange(keys: readonly string[], as: Arrangement): LayoutNode {
  const leaves = keys.map((pane): LayoutNode => ({ pane }))
  if (as !== 'grid') return join(as === 'columns' ? 'row' : 'column', leaves, equal(leaves.length))
  const rows: LayoutNode[] = []
  for (let i = 0; i < leaves.length; i += 2) {
    const row = leaves.slice(i, i + 2)
    rows.push(join('row', row, equal(row.length)))
  }
  return join('column', rows, equal(rows.length))
}

/** The pane next to one, in the direction of an arrow: the one that shares the longest border with it. */
export function neighborOf(root: LayoutNode, key: string, arrow: Arrow): string | null {
  const all = rectsOf(root)
  const me = all.get(key)
  if (!me) return null
  const near = (a: number, b: number) => Math.abs(a - b) < 0.0001
  const overlap = (a: number, al: number, b: number, bl: number) => Math.min(a + al, b + bl) - Math.max(a, b)
  let best: string | null = null
  let most = 0.0001
  for (const [k, r] of all) {
    const touches =
      arrow === 'left' ? near(r.x + r.w, me.x)
      : arrow === 'right' ? near(r.x, me.x + me.w)
      : arrow === 'up' ? near(r.y + r.h, me.y)
      : near(r.y, me.y + me.h)
    const shared = arrow === 'left' || arrow === 'right' ? overlap(r.y, r.h, me.y, me.h) : overlap(r.x, r.w, me.x, me.w)
    if (touches && shared > most) {
      best = k
      most = shared
    }
  }
  return best
}

/** The direction of the outermost split: what a program that knows only rows and columns makes of the tab. */
export const outerDirection = (root: LayoutNode): Direction => (isLeaf(root) ? 'row' : root.direction)

/** One pane, or an even row or column: nothing more to say about it than its direction. */
export const isPlain = (root: LayoutNode): boolean => isLeaf(root) || (root.children.every(isLeaf) && isEven(root.sizes))

/**
 * Reads a saved tree whose panes are named "0" to "n-1". Null when it is anything else than a tree with each of
 * them exactly once.
 */
export function readLayout(raw: unknown, n: number): LayoutNode | null {
  const seen = new Set<string>()
  function read(x: unknown): LayoutNode | null {
    if (typeof x !== 'object' || x === null) return null
    const o = x as Record<string, unknown>
    if (typeof o.pane === 'string') {
      if (seen.has(o.pane)) return null
      seen.add(o.pane)
      return { pane: o.pane }
    }
    const { direction, children, sizes } = o
    if ((direction !== 'row' && direction !== 'column') || !Array.isArray(children) || !Array.isArray(sizes)) return null
    if (children.length === 0 || children.length > n || sizes.length !== children.length) return null
    if (!sizes.every((s) => typeof s === 'number' && s > 0 && s <= 1)) return null
    const nodes = children.map(read)
    return nodes.every((c) => c !== null) ? join(direction, nodes, sizes as number[]) : null
  }
  const root = read(raw)
  return root && seen.size === n && Array.from({ length: n }, (_, i) => String(i)).every((k) => seen.has(k)) ? root : null
}