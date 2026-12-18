export interface SerialSaver {
  /** Asks for a save: several requests within `delay` collapse into one. */
  schedule(): void
  /** Saves now if something is pending (or a save is running) and resolves when everything is written. */
  flush(): Promise<void>
  /** Forgets the pending request without saving. */
  cancel(): void
}

/**
 * Debounced saving that never runs two saves at once: a request that arrives while a save is
 * running waits for it and then saves again with the newest data. `flush()` is for closing a
 * dialog (the last edit must not be lost).
 */
export function createSerialSaver(save: () => Promise<void> | void, delay = 400): SerialSaver {
  let timer: ReturnType<typeof setTimeout> | undefined
  let dirty = false
  let running: Promise<void> | null = null

  function drain(): Promise<void> {
    if (running) return running
    running = (async () => {
      try {
        while (dirty) {
          dirty = false
          try {
            await save()
          } catch {
            /* the callback reports its own failures */
          }
        }
      } finally {
        running = null
      }
    })()
    return running
  }

  return {
    schedule() {
      dirty = true
      clearTimeout(timer)
      timer = setTimeout(() => {
        timer = undefined
        void drain()
      }, delay)
    },
    flush() {
      clearTimeout(timer)
      timer = undefined
      return dirty || running ? drain() : Promise.resolve()
    },
    cancel() {
      clearTimeout(timer)
      timer = undefined
      dirty = false
    },
  }
}
