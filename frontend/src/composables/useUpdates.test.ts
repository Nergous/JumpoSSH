import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { UpdateInfo } from '../types'

const installUpdate = vi.fn(async (_force: boolean) => {})
const handlers = vi.hoisted(() => ({}) as Record<string, (payload: unknown) => void>)

vi.mock('../api', () => ({
  api: { installUpdate: (force: boolean) => installUpdate(force), checkUpdate: vi.fn() },
  errorText: (e: unknown) => String(e instanceof Error ? e.message : e),
  onEvent: (name: string, cb: (payload: unknown) => void) => {
    handlers[name] = cb
    return () => {}
  },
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

describe('update notice', () => {
  const u = useUpdates()
  const found = (version: string) => handlers['update:available']!(info({ version }))

  beforeEach(() => {
    localStorage.clear()
    u.dismissNotice()
    u.close()
    u.listen()
  })

  it('announces an update found in the background', () => {
    found('1.1.0')
    expect(u.notice.value).toBe('1.1.0')
    expect(u.info.value?.version).toBe('1.1.0')
  })

  it('"Later" hides it for this version only', () => {
    found('1.1.0')
    u.dismissNotice()
    expect(u.notice.value).toBe('')
    found('1.1.0') // the next start or the periodic check finds the same version again
    expect(u.notice.value).toBe('')
    found('1.2.0')
    expect(u.notice.value).toBe('1.2.0')
  })

  it('opening the dialog takes the card away and does not bring it back for that version', () => {
    found('1.1.0')
    u.open()
    expect(u.dialogOpen.value).toBe(true)
    expect(u.notice.value).toBe('')
    found('1.1.0')
    expect(u.notice.value).toBe('')
  })

  it('a manual check does not raise the card', async () => {
    const api = (await import('../api')).api as unknown as { checkUpdate: ReturnType<typeof vi.fn> }
    api.checkUpdate.mockResolvedValueOnce(info({ version: '1.3.0' }))
    await u.check()
    expect(u.info.value?.version).toBe('1.3.0')
    expect(u.notice.value).toBe('')
  })
})