import { describe, expect, it } from 'vitest'
import type { UpdateInfo } from '../types'
import { DISMISSED_KEY, readDismissed, versionToAnnounce, writeDismissed, type KeyValueStore } from './updateNoticeModel'

const info = (extra: Partial<UpdateInfo> = {}): UpdateInfo => ({
  available: true, current: '1.0.0', version: '1.1.0', notes: '', configured: true, canInstall: true, sessions: 0, ...extra,
})

const memory = (): KeyValueStore & { data: Map<string, string> } => {
  const data = new Map<string, string>()
  return { data, getItem: (k) => data.get(k) ?? null, setItem: (k, v) => void data.set(k, v) }
}

describe('versionToAnnounce', () => {
  it('announces a new version', () => {
    expect(versionToAnnounce(info(), null)).toBe('1.1.0')
  })
  it('stays quiet when there is no update or no info', () => {
    expect(versionToAnnounce(info({ available: false }), null)).toBe('')
    expect(versionToAnnounce(null, null)).toBe('')
    expect(versionToAnnounce(info({ version: '' }), null)).toBe('')
  })
  it('stays quiet for a version the user dismissed, but announces the next one', () => {
    expect(versionToAnnounce(info(), '1.1.0')).toBe('')
    expect(versionToAnnounce(info({ version: '1.2.0' }), '1.1.0')).toBe('1.2.0')
  })
})

describe('dismissed version storage', () => {
  it('remembers the dismissed version', () => {
    const s = memory()
    expect(readDismissed(s)).toBeNull()
    writeDismissed(s, '1.1.0')
    expect(s.data.get(DISMISSED_KEY)).toBe('1.1.0')
    expect(readDismissed(s)).toBe('1.1.0')
  })
  it('survives a missing or broken storage', () => {
    const broken: KeyValueStore = {
      getItem: () => { throw new Error('denied') },
      setItem: () => { throw new Error('denied') },
    }
    expect(readDismissed(undefined)).toBeNull()
    expect(readDismissed(broken)).toBeNull()
    expect(() => writeDismissed(broken, '1.1.0')).not.toThrow()
    expect(() => writeDismissed(undefined, '1.1.0')).not.toThrow()
  })
})
