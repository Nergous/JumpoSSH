import { describe, expect, it } from 'vitest'
import type { TunnelDTO } from '../types'
import { isExposed, overallState, toTunnelDTO, tunnelEnds, tunnelIssues, tunnelRow } from './tunnelModel'

const dto = (extra: Partial<TunnelDTO> = {}): TunnelDTO => ({ id: 't', name: 'db', type: 'local', bindHost: '', bindPort: 5433, host: 'db', port: 5432, auto: true, ...extra })

describe('editor rows', () => {
  it('round-trip', () => {
    for (const d of [dto(), dto({ type: 'remote', auto: false }), dto({ type: 'dynamic', host: '', port: 0 })]) expect(toTunnelDTO(tunnelRow(d))).toEqual(d)
  })

  it('a proxy keeps no target, but the row does while the type is tried out', () => {
    const row = tunnelRow(dto())
    row.type = 'dynamic'
    expect(toTunnelDTO(row)).toMatchObject({ host: '', port: 0 })
    row.type = 'local'
    expect(toTunnelDTO(row)).toMatchObject({ host: 'db', port: 5432 })
  })

  it('points at what is missing or wrong', () => {
    expect(tunnelIssues(tunnelRow())).toEqual(['bindPort', 'port'])
    expect(tunnelIssues({ ...tunnelRow(), type: 'dynamic', bindPort: '1080' })).toEqual([])
    expect(tunnelIssues({ ...tunnelRow(dto()), bindHost: 'example.com', host: 'a b', bindPort: '70000' })).toEqual(['bindHost', 'bindPort', 'host'])
    for (const bindHost of ['', 'localhost', '0.0.0.0', '::1', '[::]']) expect(tunnelIssues({ ...tunnelRow(dto()), bindHost })).toEqual([])
  })
})

it('isExposed: only this computer may use a loopback port', () => {
  for (const h of ['', 'localhost', '127.0.0.1', '127.1.2.3', '::1', '[::1]']) expect(isExposed(h), h).toBe(false)
  for (const h of ['0.0.0.0', '192.168.1.5', '::', '[::]']) expect(isExposed(h), h).toBe(true)
})

it('tunnelEnds shows the defaults', () => {
  expect(tunnelEnds(dto({ host: '' }))).toEqual({ listen: '127.0.0.1:5433', target: 'localhost:5432' })
  expect(tunnelEnds(dto({ bindHost: '::1', type: 'dynamic' }))).toEqual({ listen: '[::1]:5433', target: '' })
})

it('overallState is the worst one', () => {
  const s = (state: 'on' | 'failed' | 'starting') => ({ id: state, state, error: '' })
  expect(overallState([])).toBe('off')
  expect(overallState([s('on'), s('starting')])).toBe('starting')
  expect(overallState([s('on'), s('failed'), s('starting')])).toBe('failed')
})
