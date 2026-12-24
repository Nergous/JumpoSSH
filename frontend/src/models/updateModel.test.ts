import { describe, expect, it } from 'vitest'
import type { UpdateInfo } from '../types'
import { installAllowed, installStep, openSessions } from './updateModel'

const info = (extra: Partial<UpdateInfo> = {}): UpdateInfo => ({
  available: true, current: '1.0.0', version: '1.1.0', notes: '', configured: true, canInstall: true, sessions: 0, ...extra,
})

describe('openSessions', () => {
  it('takes the larger of the count from Go and the live count', () => {
    expect(openSessions(info({ sessions: 2 }), 0)).toBe(2)
    expect(openSessions(info({ sessions: 1 }), 3)).toBe(3)
    expect(openSessions(info(), 0)).toBe(0)
    expect(openSessions(null, 0)).toBe(0)
    expect(openSessions(null, 2)).toBe(2)
  })
})

describe('installAllowed', () => {
  it('is false only when Go says the installation cannot update itself', () => {
    expect(installAllowed(info({ canInstall: false }))).toBe(false)
    expect(installAllowed(info())).toBe(true)
    expect(installAllowed(null)).toBe(true)
  })
})

describe('installStep', () => {
  it('installs at once when nothing is open', () => {
    expect(installStep(info(), 0, false)).toBe('install')
  })

  it('asks first when connections are open, then forces on the second click', () => {
    expect(installStep(info({ sessions: 2 }), 0, false)).toBe('confirm')
    expect(installStep(info({ sessions: 2 }), 0, true)).toBe('force')
    expect(installStep(info(), 1, false)).toBe('confirm') // opened after the check
    expect(installStep(info(), 1, true)).toBe('force')
  })

  it('does nothing for an installation that cannot update itself', () => {
    expect(installStep(info({ canInstall: false, sessions: 3 }), 3, true)).toBe('blocked')
  })
})
