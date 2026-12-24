import { onBeforeUnmount, onMounted, type Ref } from 'vue'

/**
 * Makes a list of rows one stop of the Tab key: only the row that had the focus last (the first one before
 * that) and its buttons can be reached with Tab, the arrow keys go to the others. A row is an element with
 * the class `row`; what is focusable in it is its option and its buttons.
 */
export function useRovingRows(list: Ref<HTMLElement | undefined>, row: string) {
  let current: Element | null = null

  function sync() {
    const rows = [...(list.value?.querySelectorAll(row) ?? [])]
    if (!current || !rows.includes(current)) current = rows[0] ?? null
    for (const r of rows) {
      for (const el of r.querySelectorAll<HTMLElement>('[role="option"], button')) {
        const index = r === current ? 0 : -1
        if (el.tabIndex !== index || !el.hasAttribute('tabindex')) el.tabIndex = index
      }
    }
  }

  function onFocus(e: FocusEvent) {
    const r = (e.target as Element).closest(row)
    if (!r || r === current) return
    current = r
    sync()
  }

  // Rows and their buttons come and go with what each row shows, not only with the list itself.
  let observer: MutationObserver | undefined
  onMounted(() => {
    if (!list.value) return
    list.value.addEventListener('focusin', onFocus)
    observer = new MutationObserver(sync)
    observer.observe(list.value, { childList: true, subtree: true })
    sync()
  })
  onBeforeUnmount(() => observer?.disconnect())
}
