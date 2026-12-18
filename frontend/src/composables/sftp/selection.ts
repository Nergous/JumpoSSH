import { computed, ref, shallowRef, type ComputedRef } from 'vue'
import type { SftpEntry } from '../../types'

/** Selection and keyboard cursor over the visible rows of the file list. */
export function createSelection(visible: ComputedRef<SftpEntry[]>) {
  const selected = shallowRef<ReadonlySet<string>>(new Set())
  const cursor = ref('')
  let anchor = ''

  // Row number by path: stepping the cursor must not scan the whole directory every time.
  const rowIndex = computed(() => new Map(visible.value.map((e, i) => [e.path, i])))
  const selectedEntries = computed(() => visible.value.filter((e) => selected.value.has(e.path)))

  const indexOf = (p: string): number => rowIndex.value.get(p) ?? -1

  function setSelection(paths: Iterable<string>) {
    selected.value = new Set(paths)
  }

  function selectRange(from: string, to: string, extra: Iterable<string> = []) {
    const a = indexOf(from)
    const b = indexOf(to)
    if (a < 0 || b < 0) return setSelection([to])
    setSelection([...extra, ...visible.value.slice(Math.min(a, b), Math.max(a, b) + 1).map((e) => e.path)])
  }

  /** Click on a row: plain = only this row, ctrl = toggle, shift = range from the anchor. */
  function select(entry: SftpEntry, mods: { ctrl?: boolean; shift?: boolean } = {}) {
    if (mods.shift && anchor && indexOf(anchor) >= 0) {
      selectRange(anchor, entry.path, mods.ctrl ? selected.value : [])
    } else if (mods.ctrl) {
      const next = new Set(selected.value)
      if (!next.delete(entry.path)) next.add(entry.path)
      selected.value = next
      anchor = entry.path
    } else {
      setSelection([entry.path])
      anchor = entry.path
    }
    cursor.value = entry.path
  }

  /** Selects exactly one path and puts the cursor on it (after going up, renaming, creating). */
  function selectOnly(path: string) {
    setSelection([path])
    cursor.value = path
    anchor = path
  }

  /** Moves the cursor to the row at `index` (clamped); `extend` grows the selection like Shift+arrow. */
  function moveTo(index: number, extend = false) {
    const list = visible.value
    if (!list.length) return
    const target = list[Math.min(list.length - 1, Math.max(0, index))]!
    if (extend) {
      if (!anchor || indexOf(anchor) < 0) anchor = cursor.value || target.path
      selectRange(anchor, target.path)
    } else {
      setSelection([target.path])
      anchor = target.path
    }
    cursor.value = target.path
  }

  function moveCursor(delta: number, extend = false) {
    const i = indexOf(cursor.value)
    moveTo(i < 0 ? (delta > 0 ? 0 : visible.value.length - 1) : i + delta, extend)
  }

  function selectAll() {
    setSelection(visible.value.map((e) => e.path))
    if (!cursor.value && visible.value.length) cursor.value = visible.value[0]!.path
  }

  function clearSelection() {
    setSelection([])
  }

  /** A new directory: nothing is selected. */
  function reset() {
    setSelection([])
    cursor.value = ''
    anchor = ''
  }

  /** The same directory listed again: forget what vanished. */
  function keepOnly(present: ReadonlySet<string>) {
    setSelection([...selected.value].filter((p) => present.has(p)))
    if (!present.has(cursor.value)) cursor.value = ''
  }

  /** What an action applies to: the whole selection, else the cursor row. */
  function targets(): SftpEntry[] {
    if (selectedEntries.value.length) return selectedEntries.value
    const i = indexOf(cursor.value)
    return i >= 0 ? [visible.value[i]!] : []
  }

  return {
    selected, selectedEntries, cursor, rowIndex,
    select, selectOnly, moveTo, moveCursor, selectAll, clearSelection, setSelection, reset, keepOnly, targets,
  }
}

export type Selection = ReturnType<typeof createSelection>
