import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { UpdateInfo } from '../types'

const installUpdate = vi.fn(async (_force: boolean) => {})

vi.mock('../api', () => ({
  api: { installUpdate: (force: boolean) => installUpdate(force), checkUpdate: vi.fn() },
  errorText: (e: unknown) => String(e instanceof Error ? e.message : e),
  onEvent: () => () => {},
}))

import { useUpdates } from './useUpdates'

const info = (extra: Partial<UpdateInfo> = {}): UpdateInfo => ({
  available: true, current: '1.0.0', version: '1.1.0', notes: '', configured: true, canInstall: true, sessions: 0, ...extra,
})

describe('useUpdates.install', () => {
  const u = useUpdates()

  beforeEach(() => {
    installUpdate.mockClear()
    installUpdate.mockResolvedValue(undefined)
    u.close()
    u.progress.value = null
  })

  it('installs without force when nothing is open', async () => {
    u.info.value = info()
    await u.install(0)
    expect(installUpdate).toHaveBeenCalledWith(false)
  })

  it('needs a second click with force when connections are open', async () => {
    u.info.value = info({ sessions: 2 })
    await u.install(0)
    expect(installUpdate).not.toHaveBeenCalled()
    expect(u.confirming.value).toBe(true)
    await u.install(0)
    expect(installUpdate).toHaveBeenCalledWith(true)
  })

  it('counts connections opened after the check', async () => {
    u.info.value = info()
    await u.install(1)
    expect(installUpdate).not.toHaveBeenCalled()
    await u.install(1)
    expect(installUpdate).toHaveBeenCalledWith(true)
  })

  it('closing the dialog forgets the confirmation', async () => {
    u.info.value = info({ sessions: 1 })
    await u.install(0)
    u.close()
    expect(u.confirming.value).toBe(false)
    await u.install(0)
    expect(installUpdate).not.toHaveBeenCalled()
  })

  it('never installs when the installation cannot update itself', async () => {
    u.info.value = info({ canInstall: false })
    await u.install(0)
    expect(installUpdate).not.toHaveBeenCalled()
    expect(u.progress.value).toBeNull()
  })

  it('shows a failed install as an error state', async () => {
    u.info.value = info()
    installUpdate.mockRejectedValueOnce(new Error('open sessions'))
    await u.install(0)
    expect(u.progress.value).toMatchObject({ state: 'error', message: 'open sessions' })
  })
})
