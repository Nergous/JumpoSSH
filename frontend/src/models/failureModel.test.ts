import { describe, expect, it } from 'vitest'
import { failureFrom, isFailureKind, retryableFailure } from './failureModel'
import { en } from '../i18n/en'
import { ru } from '../i18n/ru'

describe('retryableFailure', () => {
  it('retries only network trouble, timeouts and failures without a reason', () => {
    expect(retryableFailure('network')).toBe(true)
    expect(retryableFailure('timeout')).toBe(true)
    expect(retryableFailure(undefined)).toBe(true)
  })

  it('does not retry what waiting cannot fix', () => {
    for (const kind of ['auth', 'hostkey_changed', 'hostkey_rejected', 'interactive', 'other'] as const) {
      expect(retryableFailure(kind), kind).toBe(false)
    }
  })
})

describe('failureFrom', () => {
  it('reads the host key details and splits the old fingerprints', () => {
    expect(
      failureFrom('changed', {
        kind: 'hostkey_changed', hop: 'u@h:22', hostname: 'h', fingerprint: 'SHA256:new', oldFingerprints: 'SHA256:a,SHA256:b', knownHosts: '/k',
      }),
    ).toEqual({
      kind: 'hostkey_changed', hop: 'u@h:22', message: 'changed', hostname: 'h', fingerprint: 'SHA256:new',
      oldFingerprints: ['SHA256:a', 'SHA256:b'], knownHosts: '/k',
    })
  })

  it('treats a missing or unknown kind as "other" and fills the rest with empty values', () => {
    expect(failureFrom('boom')).toEqual({ kind: 'other', hop: '', message: 'boom', hostname: '', fingerprint: '', oldFingerprints: [], knownHosts: '' })
    expect(failureFrom('x', { kind: 'weird' as never }).kind).toBe('other')
    expect(isFailureKind('auth')).toBe(true)
    expect(isFailureKind('weird')).toBe(false)
  })

  it('has a hint text for every kind in both languages', () => {
    for (const kind of ['other', 'network', 'timeout', 'auth', 'hostkey_changed', 'hostkey_rejected', 'interactive'] as const) {
      expect(en.extra.failure.hint[kind].length, kind).toBeGreaterThan(0)
      expect(ru.extra.failure.hint[kind].length, kind).toBeGreaterThan(0)
    }
  })
})
