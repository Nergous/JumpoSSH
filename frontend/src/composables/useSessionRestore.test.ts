import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { SavedLayout } from '../models/sessionLayout'

const mocks = vi.hoisted(() => ({ restoreLayout: vi.fn(), toast: vi.fn() }))

vi.mock('../i18n', () => ({ t: (key: string, p?: Record<string, unknown>) => `${key}${p ? JSON.stringify(p) : ''}` }))
vi.mock('./useToasts', () => ({ pushToast: mocks.toast }))
vi.mock('./useServers', async () => {
  const { ref } = await import('vue')
  const servers = ref([{ id: 'a' }, { id: 'b' }])
  return { useServers: () => ({ servers }) }
})
vi.mock('./useSessions', async () => {
  const { ref } = await import('vue')
  const tabs = ref<unknown[]>([])
  const activeKey = ref('')
  return { useSessions: () => ({ tabs, activeKey, restoreLayout: mocks.restoreLayout }) }
})

import { LAYOUT_KEY, loadLayout } from '../models/sessionLayout'
import { LAYOUT_SAVE_DELAY_MS, RESTORE_AUTO_KEY, useSessionRestore } from './useSessionRestore'

const saved = (ids: string[]): SavedLayout => ({
  version: 1,
  activeTab: 0,
  tabs: ids.map((id) => ({ panes: [id], direction: 'row', activePane: 0, files: false })),
})
const store = (layout: SavedLayout) => localStorage.setItem(LAYOUT_KEY, JSON.stringify(layout))

describe('useSessionRestore', () => {
  const r = useSessionRestore()

  beforeEach(() => {
    vi.useFakeTimers()
    localStorage.clear()
    r.reset()
    r.setRestoreAuto(false)
    mocks.restoreLayout.mockClear()
    mocks.toast.mockClear()
  })
  afterEach(() => vi.useRealTimers())

  it('offers nothing when no layout was saved, and starts saving', async () => {
    r.start()
    expect(r.offer.value).toBeNull()
    await vi.advanceTimersByTimeAsync(LAYOUT_SAVE_DELAY_MS)
    expect(loadLayout()?.tabs).toEqual([])
  })

  it('offers the saved tabs and restores them on accept', () => {
    store(saved(['a', 'b']))
    r.start()
    expect(r.offer.value?.layout.tabs).toHaveLength(2)
    expect(mocks.restoreLayout).not.toHaveBeenCalled()
    r.accept()
    expect(mocks.restoreLayout).toHaveBeenCalledTimes(1)
    expect(r.offer.value).toBeNull()
  })

  it('discarding writes an empty layout and does not restore', () => {
    store(saved(['a']))
    r.start()
    r.discard()
    expect(mocks.restoreLayout).not.toHaveBeenCalled()
    expect(loadLayout()?.tabs).toEqual([])
  })

  it('skips servers that no longer exist and says so', () => {
    store(saved(['a', 'gone']))
    r.start()
    expect(r.offer.value?.layout.tabs).toHaveLength(1)
    expect(r.offer.value?.skipped).toBe(1)
    r.accept()
    expect(mocks.toast).toHaveBeenCalledWith(expect.stringContaining('restore.skipped'), 'info')
  })

  it('does not offer when every saved server is gone', () => {
    store(saved(['gone']))
    r.start()
    expect(r.offer.value).toBeNull()
    expect(mocks.restoreLayout).not.toHaveBeenCalled()
    expect(mocks.toast).toHaveBeenCalled()
  })

  it('restores at once when "restore automatically" is on', () => {
    r.setRestoreAuto(true)
    expect(localStorage.getItem(RESTORE_AUTO_KEY)).toBe('1')
    store(saved(['a']))
    r.start()
    expect(r.offer.value).toBeNull()
    expect(mocks.restoreLayout).toHaveBeenCalledTimes(1)
  })

  it('asks only once per run', () => {
    store(saved(['a']))
    r.start()
    r.accept()
    r.start()
    expect(mocks.restoreLayout).toHaveBeenCalledTimes(1)
  })
})
