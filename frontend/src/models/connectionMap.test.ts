import { expect, it } from 'vitest'
import type { HopTrace } from '../types'
import { buildMap, mapSize, statusOfTrace, type MapSession } from './connectionMap'

const hop = (host: string, state: HopTrace['state'] = 'connected', latency: number | null = 1): HopTrace => ({ user: 'u', host, port: 22, state, latency })
const session = (id: string, hops: HopTrace[], status: MapSession['status'] = 'connected'): MapSession => ({ trace: { id, server: id, hops }, status, name: id.toUpperCase() })

it('a jump host that is shared is one node, servers are one per session', () => {
  const nodes = buildMap([session('a', [hop('j'), hop('web')]), session('direct', [hop('web')]), session('b', [hop('j'), hop('web')])])
  expect(nodes.filter((n) => n.kind === 'jump').map((n) => [n.label, n.sids])).toEqual([['j', ['a', 'b']]])
  expect(nodes.filter((n) => n.kind === 'server').map((n) => n.label)).toEqual(['A', 'DIRECT', 'B'])
  // The two servers behind the jump host are next to each other, and it stands between them.
  const row = (label: string) => nodes.find((n) => n.label === label)!.row
  expect([row('A'), row('j'), row('B'), row('DIRECT')]).toEqual([0, 0.5, 1, 2])
  expect(mapSize(nodes)).toEqual({ cols: 3, rows: 3 })
})

it('the same host behind another jump host is another node', () => {
  const nodes = buildMap([session('a', [hop('j1'), hop('j'), hop('x')]), session('b', [hop('j2'), hop('j'), hop('x')])])
  expect(nodes.filter((n) => n.label === 'j')).toHaveLength(2)
})

it('a jump host is up as long as one connection uses it', () => {
  const lost = session('a', [hop('j'), hop('x')], 'lost')
  const alive = session('b', [hop('j'), hop('y')])
  const jump = (list: MapSession[]) => buildMap(list).find((n) => n.kind === 'jump')!
  expect(jump([lost]).state).toBe('lost')
  expect(jump([lost, alive])).toMatchObject({ state: 'connected', ms: 1 })
  const failed = session('c', [hop('j', 'failed', null), hop('x', 'waiting', null)], 'failed')
  expect(buildMap([failed]).map((n) => n.state)).toEqual(['connected', 'failed', 'waiting'])
})

it('without connections there is only this computer', () => expect(mapSize(buildMap([]))).toEqual({ cols: 1, rows: 1 }))

it('statusOfTrace', () => {
  expect(statusOfTrace([hop('a'), hop('b')])).toBe('connected')
  expect(statusOfTrace([hop('a'), hop('b', 'connecting')])).toBe('connecting')
  expect(statusOfTrace([hop('a', 'failed'), hop('b', 'waiting')])).toBe('failed')
})
