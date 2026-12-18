import { afterEach, describe, expect, it, vi } from 'vitest'

vi.mock('../api', () => ({ api: { servers: vi.fn() }, errorText: String }))

import { bannerKey, normalizeReason, useStorageBanner } from './useStorageBanner'
import { useServers } from './useServers'

describe('storage banner', () => {
  const servers = useServers()
  const banner = useStorageBanner()

  afterEach(() => {
    localStorage.clear()
    servers.storage.value = 'system'
    servers.storageReason.value = ''
  })

  it('never shows with the system credential store', () => {
    expect(banner.visible.value).toBe(false)
  })

  it('shows when passwords live in the file and tells why', () => {
    servers.storage.value = 'file'
    servers.storageReason.value = 'env'
    expect(banner.visible.value).toBe(true)
    expect(banner.reason.value).toBe('env')
    servers.storageReason.value = 'unavailable'
    servers.storageError.value = 'no dbus'
    expect(banner.reason.value).toBe('unavailable')
    expect(banner.error.value).toBe('no dbus')
  })

  it('remembers the dismissal per reason', () => {
    servers.storage.value = 'file'
    servers.storageReason.value = 'env'
    banner.dismiss()
    expect(banner.visible.value).toBe(false)
    expect(localStorage.getItem(bannerKey('env'))).toBe('1')
    servers.storageReason.value = 'unavailable' // a different problem: warn again
    expect(banner.visible.value).toBe(true)
  })

  it('treats an unknown or empty reason as "unavailable"', () => {
    expect(normalizeReason('')).toBe('unavailable')
    expect(normalizeReason('weird')).toBe('unavailable')
    expect(normalizeReason('env')).toBe('env')
  })
})
