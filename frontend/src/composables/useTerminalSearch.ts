import type { ISearchOptions } from '@xterm/addon-search'
import { computed, ref, watch } from 'vue'

/** The part of the xterm search add-on this composable uses (a fake stands in for it in tests). */
export interface SearchTarget {
  findNext(term: string, options?: ISearchOptions): boolean
  findPrevious(term: string, options?: ISearchOptions): boolean
  clearDecorations(): void
  clearActiveDecoration(): void
  onDidChangeResults(listener: (e: { resultIndex: number; resultCount: number }) => void): { dispose(): void }
}

/** Highlight colors of the matches (the add-on accepts only #RRGGBB). */
export const SEARCH_DECORATIONS: NonNullable<ISearchOptions['decorations']> = {
  matchBackground: '#6b5d2a',
  matchBorder: '#b59b3c',
  matchOverviewRuler: '#b59b3c',
  activeMatchBackground: '#c27c0e',
  activeMatchBorder: '#ffd27a',
  activeMatchColorOverviewRuler: '#ffd27a',
}

/** True when `source` compiles as a regular expression. */
export function isValidRegex(source: string): boolean {
  try {
    new RegExp(source)
    return true
  } catch {
    return false
  }
}

export type SearchStatus = 'idle' | 'invalid' | 'none' | 'many' | 'count'

/** Search bar state of one terminal: what was typed, the options, and the match counter. */
export function useTerminalSearch(getTarget: () => SearchTarget | undefined) {
  const open = ref(false)
  const query = ref('')
  const caseSensitive = ref(false)
  const regex = ref(false)
  const invalid = ref(false)
  const resultIndex = ref(-1)
  const resultCount = ref(0)
  /** Grows on every request to focus the input (the component watches it). */
  const focusTick = ref(0)

  let bound: SearchTarget | undefined
  let subscription: { dispose(): void } | undefined

  function target(): SearchTarget | undefined {
    const t = getTarget()
    if (t !== bound) {
      subscription?.dispose()
      subscription = t?.onDidChangeResults((e) => {
        resultIndex.value = e.resultIndex
        resultCount.value = e.resultCount
      })
      bound = t
    }
    return t
  }

  const status = computed<SearchStatus>(() => {
    if (!query.value) return 'idle'
    if (invalid.value) return 'invalid'
    if (resultCount.value === 0) return 'none'
    if (resultIndex.value < 0) return 'many'
    return 'count'
  })

  function reset() {
    resultIndex.value = -1
    resultCount.value = 0
  }

  function find(forward: boolean, incremental: boolean) {
    const t = target()
    if (!t) return
    if (!query.value) {
      invalid.value = false
      reset()
      t.clearDecorations()
      return
    }
    if (regex.value && !isValidRegex(query.value)) {
      invalid.value = true
      reset()
      t.clearDecorations()
      return
    }
    invalid.value = false
    const options: ISearchOptions = {
      regex: regex.value,
      caseSensitive: caseSensitive.value,
      incremental,
      decorations: SEARCH_DECORATIONS,
    }
    let found = false
    try {
      found = forward ? t.findNext(query.value, options) : t.findPrevious(query.value, options)
    } catch {
      invalid.value = true
    }
    if (!found) {
      reset()
      t.clearDecorations()
    }
  }

  /** Shows the bar (or, when it is open, puts the cursor back into the input). */
  function show() {
    open.value = true
    focusTick.value++
    if (query.value) find(true, true)
  }

  function close() {
    if (!open.value) return
    open.value = false
    invalid.value = false
    reset()
    target()?.clearDecorations()
  }

  const next = () => find(true, false)
  const prev = () => find(false, false)

  // Typing or changing an option searches again from the current match.
  watch([query, caseSensitive, regex], () => {
    if (open.value) find(true, true)
  })

  function dispose() {
    subscription?.dispose()
    subscription = undefined
    bound = undefined
  }

  return { open, query, caseSensitive, regex, invalid, resultIndex, resultCount, status, focusTick, show, close, next, prev, dispose }
}
