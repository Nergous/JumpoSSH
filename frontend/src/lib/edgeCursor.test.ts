import { afterEach, describe, expect, it } from 'vitest'
import { watchEdgeCursor } from './edgeCursor'

const flush = () => new Promise((r) => setTimeout(r, 0))

describe('watchEdgeCursor', () => {
  let stop = () => {}
  afterEach(() => {
    stop()
    document.body.style.cursor = ''
  })

  it('exposes a resize cursor of the body and drops it when the pointer leaves the edge', async () => {
    stop = watchEdgeCursor()
    document.body.style.cursor = 'ew-resize'
    await flush()
    expect(document.documentElement.dataset.edge).toBe('')
    expect(document.documentElement.style.getPropertyValue('--edge-cursor')).toBe('ew-resize')

    document.body.style.cursor = ''
    await flush()
    expect(document.documentElement.dataset.edge).toBeUndefined()
    expect(document.documentElement.style.getPropertyValue('--edge-cursor')).toBe('')
  })

  it('ignores cursors that are not resize cursors', async () => {
    stop = watchEdgeCursor()
    document.body.style.cursor = 'pointer'
    await flush()
    expect(document.documentElement.dataset.edge).toBeUndefined()
  })
})
