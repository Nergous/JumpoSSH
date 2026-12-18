/**
 * Sends keyboard input to Go strictly in order. Wails runs every bound call in its own goroutine,
 * so firing one call per key stroke can reorder fast typing or a paste. Input typed while a call
 * is in flight is joined into the next one.
 */
export function createInputQueue(send: (data: string) => Promise<unknown>) {
  let buffer = ''
  let busy = false

  async function pump() {
    busy = true
    try {
      while (buffer) {
        const data = buffer
        buffer = ''
        try {
          await send(data)
        } catch {
          /* the session is gone: the state event tells the user */
        }
      }
    } finally {
      busy = false
    }
  }

  return {
    push(data: string) {
      buffer += data
      if (!busy) void pump()
    },
    /** Drops what has not been sent yet (session closed). */
    clear() {
      buffer = ''
    },
  }
}