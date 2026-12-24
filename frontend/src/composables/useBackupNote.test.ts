import { describe, expect, it } from 'vitest'
import type { ImportResult } from '../types'
import { importSummary } from './useBackupNote'

const t = (key: string, p?: Record<string, unknown>) => `${key}${p ? JSON.stringify(p) : ''}`
const base: ImportResult = { snippetsAdded: 0, autoTunnels: 0, added: 3, skipped: 1, routesAdded: 0, groupsAdded: 0, defaultTaken: false, servers: 3, routes: 0 }

describe('importSummary', () => {
  it('says what was added and skipped', () => {
    expect(importSummary(base, t)).toBe('transfer.result{"added":3,"skipped":1}')
  })
  it('adds routes, groups, the default route and the backup only when there are any', () => {
    const s = importSummary({ ...base, routesAdded: 1, groupsAdded: 2, defaultTaken: true, backup: 'servers.bak' }, t)
    expect(s).toContain('transfer.resultMore{"routes":1,"groups":2}')
    expect(s).toContain('transfer.defaultTaken')
    expect(s).toContain('transfer.backupMade{"name":"servers.bak"}')
  })
})
